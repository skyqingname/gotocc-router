package service

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/timezone"
	"golang.org/x/sync/singleflight"
)

// 服务状态：只看真实用户请求的结果，不主动探测。每个分组一张卡：最近 RecentWindowHours 小时内
// 最近 N 次请求的成功率定当前状态，近 24 小时每小时一格。没有请求就没有报错，按「正常」显示；
// 有平台或上游失败、成功率掉到阈值以下才变成「波动」「异常」。
// 成功是请求最终正常完成（中途换号后成功也算）；失败是平台或上游原因（上游报错、超时、没有可用
// 账号等）；用户自己的原因（参数、鉴权、余额、内容审核、客户端断开）既不算失败也不计入请求。
// 阈值、窗口、条数、缓存时长和查询超时来自根目录 service-status.json
// （tools/generate_service_status.py 生成 service_status_config_gotocc.go）。

type ServiceStatusConfig struct {
	RecentRequests      int
	RecentWindowHours   int
	NormalSuccessRate   float64
	DegradedSuccessRate float64
	BucketCount         int
	BucketMinutes       int
	CacheSeconds        int
	QueryTimeoutSeconds int
}

const (
	ServiceStatusNormal   = "normal"
	ServiceStatusDegraded = "degraded"
	ServiceStatusOutage   = "outage"
)

// ServiceStatusCounts 是一个分组一个时间格里的请求数。
type ServiceStatusCounts struct {
	Total   int `json:"total"`
	Success int `json:"success"`
}

// ServiceStatusGroupStats 是一个分组在整个窗口里的原始统计，由仓储按全站一次算出。
type ServiceStatusGroupStats struct {
	Buckets          []ServiceStatusCounts
	Recent           ServiceStatusCounts
	TTFTP50Ms        *float64
	InputTokens      int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	Users            int
}

type ServiceStatusRepository interface {
	Read(ctx context.Context, start, end time.Time, bucket time.Duration, buckets, recent int, recentSince time.Time) (map[int64]*ServiceStatusGroupStats, error)
}

type ServiceStatusBucket struct {
	Start   time.Time `json:"start"`
	End     time.Time `json:"end"`
	Total   int       `json:"total"`
	Success int       `json:"success"`
	Status  string    `json:"status"`
}

type ServiceStatusGroup struct {
	ID               int64                 `json:"id"`
	Name             string                `json:"name"`
	Description      string                `json:"description"`
	Platform         string                `json:"platform"`
	SubscriptionType string                `json:"subscription_type"`
	IsExclusive      bool                  `json:"is_exclusive"`
	RateMultiplier   float64               `json:"rate_multiplier"`
	Status           string                `json:"status"`
	Recent           ServiceStatusCounts   `json:"recent"`
	Day              ServiceStatusCounts   `json:"day"`
	TTFTP50Ms        *float64              `json:"ttft_p50_ms"`
	CacheHitRate     *float64              `json:"cache_hit_rate"`
	Buckets          []ServiceStatusBucket `json:"buckets"`
	// PopularRank 是近 24 小时使用人数在该用户可见分组里的名次，1 最多；没人用为 0。只给名次，不给人数。
	PopularRank int `json:"popular_rank"`
}

type ServiceStatusSnapshot struct {
	GeneratedAt    time.Time            `json:"generated_at"`
	Timezone       string               `json:"timezone"`
	RecentRequests int                  `json:"recent_requests"`
	BucketMinutes  int                  `json:"bucket_minutes"`
	Groups         []ServiceStatusGroup `json:"groups"`
}

type ServiceStatusModel struct {
	Name     string `json:"name"`
	Platform string `json:"platform"`
}

type serviceStatusWindow struct {
	at      time.Time
	start   time.Time
	buckets []ServiceStatusBucket
	stats   map[int64]*ServiceStatusGroupStats
}

type serviceStatusGroupReader interface {
	GetAvailableGroupsForScope(context.Context, int64, string) ([]Group, error)
	GetUserGroupRatesForScope(context.Context, int64, string) (map[int64]float64, error)
}

type ServiceStatusService struct {
	repo    ServiceStatusRepository
	groups  serviceStatusGroupReader
	catalog *ModelPlazaService
	mu      sync.Mutex
	cached  *serviceStatusWindow
	load    singleflight.Group
}

func NewServiceStatusService(repo ServiceStatusRepository, apiKeys *APIKeyService, catalog *ModelPlazaService) *ServiceStatusService {
	return &ServiceStatusService{repo: repo, groups: apiKeys, catalog: catalog}
}

func serviceStatusOf(counts ServiceStatusCounts) string {
	// 没有请求就没有报错：正常。
	if counts.Total == 0 {
		return ServiceStatusNormal
	}
	rate := float64(counts.Success) / float64(counts.Total)
	switch {
	case rate >= serviceStatusConfig.NormalSuccessRate:
		return ServiceStatusNormal
	case rate >= serviceStatusConfig.DegradedSuccessRate:
		return ServiceStatusDegraded
	default:
		return ServiceStatusOutage
	}
}

// window 返回全站共用的统计，按 CacheSeconds 缓存；同一时刻多人打开只查一次库。
// 这次查询不跟随第一个访问者的请求：他关页不会让同时等待的人一起报错，只受 QueryTimeoutSeconds 限制。
func (s *ServiceStatusService) window(ctx context.Context) (*serviceStatusWindow, error) {
	ttl := time.Duration(serviceStatusConfig.CacheSeconds) * time.Second
	s.mu.Lock()
	cached := s.cached
	s.mu.Unlock()
	if cached != nil && time.Since(cached.at) < ttl {
		return cached, nil
	}
	value, err, _ := s.load.Do("window", func() (any, error) {
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Duration(serviceStatusConfig.QueryTimeoutSeconds)*time.Second)
		defer cancel()
		now := timezone.Now()
		bucket := time.Duration(serviceStatusConfig.BucketMinutes) * time.Minute
		// 最后一格是当前这一小时（按站点时区对齐），往前共 BucketCount 格。
		current := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, now.Location())
		current = current.Add(now.Sub(current).Truncate(bucket))
		start := current.Add(-bucket * time.Duration(serviceStatusConfig.BucketCount-1))
		recentSince := now.Add(-time.Duration(serviceStatusConfig.RecentWindowHours) * time.Hour)
		stats, err := s.repo.Read(loadCtx, start, now, bucket, serviceStatusConfig.BucketCount, serviceStatusConfig.RecentRequests, recentSince)
		if err != nil {
			return nil, err
		}
		buckets := make([]ServiceStatusBucket, serviceStatusConfig.BucketCount)
		for i := range buckets {
			buckets[i].Start = start.Add(bucket * time.Duration(i))
			buckets[i].End = buckets[i].Start.Add(bucket)
		}
		window := &serviceStatusWindow{at: time.Now(), start: start, buckets: buckets, stats: stats}
		s.mu.Lock()
		s.cached = window
		s.mu.Unlock()
		return window, nil
	})
	if err != nil {
		return nil, err
	}
	return value.(*serviceStatusWindow), nil
}

// serviceStatusBillingUnit 是分组主要的计费单位：视频分组按秒，按张计费的生图分组按张，其余按 Token。
func serviceStatusBillingUnit(group *Group) string {
	switch {
	case group.Platform == PlatformVideo:
		return billingUnitForMode("video")
	case group.ImageCountBilling:
		return billingUnitForMode("image")
	default:
		return billingUnitForMode("")
	}
}

// Snapshot 按管理员排好的顺序列出 userID 能用的分组（与可用渠道同一套可见性规则）及其被动状态。倍率与计费
// 同一规则：按分组的计费单位取该用户实际生效的倍率；站长客户拿到的分组已换成站长给他的客户价，不吃个人倍率。
func (s *ServiceStatusService) Snapshot(ctx context.Context, userID int64, acceptLanguage string) (*ServiceStatusSnapshot, error) {
	groups, err := s.groups.GetAvailableGroupsForScope(ctx, userID, "personal")
	if err != nil {
		return nil, err
	}
	rates, err := s.groups.GetUserGroupRatesForScope(ctx, userID, "personal")
	if err != nil {
		return nil, err
	}
	window, err := s.window(ctx)
	if err != nil {
		return nil, err
	}
	now := timezone.Now()
	out := &ServiceStatusSnapshot{
		GeneratedAt: window.at, Timezone: timezone.Name(),
		RecentRequests: serviceStatusConfig.RecentRequests, BucketMinutes: serviceStatusConfig.BucketMinutes,
		Groups: make([]ServiceStatusGroup, 0, len(groups)),
	}
	for i := range groups {
		group := groups[i]
		var personal *float64
		if rate, ok := rates[group.ID]; ok {
			personal = &rate
		}
		name, description := group.I18n.Localize(acceptLanguage, group.Name, group.Description)
		item := ServiceStatusGroup{
			ID: group.ID, Name: name, Description: description, Platform: group.Platform,
			SubscriptionType: group.SubscriptionType, IsExclusive: group.IsExclusive,
			RateMultiplier: ResolveBillingRateQuote(&group, group.Platform, "", serviceStatusBillingUnit(&group), personal, now).EffectiveMultiplier,
			Buckets:        make([]ServiceStatusBucket, len(window.buckets)),
		}
		copy(item.Buckets, window.buckets)
		if stats := window.stats[group.ID]; stats != nil {
			for b, counts := range stats.Buckets {
				item.Buckets[b].Total, item.Buckets[b].Success = counts.Total, counts.Success
				item.Day.Total += counts.Total
				item.Day.Success += counts.Success
			}
			item.Recent = stats.Recent
			item.TTFTP50Ms = stats.TTFTP50Ms
			if inputSide := stats.InputTokens + stats.CacheReadTokens + stats.CacheWriteTokens; inputSide > 0 {
				rate := float64(stats.CacheReadTokens) / float64(inputSide)
				item.CacheHitRate = &rate
			}
		}
		for b := range item.Buckets {
			item.Buckets[b].Status = serviceStatusOf(ServiceStatusCounts{Total: item.Buckets[b].Total, Success: item.Buckets[b].Success})
		}
		item.Status = serviceStatusOf(item.Recent)
		out.Groups = append(out.Groups, item)
	}
	rankPopularGroups(out.Groups, window.stats)
	return out, nil
}

// rankPopularGroups 按使用人数排名次，人数相同时沿用管理员排好的顺序。
func rankPopularGroups(groups []ServiceStatusGroup, stats map[int64]*ServiceStatusGroupStats) {
	used := make([]int, 0, len(groups))
	for i := range groups {
		if item := stats[groups[i].ID]; item != nil && item.Users > 0 {
			used = append(used, i)
		}
	}
	sort.SliceStable(used, func(a, b int) bool {
		return stats[groups[used[a]].ID].Users > stats[groups[used[b]].ID].Users
	})
	for rank, i := range used {
		groups[i].PopularRank = rank + 1
	}
}

// Models 列出该用户能用的某个分组可调用的模型，取自可用渠道同一份目录。
func (s *ServiceStatusService) Models(ctx context.Context, userID, groupID int64) ([]ServiceStatusModel, error) {
	groups, err := s.groups.GetAvailableGroupsForScope(ctx, userID, "personal")
	if err != nil {
		return nil, err
	}
	for _, group := range groups {
		if group.ID != groupID {
			continue
		}
		catalog, err := s.catalog.ListAvailableChannelCatalog(ctx, []Group{group})
		if err != nil {
			return nil, err
		}
		seen := map[string]bool{}
		models := []ServiceStatusModel{}
		for _, entry := range catalog {
			for _, model := range entry.Models {
				key := model.Platform + "\x00" + strings.ToLower(model.Name)
				if !seen[key] {
					seen[key] = true
					models = append(models, ServiceStatusModel{Name: model.Name, Platform: model.Platform})
				}
			}
		}
		sort.Slice(models, func(a, b int) bool {
			if models[a].Platform != models[b].Platform {
				return models[a].Platform < models[b].Platform
			}
			return models[a].Name < models[b].Name
		})
		return models, nil
	}
	return nil, ErrGroupNotFound
}

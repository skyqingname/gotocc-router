package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/usagestats"
)

type UsageTeamOption struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Dissolved  bool   `json:"dissolved"`
	OwnerEmail string `json:"owner_email"`
}

type UsageTeamItem struct {
	TeamID        int64           `json:"team_id"`
	Name          string          `json:"name"`
	Status        string          `json:"status"`
	Dissolved     bool            `json:"dissolved"`
	OwnerEmail    string          `json:"owner_email"`
	MemberCount   int             `json:"member_count"`
	Balance       float64         `json:"balance"`
	ActiveMembers int             `json:"active_members"`
	RequestCount  int64           `json:"request_count"`
	TotalTokens   int64           `json:"total_tokens"`
	ActualCost    float64         `json:"actual_cost"`
	LastUsedAt    *time.Time      `json:"last_used_at"`
	Trend         json.RawMessage `json:"trend"`
}

type UsageTeamReport struct {
	Granularity       string          `json:"granularity"`
	StartDate         string          `json:"start_date"`
	EndDate           string          `json:"end_date"`
	PreviousStartDate string          `json:"previous_start_date"`
	PreviousEndDate   string          `json:"previous_end_date"`
	Team              json.RawMessage `json:"team"`
	RecentDailyCost   float64         `json:"recent_daily_cost"`
	Summary           json.RawMessage `json:"summary"`
	Previous          json.RawMessage `json:"previous"`
	Trend             json.RawMessage `json:"trend"`
	PreviousTrend     json.RawMessage `json:"previous_trend"`
	Rhythm            json.RawMessage `json:"rhythm"`
	Members           json.RawMessage `json:"members"`
	Keys              json.RawMessage `json:"keys"`
	Models            json.RawMessage `json:"models"`
	Groups            json.RawMessage `json:"groups"`
}

type AdminTeamUsageRepository interface {
	Options(context.Context) ([]UsageTeamOption, error)
	List(ctx context.Context, start, end time.Time, granularity string, filters usagestats.UsageLogFilters) ([]UsageTeamItem, error)
	Dashboard(ctx context.Context, previous, start, end time.Time, granularity string, filters usagestats.UsageLogFilters) (*UsageTeamReport, error)
}

type AdminTeamUsageService struct{ repo AdminTeamUsageRepository }

func NewAdminTeamUsageService(repo AdminTeamUsageRepository) *AdminTeamUsageService {
	return &AdminTeamUsageService{repo: repo}
}

func (s *AdminTeamUsageService) Options(ctx context.Context) ([]UsageTeamOption, error) {
	return s.repo.Options(ctx)
}

func (s *AdminTeamUsageService) List(ctx context.Context, start, end time.Time, granularity string, filters usagestats.UsageLogFilters) ([]UsageTeamItem, error) {
	return s.repo.List(ctx, start, end, granularity, filters)
}

func (s *AdminTeamUsageService) Dashboard(ctx context.Context, start, end time.Time, granularity string, filters usagestats.UsageLogFilters) (*UsageTeamReport, error) {
	// 用日历日期求天数，夏令时切换日可能只有 23 小时或长达 25 小时。
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	days := int(day(end).Sub(day(start)) / (24 * time.Hour))
	previous := start.AddDate(0, 0, -days)
	report, err := s.repo.Dashboard(ctx, previous, start, end, granularity, filters)
	if err != nil {
		return nil, err
	}
	report.Granularity = granularity
	report.StartDate = start.Format(time.DateOnly)
	report.EndDate = end.AddDate(0, 0, -1).Format(time.DateOnly)
	report.PreviousStartDate = previous.Format(time.DateOnly)
	report.PreviousEndDate = start.AddDate(0, 0, -1).Format(time.DateOnly)
	return report, nil
}

package service

import (
	"context"
	"math"

	"github.com/LuckyKuang/sub2api-plus/internal/domain"
	infraerrors "github.com/LuckyKuang/sub2api-plus/internal/pkg/errors"
)

// 团队专属分组倍率（GoToCC）。团队密钥按团队自己的「分组 → 倍率」计费，与所有者的个人专属倍率互不影响；
// 团队没设倍率的分组按分组默认倍率。团队能用哪些分组仍跟所有者的分组权限走。
//
// 计费各处按 (用户, 分组) 取倍率。团队密钥的请求在上下文里带上团队范围（WithTeamRateScope），
// 倍率解析器见到团队范围就改查团队倍率：API Key 认证中间件为团队密钥设置，手里有密钥的计费入口再用
// keyRateContext 显式设置一次，异步结算沿用准入时冻结的计价快照。

type teamRateScopeKey struct{}

// WithTeamRateScope 标记这次请求按团队倍率计费。
func WithTeamRateScope(ctx context.Context, teamID int64) context.Context {
	return context.WithValue(ctx, teamRateScopeKey{}, teamID)
}

func teamRateScope(ctx context.Context) (int64, bool) {
	teamID, ok := ctx.Value(teamRateScopeKey{}).(int64)
	return teamID, ok && teamID > 0
}

// keyRateContext 团队密钥返回带团队范围的上下文，个人密钥原样返回。
func keyRateContext(ctx context.Context, key *APIKey) context.Context {
	if key != nil && key.TeamID != nil {
		return WithTeamRateScope(ctx, *key.TeamID)
	}
	return ctx
}

var ErrTeamGroupRateInvalid = infraerrors.BadRequest("TEAM_GROUP_RATE_INVALID", "团队专属倍率必须大于 0")

// AdminGetGroupRates 返回团队的分组专属倍率（分组 ID → 倍率）。
func (s *TeamService) AdminGetGroupRates(ctx context.Context, teamID int64) (map[int64]float64, error) {
	if _, err := s.repo.GetContextByTeamID(ctx, teamID); err != nil {
		return nil, err
	}
	return s.groupRates.GetByTeamID(ctx, teamID)
}

// AdminUpdateGroupRates 写入团队的分组专属倍率；值为 null 的分组删除团队倍率，回到分组默认倍率。
func (s *TeamService) AdminUpdateGroupRates(ctx context.Context, teamID int64, rates map[int64]*float64) (map[int64]float64, error) {
	if _, err := s.repo.GetContextByTeamID(ctx, teamID); err != nil {
		return nil, err
	}
	for _, rate := range rates {
		if rate != nil && (math.IsNaN(*rate) || *rate <= 0 || *rate > domain.MaxBillingRateMultiplier) {
			return nil, ErrTeamGroupRateInvalid
		}
	}
	if err := s.groupRates.SyncTeamGroupRates(ctx, teamID, rates); err != nil {
		return nil, err
	}
	s.invalidateTeamKeys(ctx, teamID)
	return s.groupRates.GetByTeamID(ctx, teamID)
}

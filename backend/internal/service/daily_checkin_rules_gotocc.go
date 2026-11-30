package service

import (
	"context"
	"encoding/json"
	"errors"
	"sort"

	infraerrors "github.com/LuckyKuang/sub2api-plus/internal/pkg/errors"
)

// 签到规则（每日奖励、月累计里程碑）存在系统设置的一个键里，管理端「签到中心」读写；
// 首次启动时没有这个键就写入根参数文件 daily-checkin.json 的初始值，此后以系统设置为准，读不到就报错。

const SettingKeyDailyCheckinRules = "gotocc_daily_checkin_rules"

// 一个月最多 31 天，里程碑天数超过它永远达不到。
const dailyCheckinMaxMonthDays = 31

var (
	ErrDailyCheckinMilestoneDays      = infraerrors.BadRequest("CHECKIN_MILESTONE_DAYS_INVALID", "milestone days must be an integer from 1 to 31")
	ErrDailyCheckinMilestoneDuplicate = infraerrors.BadRequest("CHECKIN_MILESTONE_DAYS_DUPLICATE", "milestone days must not repeat")
	ErrDailyCheckinRewardNegative     = infraerrors.BadRequest("CHECKIN_REWARD_NEGATIVE", "rewards must not be negative")
)

// DailyCheckinMilestoneStat 是某一档里程碑被领过的次数，按记录里的 milestone_days 汇总（含规则里已删掉的档）。
type DailyCheckinMilestoneStat struct {
	Days  int   `json:"days"`
	Count int64 `json:"count"`
}

type DailyCheckinStats struct {
	Users           int64                       `json:"users"`
	Checkins        int64                       `json:"checkins"`
	TotalReward     float64                     `json:"total_reward"`
	DailyReward     float64                     `json:"daily_reward"`
	MilestoneReward float64                     `json:"milestone_reward"`
	Milestones      []DailyCheckinMilestoneStat `json:"milestones"`
}

type DailyCheckinAdminView struct {
	Rules DailyCheckinRules  `json:"rules"`
	Stats *DailyCheckinStats `json:"stats"`
}

func ensureDailyCheckinRules(ctx context.Context, settings SettingRepository) error {
	_, err := settings.GetValue(ctx, SettingKeyDailyCheckinRules)
	if !errors.Is(err, ErrSettingNotFound) {
		return err
	}
	encoded, err := json.Marshal(dailyCheckinInitialRules)
	if err != nil {
		return err
	}
	return settings.Set(ctx, SettingKeyDailyCheckinRules, string(encoded))
}

func (s *DailyCheckinService) rules(ctx context.Context) (DailyCheckinRules, error) {
	var rules DailyCheckinRules
	raw, err := s.settings.GetValue(ctx, SettingKeyDailyCheckinRules)
	if err != nil {
		return rules, err
	}
	err = json.Unmarshal([]byte(raw), &rules)
	return rules, err
}

// AdminOverview 是管理端签到中心：当前规则和全站发放统计。
func (s *DailyCheckinService) AdminOverview(ctx context.Context) (*DailyCheckinAdminView, error) {
	rules, err := s.rules(ctx)
	if err != nil {
		return nil, err
	}
	stats, err := s.repo.Stats(ctx)
	if err != nil {
		return nil, err
	}
	return &DailyCheckinAdminView{Rules: rules, Stats: stats}, nil
}

// UpdateRules 保存新规则，只影响之后的签到。天数 1–31 且不重复，金额不小于 0；里程碑按天数排好，金额按余额精度取整。
func (s *DailyCheckinService) UpdateRules(ctx context.Context, rules DailyCheckinRules) (*DailyCheckinAdminView, error) {
	if rules.DailyReward < 0 {
		return nil, ErrDailyCheckinRewardNegative
	}
	seen := make(map[int]bool, len(rules.Milestones))
	for i, milestone := range rules.Milestones {
		if milestone.Days < 1 || milestone.Days > dailyCheckinMaxMonthDays {
			return nil, ErrDailyCheckinMilestoneDays
		}
		if seen[milestone.Days] {
			return nil, ErrDailyCheckinMilestoneDuplicate
		}
		if milestone.Reward < 0 {
			return nil, ErrDailyCheckinRewardNegative
		}
		seen[milestone.Days] = true
		rules.Milestones[i].Reward = QuantizeUsageBillingAmount(milestone.Reward)
	}
	rules.DailyReward = QuantizeUsageBillingAmount(rules.DailyReward)
	sort.Slice(rules.Milestones, func(i, j int) bool { return rules.Milestones[i].Days < rules.Milestones[j].Days })
	encoded, err := json.Marshal(rules)
	if err != nil {
		return nil, err
	}
	if err := s.settings.Set(ctx, SettingKeyDailyCheckinRules, string(encoded)); err != nil {
		return nil, err
	}
	return s.AdminOverview(ctx)
}

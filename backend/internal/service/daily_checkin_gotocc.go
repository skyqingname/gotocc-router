package service

import (
	"context"
	"time"

	dbent "github.com/LuckyKuang/sub2api-plus/ent"
	infraerrors "github.com/LuckyKuang/sub2api-plus/internal/pkg/errors"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/logger"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/timezone"
)

// 每日签到：每天一次，奖励立即加到个人余额；本自然月累计签满里程碑天数的那一次签到
// 额外再得里程碑奖励。本月有过任意金额充值才开启，站长客户的额度由站长管理，不能签到。
// 每日奖励和里程碑存在系统设置里，由管理端「签到中心」修改（daily_checkin_rules_gotocc.go）；
// 开启签到认可的充值来源来自根目录 daily-checkin.json（tools/generate_daily_checkin.py 生成
// daily_checkin_config_gotocc.go）。日期与月份边界按站点时区。

const dailyCheckinDateLayout = "2006-01-02"
const dailyCheckinMonthLayout = "2006-01"

type DailyCheckinMilestone struct {
	Days   int     `json:"days"`
	Reward float64 `json:"reward"`
}

// DailyCheckinRules 是每天签到的奖励，以及本月累计签满 Days 天的那次签到额外得的奖励。
type DailyCheckinRules struct {
	DailyReward float64                 `json:"daily_reward"`
	Milestones  []DailyCheckinMilestone `json:"milestones"`
}

// DailyCheckinUnlock 是开启签到认可的充值来源，只在根参数文件里设置。
type DailyCheckinUnlock struct {
	RedeemTypes     []string
	PaymentStatuses []string
}

var (
	ErrDailyCheckinUnavailable      = infraerrors.Forbidden("CHECKIN_UNAVAILABLE", "check-in is not available for reseller customer accounts")
	ErrDailyCheckinRechargeRequired = infraerrors.Forbidden("CHECKIN_RECHARGE_REQUIRED", "recharge any amount this month to unlock daily check-in")
	ErrDailyCheckinAlreadyDone      = infraerrors.Conflict("CHECKIN_ALREADY_DONE", "already checked in today")
	ErrDailyCheckinInvalidMonth     = infraerrors.BadRequest("CHECKIN_INVALID_MONTH", "month must be YYYY-MM and not later than the current month")
)

type DailyCheckinRecord struct {
	Date            string
	DailyReward     float64
	MilestoneDays   int
	MilestoneReward float64
}

type DailyCheckinRepository interface {
	ListRange(ctx context.Context, userID int64, from, until string) ([]DailyCheckinRecord, error)
	TotalReward(ctx context.Context, userID int64) (float64, error)
	HasRecharge(ctx context.Context, userID int64, since, until time.Time, redeemTypes, paymentStatuses []string) (bool, error)
	CountRange(ctx context.Context, userID int64, from, until string) (int, error)
	// LockUser 在事务里锁住该用户行，同一用户的签到串行计数与入账。
	LockUser(ctx context.Context, userID int64) error
	// Insert 在同一用户同一天已有记录时不写入，返回 false。
	Insert(ctx context.Context, userID int64, record DailyCheckinRecord) (bool, error)
	// Credit 把签到奖励加到余额上；只加不减，余额为负的用户也能签到。
	Credit(ctx context.Context, userID int64, amount float64) (BalanceChange, error)
	// Stats 是全站的签到发放统计，按记录里当时的金额和里程碑汇总。
	Stats(ctx context.Context) (*DailyCheckinStats, error)
}

type DailyCheckinDay struct {
	Date            string  `json:"date"`
	Reward          float64 `json:"reward"`
	MilestoneDays   int     `json:"milestone_days"`
	MilestoneReward float64 `json:"milestone_reward"`
}

type DailyCheckinMilestoneView struct {
	Days      int     `json:"days"`
	Reward    float64 `json:"reward"`
	Reached   bool    `json:"reached"`
	Remaining int     `json:"remaining"`
	Reachable bool    `json:"reachable"`
}

type DailyCheckinOverview struct {
	Timezone           string                      `json:"timezone"`
	Today              string                      `json:"today"`
	NextDayInMS        int64                       `json:"next_day_in_ms"`
	CurrentMonth       string                      `json:"current_month"`
	Month              string                      `json:"month"`
	Unlocked           bool                        `json:"unlocked"`
	LockReason         string                      `json:"lock_reason,omitempty"`
	CheckedInToday     bool                        `json:"checked_in_today"`
	DailyReward        float64                     `json:"daily_reward"`
	TodayReward        float64                     `json:"today_reward"`
	TodayMilestoneDays int                         `json:"today_milestone_days"`
	Days               []DailyCheckinDay           `json:"days"`
	MonthDays          int                         `json:"month_days"`
	MonthReward        float64                     `json:"month_reward"`
	TotalReward        float64                     `json:"total_reward"`
	Milestones         []DailyCheckinMilestoneView `json:"milestones"`
}

type DailyCheckinResult struct {
	Date            string  `json:"date"`
	Reward          float64 `json:"reward"`
	MilestoneDays   int     `json:"milestone_days"`
	MilestoneReward float64 `json:"milestone_reward"`
	Total           float64 `json:"total"`
	MonthDays       int     `json:"month_days"`
	Balance         float64 `json:"balance"`
}

type DailyCheckinService struct {
	repo         DailyCheckinRepository
	resellers    ResellerRepository
	settings     SettingRepository
	entClient    *dbent.Client
	billingCache *BillingCacheService
	authCache    APIKeyAuthCacheInvalidator
}

// NewDailyCheckinService 在启动时确认系统设置里有签到规则：首次启动没有就写入根参数文件的初始值，之后不再覆盖。
func NewDailyCheckinService(repo DailyCheckinRepository, resellers ResellerRepository, settings SettingRepository, entClient *dbent.Client, billingCache *BillingCacheService, authCache APIKeyAuthCacheInvalidator) (*DailyCheckinService, error) {
	if err := ensureDailyCheckinRules(context.Background(), settings); err != nil {
		return nil, err
	}
	return &DailyCheckinService{repo: repo, resellers: resellers, settings: settings, entClient: entClient, billingCache: billingCache, authCache: authCache}, nil
}

// dailyCheckinCalendar 是站点时区里的今天和本月起止。
type dailyCheckinCalendar struct {
	today     time.Time
	month     time.Time
	nextMonth time.Time
}

func newDailyCheckinCalendar() dailyCheckinCalendar {
	now := timezone.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	month := timezone.StartOfMonth(now)
	return dailyCheckinCalendar{today: today, month: month, nextMonth: month.AddDate(0, 1, 0)}
}

func (s *DailyCheckinService) ensureEligible(ctx context.Context, userID int64) error {
	account, err := s.resellers.CustomerAccount(ctx, userID)
	if err != nil {
		return err
	}
	if account != nil {
		return ErrDailyCheckinUnavailable
	}
	return nil
}

func (s *DailyCheckinService) unlocked(ctx context.Context, userID int64, cal dailyCheckinCalendar) (bool, error) {
	return s.repo.HasRecharge(ctx, userID, cal.month, cal.nextMonth, dailyCheckinUnlock.RedeemTypes, dailyCheckinUnlock.PaymentStatuses)
}

// dailyCheckinMilestoneAt 返回本月第 days 次签到触发的里程碑。
func dailyCheckinMilestoneAt(rules DailyCheckinRules, days int) DailyCheckinMilestone {
	for _, milestone := range rules.Milestones {
		if milestone.Days == days {
			return milestone
		}
	}
	return DailyCheckinMilestone{}
}

func dailyCheckinDays(records []DailyCheckinRecord) ([]DailyCheckinDay, float64) {
	days := make([]DailyCheckinDay, 0, len(records))
	total := 0.0
	for _, record := range records {
		days = append(days, DailyCheckinDay{Date: record.Date, Reward: record.DailyReward + record.MilestoneReward, MilestoneDays: record.MilestoneDays, MilestoneReward: record.MilestoneReward})
		total += record.DailyReward + record.MilestoneReward
	}
	// 金额按余额的八位小数取整，避免浮点累加的尾数。
	return days, QuantizeUsageBillingAmount(total)
}

// Overview 返回 month（YYYY-MM，空为本月）的签到日历，以及本月是否开启、今天是否已签。
func (s *DailyCheckinService) Overview(ctx context.Context, userID int64, month string) (*DailyCheckinOverview, error) {
	if err := s.ensureEligible(ctx, userID); err != nil {
		return nil, err
	}
	rules, err := s.rules(ctx)
	if err != nil {
		return nil, err
	}
	cal := newDailyCheckinCalendar()
	viewed := cal.month
	if month != "" {
		parsed, err := time.ParseInLocation(dailyCheckinMonthLayout, month, cal.month.Location())
		if err != nil || parsed.After(cal.month) {
			return nil, ErrDailyCheckinInvalidMonth
		}
		viewed = parsed
	}
	viewedNext := viewed.AddDate(0, 1, 0)
	currentRecords, err := s.repo.ListRange(ctx, userID, cal.month.Format(dailyCheckinDateLayout), cal.nextMonth.Format(dailyCheckinDateLayout))
	if err != nil {
		return nil, err
	}
	viewedRecords := currentRecords
	if !viewed.Equal(cal.month) {
		if viewedRecords, err = s.repo.ListRange(ctx, userID, viewed.Format(dailyCheckinDateLayout), viewedNext.Format(dailyCheckinDateLayout)); err != nil {
			return nil, err
		}
	}
	total, err := s.repo.TotalReward(ctx, userID)
	if err != nil {
		return nil, err
	}
	unlocked, err := s.unlocked(ctx, userID, cal)
	if err != nil {
		return nil, err
	}

	todayKey := cal.today.Format(dailyCheckinDateLayout)
	checkedToday := false
	for _, record := range currentRecords {
		checkedToday = checkedToday || record.Date == todayKey
	}
	days, monthReward := dailyCheckinDays(viewedRecords)
	out := &DailyCheckinOverview{
		Timezone: timezone.Name(), Today: todayKey,
		NextDayInMS:  max(1, time.Until(cal.today.AddDate(0, 0, 1)).Milliseconds()),
		CurrentMonth: cal.month.Format(dailyCheckinMonthLayout), Month: viewed.Format(dailyCheckinMonthLayout),
		Unlocked: unlocked, CheckedInToday: checkedToday, DailyReward: rules.DailyReward,
		Days: days, MonthDays: len(days), MonthReward: monthReward, TotalReward: total,
		Milestones: make([]DailyCheckinMilestoneView, 0, len(rules.Milestones)),
	}
	if !unlocked {
		out.LockReason = "recharge_required"
	}
	if !checkedToday {
		next := dailyCheckinMilestoneAt(rules, len(currentRecords)+1)
		out.TodayReward = QuantizeUsageBillingAmount(rules.DailyReward + next.Reward)
		out.TodayMilestoneDays = next.Days
	}
	// 本月剩下还能签的天数：从今天（今天已签则从明天）到月底。
	daysLeft := cal.nextMonth.AddDate(0, 0, -1).Day() - cal.today.Day() + 1
	if checkedToday {
		daysLeft--
	}
	// 已达成看这个月实际发过的里程碑；里程碑只在第 N 次签到那一次发，月中新加的、天数已经签过去的档本月领不到。
	awarded := make(map[int]bool, len(viewedRecords))
	for _, record := range viewedRecords {
		awarded[record.MilestoneDays] = true
	}
	for _, milestone := range rules.Milestones {
		view := DailyCheckinMilestoneView{Days: milestone.Days, Reward: milestone.Reward, Reached: awarded[milestone.Days]}
		view.Remaining = max(milestone.Days-out.MonthDays, 0)
		view.Reachable = view.Reached || (viewed.Equal(cal.month) && out.MonthDays < milestone.Days && out.MonthDays+daysLeft >= milestone.Days)
		out.Milestones = append(out.Milestones, view)
	}
	return out, nil
}

// CheckIn 在一个事务里写下今天的签到并把奖励加到余额；同一天重复签到只成功一次。
func (s *DailyCheckinService) CheckIn(ctx context.Context, userID int64) (*DailyCheckinResult, error) {
	if err := s.ensureEligible(ctx, userID); err != nil {
		return nil, err
	}
	cal := newDailyCheckinCalendar()
	unlocked, err := s.unlocked(ctx, userID, cal)
	if err != nil {
		return nil, err
	}
	if !unlocked {
		return nil, ErrDailyCheckinRechargeRequired
	}
	// 按签到这一刻的规则发放，记录里存下当时的金额；之后改规则不影响已发的记录。
	rules, err := s.rules(ctx)
	if err != nil {
		return nil, err
	}

	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)

	// 先锁住用户行再数本月天数：同一用户的签到（含跨零点的两天）串行执行，里程碑不会多发或漏发；
	// 同一天的第二次在唯一键上不写入。
	if err := s.repo.LockUser(txCtx, userID); err != nil {
		return nil, err
	}
	signed, err := s.repo.CountRange(txCtx, userID, cal.month.Format(dailyCheckinDateLayout), cal.nextMonth.Format(dailyCheckinDateLayout))
	if err != nil {
		return nil, err
	}
	milestone := dailyCheckinMilestoneAt(rules, signed+1)
	record := DailyCheckinRecord{Date: cal.today.Format(dailyCheckinDateLayout), DailyReward: rules.DailyReward, MilestoneDays: milestone.Days, MilestoneReward: milestone.Reward}
	inserted, err := s.repo.Insert(txCtx, userID, record)
	if err != nil {
		return nil, err
	}
	if !inserted {
		return nil, ErrDailyCheckinAlreadyDone
	}
	total := QuantizeUsageBillingAmount(record.DailyReward + record.MilestoneReward)
	change, err := s.repo.Credit(txCtx, userID, total)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	s.authCache.InvalidateAuthCacheByUserID(ctx, userID)
	if err := s.billingCache.InvalidateUserBalance(ctx, userID); err != nil {
		logger.LegacyPrintf("service.daily_checkin", "invalidate user balance cache failed: user_id=%d err=%v", userID, err)
	}
	return &DailyCheckinResult{
		Date: record.Date, Reward: record.DailyReward, MilestoneDays: record.MilestoneDays, MilestoneReward: record.MilestoneReward,
		Total: total, MonthDays: signed + 1, Balance: change.New,
	}, nil
}

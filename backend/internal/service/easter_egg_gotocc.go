package service

import (
	"context"
	"encoding/json"
	"errors"

	dbent "github.com/LuckyKuang/sub2api-plus/ent"
	infraerrors "github.com/LuckyKuang/sub2api-plus/internal/pkg/errors"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/logger"
)

// 彩蛋：用户端控制台里的像素小家伙偶尔从面板边缘探出来，点中就把额度加到个人余额。
// 全站每天共用一个发现次数上限（为 0 即关闭），同一人每天最多领一次；站长客户的额度由站长管理，不参与。
// 上限和每次金额存在系统设置 gotocc_easter_egg_rules，由管理端「签到中心」修改；首次启动没有这个键就写入
// 根目录 easter-egg.json 的 initial_rules（tools/generate_easter_egg.py 生成 easter_egg_config_gotocc.go），
// 之后以系统设置为准，读不到就报错。出现的节奏只在前端，直接读同一个根参数文件。日期按站点时区。

const SettingKeyEasterEggRules = "gotocc_easter_egg_rules"

// EasterEggRules 是全站每天最多被发现几次，以及每次发现送多少额度。
type EasterEggRules struct {
	DailyLimit int     `json:"daily_limit"`
	Reward     float64 `json:"reward"`
}

var (
	ErrEasterEggUnavailable    = infraerrors.Forbidden("EASTER_EGG_UNAVAILABLE", "the easter egg is not available for reseller customer accounts")
	ErrEasterEggAlreadyFound   = infraerrors.Conflict("EASTER_EGG_ALREADY_FOUND", "already found the easter egg today")
	ErrEasterEggLimitInvalid   = infraerrors.BadRequest("EASTER_EGG_LIMIT_INVALID", "daily limit must be a whole number not less than 0")
	ErrEasterEggRewardNegative = infraerrors.BadRequest("EASTER_EGG_REWARD_NEGATIVE", "reward must not be negative")
)

type EasterEggRepository interface {
	// LockRules 在事务里锁住系统设置里的彩蛋规则行并读出：全站的领取在这一行上排队，名额不会超发。
	LockRules(ctx context.Context) (string, error)
	CountDay(ctx context.Context, date string) (int, error)
	HasFound(ctx context.Context, userID int64, date string) (bool, error)
	// Insert 在同一用户同一天已有记录时不写入，返回 false。
	Insert(ctx context.Context, userID int64, date string, reward float64) (bool, error)
	// Credit 把彩蛋额度加到余额上；只加不减，余额为负的用户也能领。
	Credit(ctx context.Context, userID int64, amount float64) (BalanceChange, error)
	// Stats 是 date 当天和累计的发现次数、累计送出，按记录里当时的金额汇总。
	Stats(ctx context.Context, date string) (*EasterEggStats, error)
}

// EasterEggStatus 是这个人现在能不能遇到彩蛋：不是站长客户、今天全站还有名额、他今天还没领过。
type EasterEggStatus struct {
	Available bool `json:"available"`
}

// EasterEggResult 是点中之后的结果；Found 为 false 是今天的名额刚被别人领完，不发额度。
type EasterEggResult struct {
	Found   bool    `json:"found"`
	Reward  float64 `json:"reward"`
	Balance float64 `json:"balance"`
}

type EasterEggStats struct {
	Today       string  `json:"today"`
	TodayFound  int64   `json:"today_found"`
	TotalFound  int64   `json:"total_found"`
	TotalReward float64 `json:"total_reward"`
}

type EasterEggAdminView struct {
	Rules EasterEggRules  `json:"rules"`
	Stats *EasterEggStats `json:"stats"`
}

type EasterEggService struct {
	repo         EasterEggRepository
	resellers    ResellerRepository
	settings     SettingRepository
	entClient    *dbent.Client
	billingCache *BillingCacheService
	authCache    APIKeyAuthCacheInvalidator
}

// NewEasterEggService 在启动时确认系统设置里有彩蛋规则：首次启动没有就写入根参数文件的初始值，之后不再覆盖。
func NewEasterEggService(repo EasterEggRepository, resellers ResellerRepository, settings SettingRepository, entClient *dbent.Client, billingCache *BillingCacheService, authCache APIKeyAuthCacheInvalidator) (*EasterEggService, error) {
	if err := ensureEasterEggRules(context.Background(), settings); err != nil {
		return nil, err
	}
	return &EasterEggService{repo: repo, resellers: resellers, settings: settings, entClient: entClient, billingCache: billingCache, authCache: authCache}, nil
}

func ensureEasterEggRules(ctx context.Context, settings SettingRepository) error {
	_, err := settings.GetValue(ctx, SettingKeyEasterEggRules)
	if !errors.Is(err, ErrSettingNotFound) {
		return err
	}
	encoded, err := json.Marshal(easterEggInitialRules)
	if err != nil {
		return err
	}
	return settings.Set(ctx, SettingKeyEasterEggRules, string(encoded))
}

func (s *EasterEggService) rules(ctx context.Context) (EasterEggRules, error) {
	raw, err := s.settings.GetValue(ctx, SettingKeyEasterEggRules)
	if err != nil {
		return EasterEggRules{}, err
	}
	return decodeEasterEggRules(raw)
}

func decodeEasterEggRules(raw string) (EasterEggRules, error) {
	var rules EasterEggRules
	err := json.Unmarshal([]byte(raw), &rules)
	return rules, err
}

// easterEggToday 是站点时区里的今天，与签到同一套日历。
func easterEggToday() string {
	return newDailyCheckinCalendar().today.Format(dailyCheckinDateLayout)
}

func (s *EasterEggService) isCustomer(ctx context.Context, userID int64) (bool, error) {
	account, err := s.resellers.CustomerAccount(ctx, userID)
	return account != nil, err
}

// Status 告诉前端这次能不能让小家伙出现。
func (s *EasterEggService) Status(ctx context.Context, userID int64) (*EasterEggStatus, error) {
	customer, err := s.isCustomer(ctx, userID)
	if err != nil {
		return nil, err
	}
	if customer {
		return &EasterEggStatus{}, nil
	}
	rules, err := s.rules(ctx)
	if err != nil {
		return nil, err
	}
	today := easterEggToday()
	found, err := s.repo.CountDay(ctx, today)
	if err != nil {
		return nil, err
	}
	mine, err := s.repo.HasFound(ctx, userID, today)
	if err != nil {
		return nil, err
	}
	return &EasterEggStatus{Available: found < rules.DailyLimit && !mine}, nil
}

// Claim 是点中小家伙：在一个事务里锁住规则行，确认这个人今天没领过、全站今天还有名额，
// 写下发现记录并把额度加到余额。两个人同时抢最后一个名额时在规则行上排队，只有先到的写入。
func (s *EasterEggService) Claim(ctx context.Context, userID int64) (*EasterEggResult, error) {
	customer, err := s.isCustomer(ctx, userID)
	if err != nil {
		return nil, err
	}
	if customer {
		return nil, ErrEasterEggUnavailable
	}

	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)

	raw, err := s.repo.LockRules(txCtx)
	if err != nil {
		return nil, err
	}
	rules, err := decodeEasterEggRules(raw)
	if err != nil {
		return nil, err
	}
	today := easterEggToday()
	mine, err := s.repo.HasFound(txCtx, userID, today)
	if err != nil {
		return nil, err
	}
	if mine {
		return nil, ErrEasterEggAlreadyFound
	}
	found, err := s.repo.CountDay(txCtx, today)
	if err != nil {
		return nil, err
	}
	if found >= rules.DailyLimit {
		return &EasterEggResult{}, nil
	}
	inserted, err := s.repo.Insert(txCtx, userID, today, rules.Reward)
	if err != nil {
		return nil, err
	}
	if !inserted {
		return nil, ErrEasterEggAlreadyFound
	}
	change, err := s.repo.Credit(txCtx, userID, rules.Reward)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	s.authCache.InvalidateAuthCacheByUserID(ctx, userID)
	if err := s.billingCache.InvalidateUserBalance(ctx, userID); err != nil {
		logger.LegacyPrintf("service.easter_egg", "invalidate user balance cache failed: user_id=%d err=%v", userID, err)
	}
	return &EasterEggResult{Found: true, Reward: rules.Reward, Balance: change.New}, nil
}

// AdminOverview 是管理端签到中心里的彩蛋：当前规则、今天和累计的发现次数、累计送出。
func (s *EasterEggService) AdminOverview(ctx context.Context) (*EasterEggAdminView, error) {
	rules, err := s.rules(ctx)
	if err != nil {
		return nil, err
	}
	stats, err := s.repo.Stats(ctx, easterEggToday())
	if err != nil {
		return nil, err
	}
	return &EasterEggAdminView{Rules: rules, Stats: stats}, nil
}

// UpdateRules 保存新规则，之后的领取按新规则：次数是不小于 0 的整数（0 即关闭），金额不小于 0，按余额精度取整。
func (s *EasterEggService) UpdateRules(ctx context.Context, rules EasterEggRules) (*EasterEggAdminView, error) {
	if rules.DailyLimit < 0 {
		return nil, ErrEasterEggLimitInvalid
	}
	if rules.Reward < 0 {
		return nil, ErrEasterEggRewardNegative
	}
	rules.Reward = QuantizeUsageBillingAmount(rules.Reward)
	encoded, err := json.Marshal(rules)
	if err != nil {
		return nil, err
	}
	if err := s.settings.Set(ctx, SettingKeyEasterEggRules, string(encoded)); err != nil {
		return nil, err
	}
	return s.AdminOverview(ctx)
}

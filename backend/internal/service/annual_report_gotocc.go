package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
	"sync"
	"time"

	dbent "github.com/LuckyKuang/sub2api-plus/ent"
	"github.com/LuckyKuang/sub2api-plus/internal/config"
	infraerrors "github.com/LuckyKuang/sub2api-plus/internal/pkg/errors"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/logger"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/resellersite"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/timezone"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const SettingKeyAnnualReport = "gotocc_annual_report_settings"

var (
	ErrAnnualReportUnavailable = infraerrors.Forbidden("ANNUAL_REPORT_UNAVAILABLE", "Annual report unavailable")
	ErrAnnualReportYear        = infraerrors.BadRequest("INVALID_ANNUAL_REPORT_YEAR", "Invalid annual report year")
	ErrAnnualReportSettings    = infraerrors.BadRequest("INVALID_ANNUAL_REPORT_SETTINGS", "Invalid annual report settings")
	ErrAnnualSequence          = infraerrors.New(422, "WRONG_KEY_SEQUENCE", "Incorrect key sequence")
)

type AnnualReportRepository interface {
	InitSettings(context.Context, string) error
	LockSettings(context.Context) (string, error)
	Meta(context.Context, int64, *AnnualReportMeta) error
	Stats(context.Context, int) (AnnualReportStats, error)
	Snapshot(context.Context, int64, int, time.Time) (*AnnualReportResponse, error)
	Store(context.Context, int64, *AnnualReportResponse, time.Time) error
	Live(context.Context, int64, AnnualPeriod, AnnualReportSettings) (AnnualLive, error)
	InsertClaim(context.Context, int64, int, *AnnualClaim) error
	Aggregate(context.Context, int64, AnnualPeriod, *AnnualReportResponse) error
	Distribution(context.Context, AnnualPeriod) (*AnnualDistribution, error)
}

// Start inclusive, End exclusive. Cut off at the generation instant in the current year.
type AnnualPeriod struct {
	Year       int
	Start, End time.Time
}

func annualPeriod(year int, now time.Time) AnnualPeriod {
	start := time.Date(year, 1, 1, 0, 0, 0, 0, timezone.Location())
	end := start.AddDate(1, 0, 0)
	if now.Before(end) {
		end = now
	}
	return AnnualPeriod{Year: year, Start: start, End: end}
}

type AnnualLive struct {
	InviteCode string
	Egg        AnnualEgg
	Balance    float64
}

type AnnualReportService struct {
	repo          AnnualReportRepository
	resellers     ResellerRepository
	settings      SettingRepository
	site          *SettingService
	entClient     *dbent.Client
	billingCache  *BillingCacheService
	authCache     APIKeyAuthCacheInvalidator
	secret        []byte
	redis         *redis.Client
	distributions sync.Map
	loads         singleflight.Group
}

func NewAnnualReportService(repo AnnualReportRepository, resellers ResellerRepository, settings SettingRepository, site *SettingService, client *dbent.Client, billingCache *BillingCacheService, authCache APIKeyAuthCacheInvalidator, cfg *config.Config, cache *redis.Client) (*AnnualReportService, error) {
	defaults, err := json.Marshal(annualReportInitialSettings)
	if err != nil {
		return nil, err
	}
	if err = repo.InitSettings(context.Background(), string(defaults)); err != nil {
		return nil, err
	}
	secret := cfg.JWT.Secret
	if secret == "" {
		secret = "gotocc/annual-report/reverse-4"
	}
	return &AnnualReportService{repo: repo, resellers: resellers, settings: settings, site: site, entClient: client, billingCache: billingCache, authCache: authCache, secret: []byte(secret), redis: cache}, nil
}

func validAnnualYear(year int) bool {
	return year >= annualReportMinYear && year <= timezone.Now().Year()
}

func (s *AnnualReportService) config(ctx context.Context) (AnnualReportSettings, error) {
	var cfg AnnualReportSettings
	raw, err := s.settings.GetValue(ctx, SettingKeyAnnualReport)
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal([]byte(raw), &cfg)
	return cfg, err
}

func (s *AnnualReportService) RequireMainSite(ctx context.Context, id int64) error {
	if resellersite.IsCustomer(ctx) {
		return ErrAnnualReportUnavailable
	}
	account, err := s.resellers.CustomerAccount(ctx, id)
	if err != nil {
		return err
	}
	if account != nil {
		return ErrAnnualReportUnavailable
	}
	return nil
}

func (s *AnnualReportService) available(ctx context.Context, id int64) (AnnualReportSettings, error) {
	if err := s.RequireMainSite(ctx, id); err != nil {
		return AnnualReportSettings{}, err
	}
	cfg, err := s.config(ctx)
	if err == nil && !cfg.Enabled {
		return cfg, ErrAnnualReportUnavailable
	}
	return cfg, err
}

func (s *AnnualReportService) Meta(ctx context.Context, id int64) (*AnnualReportMeta, error) {
	cfg, err := s.available(ctx, id)
	if err == ErrAnnualReportUnavailable {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	meta := &AnnualReportMeta{Available: true, Enabled: true, ActiveYear: cfg.ActiveYear, ShowEntryBanner: cfg.ShowEntryBanner}
	for year := timezone.Now().Year(); year >= annualReportMinYear; year-- {
		meta.AvailableYears = append(meta.AvailableYears, year)
	}
	return meta, s.repo.Meta(ctx, id, meta)
}

func (s *AnnualReportService) Admin(ctx context.Context, year int) (*AnnualReportAdmin, error) {
	cfg, err := s.config(ctx)
	if err != nil {
		return nil, err
	}
	if year == 0 {
		year = cfg.ActiveYear
	}
	if !validAnnualYear(year) {
		return nil, ErrAnnualReportYear
	}
	stats, err := s.repo.Stats(ctx, year)
	if err != nil {
		return nil, err
	}
	stats.RemainingClaims = -1
	if cfg.EasterEggMaxClaims > 0 {
		stats.RemainingClaims = max(0, cfg.EasterEggMaxClaims-int(stats.EggClaims))
	}
	return &AnnualReportAdmin{Settings: cfg, Stats: stats}, nil
}

func (s *AnnualReportService) Update(ctx context.Context, cfg AnnualReportSettings) (*AnnualReportAdmin, error) {
	if !validAnnualYear(cfg.ActiveYear) || cfg.EasterEggRewardAmount < 0 || cfg.EasterEggRewardAmount > 1000 || cfg.EasterEggMaxClaims < 0 || cfg.EasterEggDoubleChance < 0 || cfg.EasterEggDoubleChance > 100 {
		return nil, ErrAnnualReportSettings
	}
	cfg.EasterEggRewardAmount = QuantizeUsageBillingAmount(cfg.EasterEggRewardAmount)
	raw, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	if err = s.settings.Set(ctx, SettingKeyAnnualReport, string(raw)); err != nil {
		return nil, err
	}
	return s.Admin(ctx, cfg.ActiveYear)
}

func (s *AnnualReportService) Report(ctx context.Context, id int64, year int, refresh bool) (*AnnualReportResponse, error) {
	cfg, err := s.available(ctx, id)
	if err != nil {
		return nil, err
	}
	if !validAnnualYear(year) {
		return nil, ErrAnnualReportYear
	}
	now := timezone.Now()
	p := annualPeriod(year, now)
	var report *AnnualReportResponse
	if !refresh {
		// A report cached before the year ended cannot serve as its final edition.
		since := p.End.Add(-time.Microsecond)
		if year == now.Year() {
			since = now.Add(-annualReportTTLMinutes * time.Minute)
		}
		report, err = s.repo.Snapshot(ctx, id, year, since)
		if err != nil {
			return nil, err
		}
	}
	if report == nil {
		end := p.End
		if year < now.Year() {
			end = end.AddDate(0, 0, -1)
		}
		report = &AnnualReportResponse{
			Year: year, Timezone: timezone.Name(), PeriodStart: p.Start.Format(time.DateOnly),
			PeriodEnd: end.Format(time.DateOnly), IsPartialYear: year == now.Year(),
			GeneratedAt: now, State: "empty", SiteName: s.site.GetSiteName(ctx),
		}
		if err = s.repo.Aggregate(ctx, id, p, report); err != nil {
			return nil, err
		}
		site, err := s.distribution(ctx, p)
		if err != nil {
			return nil, err
		}
		report.SitePulse = site.Pulse
		if report.Data != nil {
			report.State = "ready"
			report.Data.complete(site)
		}
		if err = s.repo.Store(ctx, id, report, p.End); err != nil {
			return nil, err
		}
	}
	live, err := s.repo.Live(ctx, id, p, cfg)
	if err != nil {
		return nil, err
	}
	report.InviteCode = live.InviteCode
	report.EasterEgg = &live.Egg
	if live.Egg.Enabled && live.Egg.Eligible {
		report.EasterEgg.ClueSequence = s.clues(id, year)
	}
	return report, nil
}

func (s *AnnualReportService) clues(id int64, year int) []int {
	mac := hmac.New(sha256.New, s.secret)
	fmt.Fprintf(mac, "annual-report:%d:%d", id, year)
	digest := mac.Sum(nil)
	symbols := []int{0, 1, 2, 3, 4, 5, 6, 7}
	for i := 0; i < 4; i++ {
		j := i + int(digest[i])%(len(symbols)-i)
		symbols[i], symbols[j] = symbols[j], symbols[i]
	}
	return symbols[:4]
}

func (s *AnnualReportService) Claim(ctx context.Context, id int64, year int, keys []int) (*AnnualClaim, error) {
	cfg, err := s.available(ctx, id)
	if err != nil {
		return nil, err
	}
	if !cfg.EasterEggEnabled {
		return nil, ErrAnnualReportUnavailable
	}
	if !validAnnualYear(year) {
		return nil, ErrAnnualReportYear
	}
	if len(keys) > 0 {
		clues := s.clues(id, year)
		if len(keys) != len(clues) {
			return nil, ErrAnnualSequence
		}
		for i, key := range keys {
			if key != clues[len(clues)-1-i] {
				return nil, ErrAnnualSequence
			}
		}
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)
	// Serialize last-slot decisions with claims and administrator edits on the same settings row.
	raw, err := s.repo.LockSettings(txCtx)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, err
	}
	if !cfg.Enabled || !cfg.EasterEggEnabled {
		return nil, ErrAnnualReportUnavailable
	}
	if err = s.RequireMainSite(txCtx, id); err != nil {
		return nil, err
	}
	live, err := s.repo.Live(txCtx, id, annualPeriod(year, timezone.Now()), cfg)
	if err != nil {
		return nil, err
	}
	if live.Egg.Claimed {
		return nil, infraerrors.Conflict("ANNUAL_REPORT_ALREADY_CLAIMED", "Reward already claimed for this year")
	}
	if live.Egg.SoldOut {
		return &AnnualClaim{SoldOut: true, Balance: live.Balance}, nil
	}
	if !live.Egg.Eligible {
		return nil, infraerrors.Forbidden("ANNUAL_REPORT_USAGE_REQUIRED", "Usage required for this year")
	}
	roll, err := rand.Int(rand.Reader, big.NewInt(100))
	if err != nil {
		return nil, err
	}
	result := &AnnualClaim{Claimed: true, RewardAmount: cfg.EasterEggRewardAmount, Doubled: int(roll.Int64()) < cfg.EasterEggDoubleChance, Balance: live.Balance}
	if result.Doubled {
		result.RewardAmount *= 2
	}
	result.RewardAmount = QuantizeUsageBillingAmount(result.RewardAmount)
	if err = s.repo.InsertClaim(txCtx, id, year, result); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	cacheCtx := context.WithoutCancel(ctx)
	s.authCache.InvalidateAuthCacheByUserID(cacheCtx, id)
	if err = s.billingCache.InvalidateUserBalance(cacheCtx, id); err != nil {
		logger.LegacyPrintf("service.annual_report", "invalidate balance user_id=%d err=%v", id, err)
	}
	return result, nil
}

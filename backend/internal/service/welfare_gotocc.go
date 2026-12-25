package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math"
	"math/big"
	"strings"
	"time"

	dbent "github.com/LuckyKuang/sub2api-plus/ent"
	infraerrors "github.com/LuckyKuang/sub2api-plus/internal/pkg/errors"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/timezone"
)

const RedeemTypeWelfareBalance = "welfare_balance"

var (
	ErrWelfareNotFound          = infraerrors.NotFound("WELFARE_NOT_FOUND", "welfare pack not found")
	ErrWelfareOverlap           = infraerrors.Conflict("WELFARE_OVERLAP", "welfare periods must not overlap")
	ErrWelfareHasClaims         = infraerrors.Conflict("WELFARE_HAS_CLAIMS", "cannot delete a pack with claims")
	ErrWelfareCountBelowClaimed = infraerrors.BadRequest("WELFARE_COUNT_BELOW_CLAIMED", "total count is below the number of claims")
	ErrWelfareCodeIssued        = infraerrors.Conflict("WELFARE_CODE_ISSUED", "issued welfare codes cannot be deleted or expired")
)

type WelfarePeriod struct {
	ID         int64     `json:"id"`
	IssueNo    int64     `json:"issue_no"`
	Title      string    `json:"title"`
	Amount     float64   `json:"amount"`
	TotalCount int       `json:"total_count"`
	OpensAt    time.Time `json:"opens_at"`
	ClosesAt   time.Time `json:"closes_at"`
	Status     string    `json:"status"`
}

func (p WelfarePeriod) StatusAt(now time.Time) string {
	if now.Before(p.OpensAt) {
		return "upcoming"
	}
	if !now.Before(p.ClosesAt) {
		return "ended"
	}
	return "open"
}

type WelfareInput struct {
	Title           string    `json:"title"`
	Amount          float64   `json:"amount"`
	TotalCount      int       `json:"total_count"`
	DoubleChance    int       `json:"double_chance"`
	RequireRecharge bool      `json:"require_recharge"`
	OpensAt         time.Time `json:"opens_at"`
	ClosesAt        time.Time `json:"closes_at"`
}

type AdminWelfarePack struct {
	WelfarePeriod
	DoubleChance    int       `json:"double_chance"`
	RequireRecharge bool      `json:"require_recharge"`
	ClaimedCount    int       `json:"claimed_count"`
	DoubledCount    int       `json:"doubled_count"`
	SentAmount      float64   `json:"sent_amount"`
	RedeemedAmount  float64   `json:"redeemed_amount"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type WelfareCode struct {
	Code   string     `json:"code"`
	Amount float64    `json:"amount"`
	Used   bool       `json:"used"`
	UsedAt *time.Time `json:"used_at"`
}

type AdminWelfareCode struct {
	WelfareCode
	UsedBy *int64 `json:"used_by"`
}

type WelfareClaim struct {
	ClaimedAt   time.Time     `json:"claimed_at"`
	Doubled     bool          `json:"doubled"`
	TotalAmount float64       `json:"total_amount"`
	Codes       []WelfareCode `json:"codes"`
}

type AdminWelfareClaim struct {
	ID          int64              `json:"id"`
	UserID      int64              `json:"user_id"`
	UserEmail   string             `json:"user_email"`
	Username    string             `json:"username"`
	ClaimedAt   time.Time          `json:"claimed_at"`
	Doubled     bool               `json:"doubled"`
	TotalAmount float64            `json:"total_amount"`
	UsedAmount  float64            `json:"used_amount"`
	Codes       []AdminWelfareCode `json:"codes"`
}

type WelfarePack struct {
	WelfarePeriod
	RequireRecharge bool          `json:"-"`
	RemainingCount  int           `json:"remaining_count"`
	DoubleEnabled   bool          `json:"double_enabled"`
	LockReason      string        `json:"lock_reason"`
	Claim           *WelfareClaim `json:"claim"`
}

type AdminWelfareStats struct {
	TotalAmount    float64 `json:"total_amount"`
	ClaimedCount   int64   `json:"claimed_count"`
	OpenedCount    int64   `json:"opened_count"`
	RedeemedAmount float64 `json:"redeemed_amount"`
	UserCount      int64   `json:"user_count"`
}

type WelfareOverview struct {
	Timezone   string       `json:"timezone"`
	Today      string       `json:"today"`
	ServerTime time.Time    `json:"server_time"`
	Pack       *WelfarePack `json:"pack"`
}

type AdminWelfareOverview struct {
	Timezone   string             `json:"timezone"`
	ServerTime time.Time          `json:"server_time"`
	Stats      AdminWelfareStats  `json:"stats"`
	Items      []AdminWelfarePack `json:"items"`
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
}

type WelfareRepository interface {
	Stats(context.Context, time.Time) (AdminWelfareStats, int64, error)
	UserPacks(ctx context.Context, userID int64, now time.Time, history bool, offset, limit int) ([]WelfarePack, int64, error)
	AdminPacks(ctx context.Context, id int64, now time.Time, offset, limit int) ([]AdminWelfarePack, error)
	Claims(ctx context.Context, packID int64, offset, limit int) ([]AdminWelfareClaim, int64, error)
	Save(ctx context.Context, id int64, in WelfareInput) (int64, error)
	Delete(ctx context.Context, id int64) error
	LockPack(ctx context.Context, id int64) (*AdminWelfarePack, error)
	Claimed(ctx context.Context, packID, userID int64) (bool, error)
	InsertClaim(ctx context.Context, packID, userID int64, claim WelfareClaim) error
}

type WelfareService struct {
	repo     WelfareRepository
	checkins *DailyCheckinService
	client   *dbent.Client
}

func NewWelfareService(repo WelfareRepository, checkins *DailyCheckinService, client *dbent.Client) *WelfareService {
	return &WelfareService{repo: repo, checkins: checkins, client: client}
}

func (s *WelfareService) eligible(ctx context.Context, userID int64) error {
	err := s.checkins.ensureEligible(ctx, userID)
	if errors.Is(err, ErrDailyCheckinUnavailable) {
		return infraerrors.Forbidden("WELFARE_UNAVAILABLE", "welfare is not available for reseller customer accounts")
	}
	return err
}

func (s *WelfareService) Overview(ctx context.Context, userID int64) (*WelfareOverview, error) {
	if err := s.eligible(ctx, userID); err != nil {
		return nil, err
	}
	now := timezone.Now()
	result := &WelfareOverview{Timezone: timezone.Name(), Today: now.Format(time.DateOnly), ServerTime: now}
	packs, _, err := s.repo.UserPacks(ctx, userID, now, false, 0, 1)
	if err != nil {
		return nil, err
	}
	if len(packs) > 0 {
		p := &packs[0]
		if p.RequireRecharge && p.Claim == nil && p.Status != "ended" {
			unlocked, err := s.checkins.unlocked(ctx, userID, newDailyCheckinCalendar())
			if err != nil {
				return nil, err
			}
			if !unlocked {
				p.LockReason = "recharge_required"
			}
		}
		result.Pack = p
	}
	return result, nil
}

func (s *WelfareService) History(ctx context.Context, userID int64, page, size int) ([]WelfarePack, int64, error) {
	if err := s.eligible(ctx, userID); err != nil {
		return nil, 0, err
	}
	return s.repo.UserPacks(ctx, userID, timezone.Now(), true, (page-1)*size, size)
}

func (s *WelfareService) Claim(ctx context.Context, userID, id int64) (*WelfarePack, error) {
	if err := s.eligible(ctx, userID); err != nil {
		return nil, err
	}
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	ctx = dbent.NewTxContext(ctx, tx)
	p, err := s.repo.LockPack(ctx, id)
	if err != nil {
		return nil, err
	}
	// 以拿到行锁后的时间和份数判定，等待期间可能已经结束或被领完。
	now := timezone.Now()
	p.Status = p.StatusAt(now)
	if p.Status != "open" {
		return nil, infraerrors.Conflict("WELFARE_NOT_OPEN", "welfare pack is not open")
	}
	claimed, err := s.repo.Claimed(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	if claimed {
		return nil, infraerrors.Conflict("WELFARE_ALREADY_CLAIMED", "already claimed this pack")
	}
	if p.ClaimedCount >= p.TotalCount {
		return nil, infraerrors.Conflict("WELFARE_SOLD_OUT", "welfare pack is sold out")
	}
	if p.RequireRecharge {
		ok, err := s.checkins.unlocked(ctx, userID, newDailyCheckinCalendar())
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, infraerrors.Forbidden("WELFARE_RECHARGE_REQUIRED", "recharge this month to claim this pack")
		}
	}
	draw, err := rand.Int(rand.Reader, big.NewInt(100))
	if err != nil {
		return nil, err
	}
	claim := WelfareClaim{ClaimedAt: now, Doubled: int(draw.Int64()) < p.DoubleChance}
	n := 1
	if claim.Doubled {
		n++
	}
	claim.TotalAmount = QuantizeUsageBillingAmount(float64(n) * p.Amount)
	for range n {
		code, err := GenerateRedeemCode()
		if err != nil {
			return nil, err
		}
		claim.Codes = append(claim.Codes, WelfareCode{Code: code, Amount: p.Amount})
	}
	if err := s.repo.InsertClaim(ctx, id, userID, claim); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &WelfarePack{WelfarePeriod: p.WelfarePeriod, RemainingCount: p.TotalCount - p.ClaimedCount - 1, DoubleEnabled: p.DoubleChance > 0, Claim: &claim}, nil
}

func (s *WelfareService) AdminOverview(ctx context.Context, page, size int) (*AdminWelfareOverview, error) {
	now := timezone.Now()
	stats, total, err := s.repo.Stats(ctx, now)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.AdminPacks(ctx, 0, now, (page-1)*size, size)
	if err != nil {
		return nil, err
	}
	return &AdminWelfareOverview{Timezone: timezone.Name(), ServerTime: now, Stats: stats, Items: items, Total: total, Page: page, PageSize: size}, nil
}

func (s *WelfareService) Save(ctx context.Context, id int64, in WelfareInput) (*AdminWelfarePack, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Amount = QuantizeUsageBillingAmount(in.Amount)
	switch {
	case in.Title == "":
		return nil, infraerrors.BadRequest("WELFARE_TITLE_REQUIRED", "title is required")
	case in.Amount <= 0 || in.Amount >= 1e12:
		return nil, infraerrors.BadRequest("WELFARE_AMOUNT_INVALID", "amount must be positive and fit the balance precision")
	case in.TotalCount < 1 || in.TotalCount > math.MaxInt32:
		return nil, infraerrors.BadRequest("WELFARE_COUNT_INVALID", "invalid total count")
	case in.DoubleChance < 0 || in.DoubleChance > 100:
		return nil, infraerrors.BadRequest("WELFARE_CHANCE_INVALID", "double chance must be between 0 and 100")
	case in.OpensAt.IsZero() || !in.ClosesAt.After(in.OpensAt):
		return nil, infraerrors.BadRequest("WELFARE_TIME_INVALID", "closing time must be after opening time")
	}
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	ctx = dbent.NewTxContext(ctx, tx)
	id, err = s.repo.Save(ctx, id, in)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.AdminPacks(ctx, id, timezone.Now(), 0, 1)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &items[0], nil
}

func (s *WelfareService) Delete(ctx context.Context, id int64) error { return s.repo.Delete(ctx, id) }

func (s *WelfareService) Claims(ctx context.Context, id int64, page, size int) ([]AdminWelfareClaim, int64, error) {
	return s.repo.Claims(ctx, id, (page-1)*size, size)
}

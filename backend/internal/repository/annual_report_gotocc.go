package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	dbent "github.com/LuckyKuang/sub2api-plus/ent"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
)

type annualReportRepository struct{ client *dbent.Client }

func NewAnnualReportRepository(client *dbent.Client) service.AnnualReportRepository {
	return &annualReportRepository{client: client}
}

func (r *annualReportRepository) InitSettings(ctx context.Context, raw string) error {
	_, err := r.client.ExecContext(ctx, `INSERT INTO settings (key,value) VALUES ($1,$2) ON CONFLICT (key) DO NOTHING`, service.SettingKeyAnnualReport, raw)
	return err
}

func (r *annualReportRepository) LockSettings(ctx context.Context) (string, error) {
	var raw string
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client), `SELECT value FROM settings WHERE key = $1 FOR UPDATE`, []any{service.SettingKeyAnnualReport}, &raw)
	return raw, err
}

func (r *annualReportRepository) Meta(ctx context.Context, id int64, m *service.AnnualReportMeta) error {
	return scanSingleRow(ctx, r.client, `SELECT EXISTS(SELECT 1 FROM annual_report_snapshots WHERE user_id=$1 AND year=$2),
 EXISTS(SELECT 1 FROM annual_report_egg_claims WHERE user_id=$1 AND year=$2)`, []any{id, m.ActiveYear}, &m.HasViewedActive, &m.EggClaimedActive)
}

func (r *annualReportRepository) Stats(ctx context.Context, year int) (service.AnnualReportStats, error) {
	s := service.AnnualReportStats{Year: year}
	err := scanSingleRow(ctx, r.client, `SELECT * FROM
 (SELECT count(*),coalesce(sum(view_count),0) FROM annual_report_snapshots WHERE year=$1) views
 CROSS JOIN (SELECT count(*),count(*) FILTER(WHERE doubled),coalesce(sum(reward_amount),0) FROM annual_report_egg_claims WHERE year=$1) claims`, []any{year}, &s.TotalViewers, &s.TotalViews, &s.EggClaims, &s.EggDoubledClaims, &s.EggTotalReward)
	return s, err
}

func (r *annualReportRepository) Snapshot(ctx context.Context, id int64, year int, since time.Time) (*service.AnnualReportResponse, error) {
	var raw []byte
	err := scanSingleRow(ctx, r.client, `UPDATE annual_report_snapshots SET last_viewed_at=now(),view_count=view_count+1
 WHERE user_id=$1 AND year=$2 AND generated_at>$3 RETURNING payload_json`, []any{id, year, since}, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var report service.AnnualReportResponse
	if err = json.Unmarshal(raw, &report); err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *annualReportRepository) Store(ctx context.Context, id int64, report *service.AnnualReportResponse, through time.Time) error {
	raw, err := json.Marshal(report)
	if err != nil {
		return err
	}
	_, err = r.client.ExecContext(ctx, `INSERT INTO annual_report_snapshots AS current_report(user_id,year,payload_json,data_through,generated_at)
 VALUES ($1,$2,$3::jsonb,$4,$5) ON CONFLICT (user_id,year) DO UPDATE SET
 payload_json=CASE WHEN excluded.generated_at>=current_report.generated_at THEN excluded.payload_json ELSE current_report.payload_json END,
 data_through=greatest(current_report.data_through,excluded.data_through),generated_at=greatest(current_report.generated_at,excluded.generated_at),
 last_viewed_at=now(),view_count=current_report.view_count+1`, id, report.Year, string(raw), through, report.GeneratedAt)
	return err
}

func (r *annualReportRepository) Live(ctx context.Context, id int64, p service.AnnualPeriod, cfg service.AnnualReportSettings) (service.AnnualLive, error) {
	var live service.AnnualLive
	egg := &live.Egg
	egg.Enabled = cfg.EasterEggEnabled
	egg.PuzzleMode = "reverse_4"
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client), `SELECT u.balance,
 coalesce((SELECT c.code FROM reusable_invitation_codes c LEFT JOIN user_affiliates a ON a.user_id=c.owner_user_id
 WHERE c.owner_user_id=u.id AND c.status='active' AND (c.expires_at IS NULL OR c.expires_at>now())
 AND (c.max_uses=0 OR c.used_count<c.max_uses) ORDER BY (c.code=a.aff_code) DESC NULLS LAST,c.id LIMIT 1),''),
 e.id IS NOT NULL,coalesce(e.reward_amount,0),coalesce(e.doubled,false),
 CASE WHEN $5::bigint>0 THEN (SELECT count(*) FROM annual_report_egg_claims WHERE year=$2)>=$5 ELSE false END,
 NOT $6::boolean OR EXISTS(SELECT 1 FROM usage_logs WHERE user_id=$1 AND created_at>=$3 AND created_at<$4)
 FROM users u LEFT JOIN annual_report_egg_claims e ON e.user_id=u.id AND e.year=$2
 WHERE u.id=$1 AND u.deleted_at IS NULL`, []any{id, p.Year, p.Start, p.End, cfg.EasterEggMaxClaims, cfg.EasterEggRequireUsage}, &live.Balance, &live.InviteCode, &egg.Claimed, &egg.ClaimedAmount, &egg.ClaimedDoubled, &egg.SoldOut, &egg.Eligible)
	return live, err
}

func (r *annualReportRepository) InsertClaim(ctx context.Context, id int64, year int, result *service.AnnualClaim) error {
	client := clientFromContext(ctx, r.client)
	_, err := client.ExecContext(ctx, `INSERT INTO annual_report_egg_claims(year,user_id,reward_amount,doubled) VALUES($1,$2,$3,$4)`, year, id, result.RewardAmount, result.Doubled)
	if err != nil || result.RewardAmount == 0 {
		return err
	}
	// A direct promotional credit, independent of recharge, cashback and referral ledgers.
	return scanSingleRow(ctx, client, `UPDATE users SET balance=balance+$1,updated_at=now() WHERE id=$2 AND deleted_at IS NULL RETURNING balance`, []any{result.RewardAmount, id}, &result.Balance)
}

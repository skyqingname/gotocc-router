package repository

import (
	"context"

	dbent "github.com/LuckyKuang/sub2api-plus/ent"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
)

type easterEggRepository struct {
	client *dbent.Client
}

func NewEasterEggRepository(client *dbent.Client) service.EasterEggRepository {
	return &easterEggRepository{client: client}
}

func (r *easterEggRepository) LockRules(ctx context.Context) (string, error) {
	var value string
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client), `SELECT value FROM settings WHERE key = $1 FOR UPDATE`,
		[]any{service.SettingKeyEasterEggRules}, &value)
	return value, err
}

func (r *easterEggRepository) CountDay(ctx context.Context, date string) (int, error) {
	var count int
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client), `SELECT COUNT(*) FROM easter_egg_finds WHERE found_date = $1::date`,
		[]any{date}, &count)
	return count, err
}

func (r *easterEggRepository) HasFound(ctx context.Context, userID int64, date string) (bool, error) {
	var found bool
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client), `
		SELECT EXISTS (SELECT 1 FROM easter_egg_finds WHERE user_id = $1 AND found_date = $2::date)`,
		[]any{userID, date}, &found)
	return found, err
}

func (r *easterEggRepository) Insert(ctx context.Context, userID int64, date string, reward float64) (bool, error) {
	result, err := clientFromContext(ctx, r.client).ExecContext(ctx, `
		INSERT INTO easter_egg_finds (user_id, found_date, reward)
		VALUES ($1, $2::date, $3)
		ON CONFLICT (user_id, found_date) DO NOTHING`,
		userID, date, reward)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected == 1, err
}

func (r *easterEggRepository) Credit(ctx context.Context, userID int64, amount float64) (service.BalanceChange, error) {
	var change service.BalanceChange
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client), `
		UPDATE users SET balance = balance + $1, updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
		RETURNING balance - $1, balance`,
		[]any{amount, userID}, &change.Old, &change.New)
	return change, err
}

func (r *easterEggRepository) Stats(ctx context.Context, date string) (*service.EasterEggStats, error) {
	stats := &service.EasterEggStats{Today: date}
	if err := scanSingleRow(ctx, clientFromContext(ctx, r.client), `
		SELECT COUNT(*) FILTER (WHERE found_date = $1::date), COUNT(*), COALESCE(SUM(reward), 0)::float8
		FROM easter_egg_finds`, []any{date}, &stats.TodayFound, &stats.TotalFound, &stats.TotalReward); err != nil {
		return nil, err
	}
	stats.TotalReward = service.QuantizeUsageBillingAmount(stats.TotalReward)
	return stats, nil
}

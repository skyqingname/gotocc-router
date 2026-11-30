package repository

import (
	"context"

	"github.com/lib/pq"
)

// 团队专属分组倍率（GoToCC）：团队密钥按团队自己的倍率计费，与所有者的个人倍率分开存放。

func (r *userGroupRateRepository) GetByTeamID(ctx context.Context, teamID int64) (map[int64]float64, error) {
	rows, err := r.sql.QueryContext(ctx, `SELECT group_id, rate_multiplier FROM team_group_rate_multipliers WHERE team_id = $1`, teamID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	rates := make(map[int64]float64)
	for rows.Next() {
		var groupID int64
		var rate float64
		if err := rows.Scan(&groupID, &rate); err != nil {
			return nil, err
		}
		rates[groupID] = rate
	}
	return rates, rows.Err()
}

func (r *userGroupRateRepository) GetByTeamAndGroup(ctx context.Context, teamID, groupID int64) (*float64, error) {
	rows, err := r.sql.QueryContext(ctx, `SELECT rate_multiplier FROM team_group_rate_multipliers WHERE team_id = $1 AND group_id = $2`, teamID, groupID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var rate float64
	if err := rows.Scan(&rate); err != nil {
		return nil, err
	}
	return &rate, rows.Err()
}

// SyncTeamGroupRates 按分组写入团队倍率；值为 nil 的分组删除团队倍率，回到分组默认倍率。
func (r *userGroupRateRepository) SyncTeamGroupRates(ctx context.Context, teamID int64, rates map[int64]*float64) error {
	tx, err := r.beginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var clearGroupIDs, upsertGroupIDs []int64
	var upsertRates []float64
	for groupID, rate := range rates {
		if rate == nil {
			clearGroupIDs = append(clearGroupIDs, groupID)
			continue
		}
		upsertGroupIDs = append(upsertGroupIDs, groupID)
		upsertRates = append(upsertRates, *rate)
	}
	if len(clearGroupIDs) > 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM team_group_rate_multipliers WHERE team_id = $1 AND group_id = ANY($2)`, teamID, pq.Array(clearGroupIDs)); err != nil {
			return err
		}
	}
	if len(upsertGroupIDs) > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO team_group_rate_multipliers (team_id, group_id, rate_multiplier, created_at, updated_at)
			SELECT $1, data.group_id, data.rate_multiplier, NOW(), NOW()
			FROM unnest($2::bigint[], $3::double precision[]) AS data(group_id, rate_multiplier)
			ON CONFLICT (team_id, group_id) DO UPDATE SET rate_multiplier = EXCLUDED.rate_multiplier, updated_at = NOW()
		`, teamID, pq.Array(upsertGroupIDs), pq.Array(upsertRates)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

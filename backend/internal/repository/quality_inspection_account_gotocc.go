package repository

import (
	"context"

	"github.com/LuckyKuang/sub2api-plus/internal/service"
)

// The picker needs only display fields, never account credentials or proxy data.
func (r *qualityInspectionRepository) AccountOptions(ctx context.Context) ([]service.QualityAccountOption, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, platform, type,
 status='active' AND schedulable AND (expires_at IS NULL OR expires_at > now())
 AND (rate_limit_reset_at IS NULL OR rate_limit_reset_at <= now())
 AND (overload_until IS NULL OR overload_until <= now())
 AND (temp_unschedulable_until IS NULL OR temp_unschedulable_until <= now())
 FROM accounts WHERE deleted_at IS NULL ORDER BY name,id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]service.QualityAccountOption, 0)
	for rows.Next() {
		var item service.QualityAccountOption
		if err := rows.Scan(&item.ID, &item.Name, &item.Platform, &item.Type, &item.Available); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

// Keep the list lightweight and avoid showing a verdict for a different target
// or an earlier revision of the questions.
func (r *qualityInspectionRepository) fillQualityLatest(ctx context.Context, plans []*service.QualityPlan) error {
	if len(plans) == 0 {
		return nil
	}
	byID := make(map[int64]*service.QualityPlan, len(plans))
	for _, plan := range plans {
		byID[plan.ID] = plan
	}
	rows, err := r.db.QueryContext(ctx, `SELECT DISTINCT ON (r.plan_id) r.plan_id, r.plan_revision,
 COALESCE(r.stats->>'verdict',r.status),COALESCE(r.finished_at,r.started_at)
 FROM quality_inspection_runs r ORDER BY r.plan_id, r.id DESC`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, revision int64
		var latest service.QualityPlan
		if err := rows.Scan(&id, &revision, &latest.LatestStatus, &latest.LatestAt); err != nil {
			return err
		}
		if p := byID[id]; p != nil && p.Revision == revision {
			p.LatestStatus = latest.LatestStatus
			p.LatestAt = latest.LatestAt
		}
	}
	return rows.Err()
}

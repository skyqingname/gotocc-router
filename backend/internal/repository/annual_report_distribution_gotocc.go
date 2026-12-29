package repository

import (
	"context"
	"encoding/json"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/timezone"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
)

// Reduce to user/day/model before computing both views of the same population.
// The main-site filter is applied before aggregation, including the top-three list.
const annualDistributionSQL = `WITH activity AS MATERIALIZED (
 SELECT l.user_id,(l.created_at AT TIME ZONE $3)::date AS day,` + annualModel + ` AS model,
 count(*) AS n,sum(` + annualTokens + `) AS tokens
 FROM usage_logs l JOIN users u ON u.id=l.user_id AND u.deleted_at IS NULL AND u.status='active'
 WHERE l.created_at>=$1 AND l.created_at<$2 AND NOT EXISTS(SELECT 1 FROM reseller_customers rc WHERE rc.user_id=l.user_id)
 GROUP BY 1,2,3
), members AS (
 SELECT user_id,count(DISTINCT day) AS days,sum(n) AS requests,sum(tokens) AS tokens,count(DISTINCT model) AS models
 FROM activity GROUP BY user_id
), models AS (
 SELECT model,sum(n) AS requests FROM activity GROUP BY model
), quantiles AS (
 SELECT ARRAY(SELECT i/100.0::float8 FROM generate_series(0,99) i) AS q
)
SELECT coalesce(sum(tokens),0)::text,coalesce(sum(requests),0)::text,(SELECT count(*) FROM models),
 to_jsonb(ARRAY(SELECT model FROM models ORDER BY requests DESC,model LIMIT 3)),
 jsonb_build_object(
 'days',percentile_cont((SELECT q FROM quantiles)) WITHIN GROUP(ORDER BY days::float8),
 'requests',percentile_cont((SELECT q FROM quantiles)) WITHIN GROUP(ORDER BY requests::float8),
 'tokens',percentile_cont((SELECT q FROM quantiles)) WITHIN GROUP(ORDER BY tokens::float8),
 'models',percentile_cont((SELECT q FROM quantiles)) WITHIN GROUP(ORDER BY models::float8))
 FROM members`

func (r *annualReportRepository) Distribution(ctx context.Context, p service.AnnualPeriod) (*service.AnnualDistribution, error) {
	dist := new(service.AnnualDistribution)
	pulse := &dist.Pulse
	var top, buckets []byte
	err := scanSingleRow(ctx, r.client, annualDistributionSQL, []any{p.Start, p.End, timezone.Name()}, &pulse.TotalTokens, &pulse.TotalRequests, &pulse.ActiveModels, &top, &buckets)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(top, &pulse.TopModelNames); err != nil {
		return nil, err
	}
	if err = json.Unmarshal(buckets, dist); err != nil {
		return nil, err
	}
	return dist, nil
}

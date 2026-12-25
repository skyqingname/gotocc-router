package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/timezone"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/usagestats"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
)

type adminTeamUsageRepository struct{ db *sql.DB }

func NewAdminTeamUsageRepository(db *sql.DB) service.AdminTeamUsageRepository {
	return &adminTeamUsageRepository{db: db}
}

// 解散后所有成员都已有 left_at，仍按最后一任负责人展示历史团队。
const usageTeamOwnerSQL = `
 LEFT JOIN LATERAL (
  SELECT m.user_id,u.email,COALESCE(NULLIF(u.username,''),u.email) AS owner_name
  FROM team_memberships m JOIN users u ON u.id=m.user_id
  WHERE m.team_id=t.id AND m.role='owner'
  ORDER BY m.left_at DESC NULLS FIRST,m.id DESC LIMIT 1
 ) owner ON TRUE`
const usageTeamCountSQL = `(SELECT COUNT(*) FROM team_memberships tm WHERE tm.team_id=t.id AND tm.role='member' AND tm.left_at IS NULL)`
const usageTeamTokensSQL = `input_tokens::bigint+output_tokens+cache_creation_tokens+cache_read_tokens`

func (r *adminTeamUsageRepository) Options(ctx context.Context) ([]service.UsageTeamOption, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT t.id,t.name,t.status,t.deleted_at IS NOT NULL AS dissolved,COALESCE(owner.email,'')
 FROM teams t `+usageTeamOwnerSQL+`
 WHERE t.deleted_at IS NULL OR EXISTS(SELECT 1 FROM usage_logs WHERE team_id=t.id)
 ORDER BY dissolved,t.name,t.id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := []service.UsageTeamOption{}
	for rows.Next() {
		var item service.UsageTeamOption
		if err := rows.Scan(&item.ID, &item.Name, &item.Status, &item.Dissolved, &item.OwnerEmail); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *adminTeamUsageRepository) List(ctx context.Context, start, end time.Time, granularity string, filters UsageLogFilters) ([]service.UsageTeamItem, error) {
	where, args := usageLogRangeWhere(filters, start, end)
	args = append(args, start.Location().String(), safeDateFormat(granularity))
	bucket := fmt.Sprintf("to_char(created_at AT TIME ZONE $%d,$%d)", len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, `
 WITH scoped AS (
  SELECT team_id,user_id,created_at,actual_cost,`+usageTeamTokensSQL+` AS tokens,
         `+bucket+` AS bucket
  FROM usage_logs `+where+` AND team_id IS NOT NULL
 ), totals AS (
  SELECT team_id,COUNT(DISTINCT user_id) AS active_members,COUNT(*) AS requests,SUM(tokens) AS tokens,
         SUM(actual_cost) AS actual_cost,MAX(created_at) AS last_used_at FROM scoped GROUP BY team_id
 ), costs AS (
  SELECT team_id,bucket,SUM(actual_cost) AS actual_cost FROM scoped GROUP BY team_id,bucket
 ), trends AS (
  SELECT team_id,json_agg(json_build_object('bucket',bucket,'actual_cost',actual_cost) ORDER BY bucket) AS trend FROM costs GROUP BY team_id
 )
 SELECT t.id,t.name,t.status,t.deleted_at IS NOT NULL,COALESCE(owner.email,''),`+usageTeamCountSQL+`,t.balance,
        COALESCE(s.active_members,0),COALESCE(s.requests,0),COALESCE(s.tokens,0),COALESCE(s.actual_cost,0),s.last_used_at,COALESCE(tr.trend,'[]')
 FROM teams t `+usageTeamOwnerSQL+`
 LEFT JOIN totals s ON s.team_id=t.id LEFT JOIN trends tr ON tr.team_id=t.id
 WHERE t.deleted_at IS NULL OR s.team_id IS NOT NULL
 ORDER BY s.actual_cost DESC NULLS LAST,t.name,t.id`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := []service.UsageTeamItem{}
	for rows.Next() {
		var item service.UsageTeamItem
		if err := rows.Scan(&item.TeamID, &item.Name, &item.Status, &item.Dissolved, &item.OwnerEmail, &item.MemberCount, &item.Balance, &item.ActiveMembers, &item.RequestCount, &item.TotalTokens, &item.ActualCost, &item.LastUsedAt, &item.Trend); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *adminTeamUsageRepository) Dashboard(ctx context.Context, previous, start, end time.Time, granularity string, f UsageLogFilters) (*service.UsageTeamReport, error) {
	var result service.UsageTeamReport
	now := time.Now().In(start.Location())
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	err := r.db.QueryRowContext(ctx, `
 SELECT row_to_json(info),(SELECT COALESCE(SUM(actual_cost),0)/7 FROM usage_logs WHERE team_id=$1 AND created_at >= $2 AND created_at < $3)
 FROM (SELECT t.id,t.name,t.status,t.deleted_at IS NOT NULL AS dissolved,owner.user_id AS owner_user_id,
              owner.email AS owner_email,owner.owner_name,`+usageTeamCountSQL+` AS member_count,
              t.member_limit,t.balance,t.frozen_balance,t.concurrency,t.rpm_limit,t.created_at
       FROM teams t `+usageTeamOwnerSQL+` WHERE t.id=$1) info`, f.TeamID, today.AddDate(0, 0, -7), today).Scan(&result.Team, &result.RecentDailyCost)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrTeamNotFound
	}
	if err != nil {
		return nil, err
	}

	// 一次按 team_id 和时间范围取本期与上期，描述性字段在聚合后才关联。
	where, args := usageLogRangeWhere(f, previous, end)
	param := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	boundary := param(start)
	zone := param(start.Location().String())
	format := param(safeDateFormat(granularity))
	team := param(f.TeamID)
	month := param(timezone.StartOfMonth(timezone.Now()))
	const summary = `COALESCE(SUM(actual_cost),0) AS actual_cost,COUNT(*) AS request_count,COALESCE(SUM(tokens),0) AS total_tokens,
        COALESCE(SUM(input_tokens),0) AS input_tokens,COALESCE(SUM(output_tokens),0) AS output_tokens,
        COALESCE(SUM(cache_read_tokens),0) AS cache_read_tokens,COALESCE(SUM(cache_creation_tokens),0) AS cache_creation_tokens,
        COUNT(DISTINCT user_id) AS active_members,COUNT(DISTINCT api_key_id) AS active_keys,COALESCE(AVG(duration_ms),0) AS average_duration_ms`
	const metrics = `SUM(actual_cost) AS actual_cost,COUNT(*) AS request_count,SUM(tokens) AS total_tokens`
	query := `WITH scoped AS (
 SELECT created_at >= ` + boundary + ` AS current_period,created_at,created_at AT TIME ZONE ` + zone + ` AS local_time,
        to_char(created_at AT TIME ZONE ` + zone + `,` + format + `) AS bucket,user_id,api_key_id,group_id,
        ` + resolveModelDimensionExpression(usagestats.ModelSourceRequested) + ` AS model,actual_cost,duration_ms,
        input_tokens,output_tokens,cache_read_tokens,cache_creation_tokens,` + usageTeamTokensSQL + ` AS tokens
 FROM usage_logs ` + where + `
 ), selected AS (SELECT * FROM scoped WHERE current_period),
 current_totals AS (SELECT ` + summary + ` FROM selected),
 previous_totals AS (SELECT ` + summary + ` FROM scoped WHERE NOT current_period),
 periods AS (
  SELECT current_period,bucket,` + metrics + `,COUNT(DISTINCT user_id) AS active_members FROM scoped GROUP BY current_period,bucket
 ), rhythm AS (
  SELECT EXTRACT(isodow FROM local_time)::int AS weekday,EXTRACT(hour FROM local_time)::int AS hour,` + metrics + `
  FROM selected GROUP BY 1,2
 ), member_totals AS (
  SELECT user_id,` + metrics + `,MAX(created_at) AS last_used_at FROM selected GROUP BY user_id
 ), member_buckets AS (
  SELECT user_id,bucket,` + metrics + ` FROM selected GROUP BY user_id,bucket
 ), member_trends AS (
  SELECT user_id,jsonb_agg(to_jsonb(b)-'user_id' ORDER BY bucket) AS trend FROM member_buckets b GROUP BY user_id
 ), top_models AS (
  SELECT DISTINCT ON (user_id) user_id,model FROM selected GROUP BY user_id,model ORDER BY user_id,SUM(actual_cost) DESC,COUNT(*) DESC,model
 ), memberships AS (
  SELECT DISTINCT ON (user_id) user_id,role,left_at,monthly_limit_usd,monthly_usage_usd,monthly_window_start
  FROM team_memberships WHERE team_id=` + team + ` ORDER BY user_id,left_at DESC NULLS FIRST,id DESC
 ), actors AS (
  SELECT user_id FROM memberships WHERE left_at IS NULL UNION SELECT user_id FROM member_totals
 ), members AS (
  SELECT a.user_id,COALESCE(NULLIF(u.username,''),u.email) AS display_name,u.email,COALESCE(m.role,'member') AS role,
         m.user_id IS NOT NULL AND m.left_at IS NULL AS in_team,COALESCE(t.actual_cost,0) AS actual_cost,
         COALESCE(t.request_count,0) AS request_count,COALESCE(t.total_tokens,0) AS total_tokens,t.last_used_at,
         COALESCE(top.model,'') AS top_model,COALESCE(m.monthly_limit_usd,0) AS monthly_limit_usd,
         CASE WHEN m.monthly_window_start>=` + month + ` THEN m.monthly_usage_usd ELSE 0 END AS monthly_usage_usd,
         COALESCE(tr.trend,'[]') AS trend
  FROM actors a JOIN users u ON u.id=a.user_id LEFT JOIN memberships m USING(user_id) LEFT JOIN member_totals t USING(user_id)
  LEFT JOIN member_trends tr USING(user_id) LEFT JOIN top_models top USING(user_id)
 ), key_totals AS (
  SELECT api_key_id,user_id,` + metrics + `,MAX(created_at) AS last_used_at FROM selected GROUP BY api_key_id,user_id
 ), key_items AS (
  SELECT k.api_key_id,COALESCE(ak.name,'') AS name,k.user_id,COALESCE(NULLIF(u.username,''),u.email) AS user_name,
         ak.id IS NULL OR ak.deleted_at IS NOT NULL AS deleted,k.actual_cost,k.request_count,k.total_tokens,k.last_used_at
  FROM key_totals k LEFT JOIN api_keys ak ON ak.id=k.api_key_id JOIN users u ON u.id=k.user_id
 ), models AS (SELECT model,` + metrics + ` FROM selected GROUP BY model),
 group_totals AS (SELECT group_id,` + metrics + ` FROM selected GROUP BY group_id),
 group_items AS (SELECT t.group_id,COALESCE(g.name,'') AS group_name,t.actual_cost,t.request_count,t.total_tokens FROM group_totals t LEFT JOIN groups g ON g.id=t.group_id)
 SELECT (SELECT row_to_json(t) FROM current_totals t),(SELECT row_to_json(t) FROM previous_totals t),
   (SELECT COALESCE(jsonb_agg(to_jsonb(t)-'current_period' ORDER BY bucket),'[]') FROM periods t WHERE current_period),
   (SELECT COALESCE(jsonb_agg(to_jsonb(t)-'current_period' ORDER BY bucket),'[]') FROM periods t WHERE NOT current_period),
   (SELECT COALESCE(json_agg(t ORDER BY weekday,hour),'[]') FROM rhythm t),
   (SELECT COALESCE(json_agg(t ORDER BY actual_cost DESC,user_id),'[]') FROM members t),
   (SELECT COALESCE(json_agg(t ORDER BY actual_cost DESC,api_key_id),'[]') FROM key_items t),
   (SELECT COALESCE(json_agg(t ORDER BY actual_cost DESC,model),'[]') FROM models t),
   (SELECT COALESCE(json_agg(t ORDER BY actual_cost DESC,group_id),'[]') FROM group_items t)`
	err = r.db.QueryRowContext(ctx, query, args...).Scan(&result.Summary, &result.Previous, &result.Trend, &result.PreviousTrend, &result.Rhythm, &result.Members, &result.Keys, &result.Models, &result.Groups)
	return &result, err
}

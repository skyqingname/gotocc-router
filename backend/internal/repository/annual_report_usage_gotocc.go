package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/timezone"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
)

// Both the distribution and personal report count the requesting user, not the
// billing user. Group by requested model so mapped upstream identities stay private.
const annualModel = `COALESCE(NULLIF(l.requested_model,''),l.model)`
const annualTokens = `l.input_tokens::bigint+l.output_tokens+l.cache_creation_tokens+l.cache_read_tokens`

// Materialize one user's range once. Only bounded aggregates leave PostgreSQL,
// never the raw user agent, request identifier, API secret or task content.
const annualUsageSQL = `WITH events AS MATERIALIZED (
 SELECT l.id,l.created_at,l.created_at AT TIME ZONE $4 AS local_time,` + annualModel + ` AS model,
  ` + annualTokens + ` AS tokens,l.input_tokens,l.output_tokens,l.cache_creation_tokens,l.cache_read_tokens,
  l.input_cost,l.cache_read_cost,l.actual_cost,l.api_key_id,l.duration_ms,l.first_token_ms,
  l.reasoning_effort,l.openai_ws_mode,l.request_type,l.image_count,l.video_count,l.video_duration_seconds,
  CASE
   WHEN l.user_agent ~* 'claude[-_ /]?(code|cli)' THEN 'Claude Code'
   WHEN l.user_agent ILIKE '%codex%' THEN 'Codex'
   WHEN l.user_agent ILIKE '%cursor%' THEN 'Cursor'
   WHEN l.user_agent ~* 'open[-_ ]?code' THEN 'OpenCode'
   WHEN l.user_agent ~* 'cherry[-_ ]?studio' THEN 'Cherry Studio'
   WHEN l.user_agent ~* 'cline|roo[-_ ]?code' THEN 'Cline/Roo'
   WHEN l.user_agent ILIKE '%chatbox%' THEN 'ChatBox'
   WHEN l.user_agent ~* 'python|node|openai/js|anthropic/js|openai-js|anthropic-js' THEN 'Python/Node SDK'
   ELSE 'Custom Client' END AS client
 FROM usage_logs l WHERE l.user_id=$1 AND l.created_at>=$2 AND l.created_at<$3
), by_day_model AS MATERIALIZED (
 SELECT local_time::date AS day,model,count(*) AS n,sum(tokens) AS tokens FROM events GROUP BY 1,2
), days AS (
 SELECT day AS date,sum(n)::text AS requests,sum(tokens)::text AS tokens,
  (array_agg(model ORDER BY n DESC,model))[1] AS top_model FROM by_day_model GROUP BY day
), by_month AS (
 SELECT extract(month FROM day)::int AS month,model,sum(n) AS n,sum(tokens) AS tokens FROM by_day_model GROUP BY 1,2
), months AS (
 SELECT month,sum(n)::text AS requests,sum(tokens)::text AS tokens,(array_agg(model ORDER BY n DESC,model))[1] AS top_model
 FROM by_month GROUP BY month
), by_quarter AS (
 SELECT (month-1)/3+1 AS quarter,model,sum(n) AS n FROM by_month GROUP BY 1,2
), quarters AS (
 SELECT quarter,(array_agg(model ORDER BY n DESC,model))[1] AS top_model,sum(n)::text AS requests,count(*) AS model_count
 FROM by_quarter GROUP BY quarter
), day_hours AS (
 SELECT local_time::date AS day,extract(hour FROM local_time)::int AS hour,count(*) AS n,sum(tokens) AS tokens FROM events GROUP BY 1,2
), hours AS (
 SELECT hour,sum(n) AS requests,sum(tokens)::text AS tokens FROM day_hours GROUP BY hour
), peak AS (
 SELECT d.*,(SELECT hour FROM day_hours WHERE day=d.date ORDER BY n DESC,hour LIMIT 1) AS peak_hour
 FROM days d ORDER BY d.requests::bigint DESC,d.date LIMIT 1
), models AS (
 SELECT model AS name,count(*)::text AS requests,sum(tokens)::text AS tokens,min(local_time)::date AS first_used,
  coalesce(round(avg(first_token_ms) FILTER (WHERE first_token_ms>0)),0) AS avg_ttft_ms,
  coalesce(100.0*sum(cache_read_tokens)/nullif(sum(tokens-output_tokens),0),0) AS cache_hit_rate
 FROM events GROUP BY model ORDER BY count(*) DESC,model LIMIT 5
), clients AS (
 SELECT client AS name,count(*) AS requests,100.0*count(*)/sum(count(*)) OVER () AS share
 FROM events GROUP BY client ORDER BY count(*) DESC,client LIMIT 5
), busiest AS (
 SELECT k.name,counts.n::text AS requests,k.routing_mode='auto' AS is_smart_routing FROM
 (SELECT api_key_id,count(*) AS n FROM events GROUP BY api_key_id ORDER BY n DESC,api_key_id LIMIT 1) counts
 JOIN api_keys k ON k.id=counts.api_key_id AND k.user_id=$1
), night AS (
 SELECT local_time::date AS date,to_char(local_time,'HH24:MI') AS time,model,tokens::text AS tokens
 FROM events WHERE local_time::time<=time '05:30' ORDER BY local_time::time DESC,created_at DESC,id DESC LIMIT 1
), first_use AS (
 SELECT local_time::date AS first_request_date,model AS first_request_model FROM events ORDER BY created_at,id LIMIT 1
), totals AS (
 SELECT count(*)::text AS requests,sum(tokens)::text AS tokens,sum(input_tokens)::text AS input_tokens,
  sum(output_tokens)::text AS output_tokens,sum(cache_creation_tokens)::text AS cache_creation_tokens,
  sum(cache_read_tokens)::text AS cache_read_tokens,
  coalesce(100.0*sum(cache_read_tokens)/nullif(sum(tokens-output_tokens),0),0) AS cache_hit_rate,
  coalesce(sum(greatest(input_cost*cache_read_tokens/nullif(input_tokens,0)-cache_read_cost,0)),0) AS cache_saved_usd,
  sum(actual_cost) AS total_cost_usd,coalesce(sum(duration_ms),0)/1000 AS total_duration_seconds,
  coalesce(round(avg(first_token_ms) FILTER(WHERE first_token_ms>0)),0) AS avg_ttft_ms,
  coalesce(min(first_token_ms) FILTER(WHERE first_token_ms>0),0) AS fastest_ttft_ms,
  count(*) FILTER(WHERE reasoning_effort IN ('high','xhigh','max')) AS deep_thinking_requests,
  count(*) FILTER(WHERE tokens-output_tokens>=$5) AS long_context_requests,
  count(*) FILTER(WHERE openai_ws_mode OR request_type=3) AS ws_requests,
  coalesce(sum(image_count) FILTER(WHERE video_count=0),0) AS image_count,
  sum(video_count) AS video_count,coalesce(sum(video_duration_seconds) FILTER(WHERE video_count>0),0) AS video_seconds
 FROM events
)
SELECT jsonb_build_object(
 'totals',to_jsonb(t)||to_jsonb(f),'daily',(SELECT jsonb_agg(d ORDER BY date) FROM days d),
 'monthly',(SELECT jsonb_agg(m ORDER BY month) FROM months m),'hourly',(SELECT jsonb_agg(h ORDER BY hour) FROM hours h),
 'peak_day',(SELECT to_jsonb(p) FROM peak p),'latest_night',(SELECT to_jsonb(n) FROM night n),
 'model_count',(SELECT count(DISTINCT model) FROM by_day_model),
 'top_models',(SELECT jsonb_agg(m ORDER BY m.requests::bigint DESC,name) FROM models m),
 'model_quarters',(SELECT jsonb_agg(q ORDER BY quarter) FROM quarters q),
 'clients',(SELECT jsonb_agg(c ORDER BY c.requests DESC,name) FROM clients c),'busiest_key',(SELECT to_jsonb(k) FROM busiest k),
 'multimodal',jsonb_build_object('image_count',t.image_count,'video_count',t.video_count,'video_seconds',t.video_seconds))
 FROM totals t CROSS JOIN first_use f`

const annualBondSQL = `WITH checks AS (
 SELECT checkin_date-row_number() OVER(ORDER BY checkin_date)::int AS run,
 daily_reward+milestone_reward AS reward,milestone_days FROM daily_checkins
 WHERE user_id=$1 AND checkin_date>=($2::timestamptz AT TIME ZONE $4)::date AND checkin_date<($3::timestamptz AT TIME ZONE $4)
), images AS (
 SELECT id,status,created_at FROM async_image_tasks WHERE user_id=$1 AND created_at>=$2 AND created_at<$3
)
SELECT checkins.*,eggs.*,welfare.*,
 (SELECT count(*) FROM user_affiliates WHERE inviter_id=$1 AND created_at>=$2 AND created_at<$3),
 (SELECT count(*) FROM canvas_card_orders WHERE user_id=$1 AND created_at>=$2 AND created_at<$3),
 (SELECT count(*) FROM images),
 (SELECT count(*) FROM openai_video_tasks WHERE actor_user_id=$1 AND created_at>=$2 AND created_at<$3),
 to_jsonb(ARRAY(SELECT id FROM images WHERE status='completed' ORDER BY created_at DESC,id DESC LIMIT 4))
 FROM (SELECT count(*),coalesce((SELECT max(n) FROM (SELECT count(*) AS n FROM checks GROUP BY run) streaks),0),
 count(*) FILTER(WHERE milestone_days>0),coalesce(sum(reward),0) FROM checks) checkins
 CROSS JOIN (SELECT count(*) AS finds,coalesce(sum(reward),0) AS credits FROM easter_egg_finds
 WHERE user_id=$1 AND found_date>=($2::timestamptz AT TIME ZONE $4)::date AND found_date<($3::timestamptz AT TIME ZONE $4)) eggs
 CROSS JOIN (SELECT count(*) AS claims,count(*) FILTER(WHERE doubled) AS doubles FROM welfare_claims
 WHERE user_id=$1 AND claimed_at>=$2 AND claimed_at<$3) welfare`

const annualTeamSQL = `WITH shared AS (
 SELECT t.name,t.id,(l.created_at AT TIME ZONE $4)::date AS day,count(*) AS n,count(*) FILTER(WHERE l.user_id=$1) AS mine
 FROM team_memberships m JOIN teams t ON t.id=m.team_id JOIN usage_logs l ON l.team_id=t.id
 WHERE m.user_id=$1 AND m.left_at IS NULL AND t.deleted_at IS NULL AND l.created_at>=m.joined_at
 AND l.created_at>=$2 AND l.created_at<$3 GROUP BY t.id,t.name,day
)
 SELECT name,sum(mine),sum(n),100.0*sum(mine)/sum(n),count(*) FILTER(WHERE mine>0 AND n>mine)
 FROM shared GROUP BY id,name HAVING sum(mine)>0 ORDER BY sum(mine) DESC,id LIMIT 1`

func (r *annualReportRepository) Aggregate(ctx context.Context, id int64, p service.AnnualPeriod, out *service.AnnualReportResponse) error {
	u := &out.User
	err := scanSingleRow(ctx, r.client, `SELECT coalesce(nullif(trim(u.username),''),'GoToCC'),
 to_char(u.created_at AT TIME ZONE $2,'YYYY-MM-DD'),greatest(0, $3::date-(u.created_at AT TIME ZONE $2)::date),
 (SELECT count(*) FROM users registered WHERE registered.id<=u.id AND NOT EXISTS(SELECT 1 FROM reseller_customers rc WHERE rc.user_id=registered.id))
 FROM users u WHERE u.id=$1 AND u.deleted_at IS NULL`, []any{id, timezone.Name(), out.PeriodEnd}, &u.DisplayName, &u.JoinedAt, &u.DaysSinceJoin, &u.MemberRank)
	if err != nil {
		return err
	}
	args := []any{id, p.Start, p.End, timezone.Name()}
	var raw []byte
	err = scanSingleRow(ctx, r.client, annualUsageSQL, append(args, service.AnnualLongContextTokens), &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	d := new(service.AnnualReportData)
	if err = json.Unmarshal(raw, d); err != nil {
		return err
	}
	b, m := &d.GotoccBond, &d.Multimodal
	var samples []byte
	err = scanSingleRow(ctx, r.client, annualBondSQL, args, &b.CheckinDays, &b.CheckinLongestStreak, &b.CheckinMilestones, &b.CheckinRewardUSD, &b.EasterEggFinds, &b.EasterEggRewardUSD, &b.WelfareClaims, &b.WelfareDoubledCount, &b.InvitedFriends, &b.CanvasExchanges, &m.ImageTaskCount, &m.VideoTaskCount, &samples)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(samples, &m.SampleImageTaskIDs); err != nil {
		return err
	}
	team := new(service.AnnualTeam)
	err = scanSingleRow(ctx, r.client, annualTeamSQL, args, &team.TeamName, &team.MyTeamRequests, &team.TeamTotalRequests, &team.MySharePercent, &team.ActiveDaysTogether)
	if err == nil {
		d.Team = team
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	out.Data = d
	return nil
}

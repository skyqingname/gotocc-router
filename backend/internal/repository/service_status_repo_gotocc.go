package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/service"
)

type serviceStatusRepository struct {
	db *sql.DB
}

func NewServiceStatusRepository(db *sql.DB) service.ServiceStatusRepository {
	return &serviceStatusRepository{db: db}
}

// serviceStatusSQL 把窗口内每个请求的最终结果排成一列，只扫一遍用量表：
//   - 用量记录是请求的最终结果：正常完成算成功，中途断流（incomplete）算失败，
//     客户端主动断开和被上游内容策略拦下的不计入；
//   - 错误记录只取平台或上游原因（error_owner 为 provider/platform）且客户端收到错误的：
//     业务限制（余额、并发、参数、鉴权等）不算，唯独「没有可用账号」（is_routing_capacity_limited）
//     虽被运维标成业务限制仍是平台原因，算失败；
//   - 同一请求的键：用量表存 "client:" + 客户端请求号或 "local:" + 网关请求号，错误表存原始的两个号。
//     同一请求已有用量记录的错误（换号前的中间失败、断流时补写的错误）以用量为准；同一请求的多条错误只算一次。
//
// 一行一个（分组, 时间格），另有一行（分组）汇总：首字中位数只看成功请求，缓存命中率 = 缓存读 ÷（新输入 + 缓存读 + 缓存写）。
// 「最近」是 $6 之后最新的 $5 次请求。末列是有用量记录的用户数，只用来排出分组的热门名次。
const serviceStatusSQL = `
WITH usage_events AS (
  SELECT ul.group_id, ul.user_id, ul.created_at,
         NOT (ul.completion_status = 'incomplete' OR (ul.completion_status = 'unknown' AND ul.is_complete IS FALSE)) AS ok,
         CASE WHEN ul.timing_version = 1 AND ul.first_output_kind IS NOT NULL THEN ul.first_token_ms END AS ttft,
         ul.input_tokens, ul.cache_read_tokens, ul.cache_creation_tokens
  FROM usage_logs ul
  WHERE ul.created_at >= $1 AND ul.created_at < $2 AND ul.group_id IS NOT NULL
    AND ul.completion_status <> 'client_disconnected' AND COALESCE(ul.request_type, 0) <> 4
), error_events AS (
  SELECT DISTINCT ON (k.request_key) e.group_id, e.created_at
  FROM ops_error_logs e
  CROSS JOIN LATERAL (
    SELECT COALESCE('client:' || NULLIF(e.client_request_id, ''), 'local:' || NULLIF(e.request_id, ''), 'error:' || e.id::text) AS request_key
  ) k
  WHERE e.created_at >= $1 AND e.created_at < $2 AND e.group_id IS NOT NULL
    AND e.status_code >= 400 AND NOT e.is_count_tokens AND COALESCE(e.request_type, 0) <> 4
    AND e.error_owner IN ('provider', 'platform')
    AND (NOT e.is_business_limited OR e.is_routing_capacity_limited)
    AND NOT EXISTS (
      SELECT 1 FROM usage_logs u
      WHERE u.request_id IN ('client:' || NULLIF(e.client_request_id, ''), 'local:' || NULLIF(e.request_id, ''))
    )
  ORDER BY k.request_key, e.created_at DESC
), events AS (
  SELECT group_id, user_id, created_at, ok, ttft, input_tokens, cache_read_tokens, cache_creation_tokens FROM usage_events
  UNION ALL
  SELECT group_id, NULL, created_at, FALSE, NULL, 0, 0, 0 FROM error_events
), ranked AS (
  SELECT events.*,
         LEAST(FLOOR(EXTRACT(EPOCH FROM created_at - $1) / $3)::int, $4 - 1) AS bucket,
         created_at >= $6 AND ROW_NUMBER() OVER (PARTITION BY group_id ORDER BY created_at DESC) <= $5 AS recent
  FROM events
)
SELECT group_id, bucket,
       COUNT(*), COUNT(*) FILTER (WHERE ok),
       COUNT(*) FILTER (WHERE recent), COUNT(*) FILTER (WHERE recent AND ok),
       percentile_cont(0.5) WITHIN GROUP (ORDER BY ttft) FILTER (WHERE ok AND ttft IS NOT NULL),
       COALESCE(SUM(input_tokens) FILTER (WHERE ok), 0), COALESCE(SUM(cache_read_tokens) FILTER (WHERE ok), 0),
       COALESCE(SUM(cache_creation_tokens) FILTER (WHERE ok), 0), COUNT(DISTINCT user_id)
FROM ranked
GROUP BY GROUPING SETS ((group_id, bucket), (group_id))`

func (r *serviceStatusRepository) Read(ctx context.Context, start, end time.Time, bucket time.Duration, buckets, recent int, recentSince time.Time) (map[int64]*service.ServiceStatusGroupStats, error) {
	rows, err := r.db.QueryContext(ctx, serviceStatusSQL, start, end, bucket.Seconds(), buckets, recent, recentSince)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	stats := map[int64]*service.ServiceStatusGroupStats{}
	for rows.Next() {
		var id int64
		var index sql.NullInt64
		var total, success, recentTotal, recentSuccess, users int
		var ttft sql.NullFloat64
		var input, cacheRead, cacheWrite int64
		if err := rows.Scan(&id, &index, &total, &success, &recentTotal, &recentSuccess, &ttft, &input, &cacheRead, &cacheWrite, &users); err != nil {
			return nil, err
		}
		item := stats[id]
		if item == nil {
			item = &service.ServiceStatusGroupStats{Buckets: make([]service.ServiceStatusCounts, buckets)}
			stats[id] = item
		}
		if index.Valid {
			item.Buckets[index.Int64] = service.ServiceStatusCounts{Total: total, Success: success}
			continue
		}
		item.Recent = service.ServiceStatusCounts{Total: recentTotal, Success: recentSuccess}
		if ttft.Valid {
			value := ttft.Float64
			item.TTFTP50Ms = &value
		}
		item.InputTokens, item.CacheReadTokens, item.CacheWriteTokens = input, cacheRead, cacheWrite
		item.Users = users
	}
	return stats, rows.Err()
}

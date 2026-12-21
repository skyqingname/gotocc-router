package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/service"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type apiKeyWindowStore struct {
	db    *sql.DB
	redis *redis.Client
}

func NewAPIKeyWindowStore(db *sql.DB, rdb *redis.Client) service.APIKeyWindowStore {
	return &apiKeyWindowStore{db: db, redis: rdb}
}

// The auth snapshot has no current spend. Read the committed windows, including
// any manual reset, revocation or change of policy while the head was asleep.
func (s *apiKeyWindowStore) Current(ctx context.Context, id int64) (*service.APIKey, error) {
	k := &service.APIKey{ID: id}
	err := s.db.QueryRowContext(ctx, `SELECT status, team_owner_disabled, expires_at, quota, quota_used,
        quota_rpm_enabled, quota_rpm_limit, rate_limit_5h, rate_limit_1d, rate_limit_7d,
        usage_5h, usage_1d, usage_7d, window_5h_start, window_1d_start, window_7d_start
        FROM api_keys WHERE id=$1 AND deleted_at IS NULL`, id).Scan(
		&k.Status, &k.TeamOwnerDisabled, &k.ExpiresAt, &k.Quota, &k.QuotaUsed,
		&k.QuotaRPMEnabled, &k.QuotaRPMLimit, &k.RateLimit5h, &k.RateLimit1d, &k.RateLimit7d,
		&k.Usage5h, &k.Usage1d, &k.Usage7d, &k.Window5hStart, &k.Window1dStart, &k.Window7dStart)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrAPIKeyNotFound
	}
	return k, err
}

// Store starts, never completions. A full rolling window returns the time to
// its next opening without reserving capacity for a client that may leave.
var tryWindowRPM = redis.NewScript(`
local t = redis.call('TIME')
local now = t[1] * 1000000 + t[2]
local limit = tonumber(ARGV[1])
redis.call('ZREMRANGEBYSCORE', KEYS[1], '-inf', now - 60000000)
if redis.call('ZSCORE', KEYS[1], ARGV[2]) then return 0 end
local n = redis.call('ZCARD', KEYS[1])
if n >= limit then
    local item = redis.call('ZRANGE', KEYS[1], n-limit, n-limit, 'WITHSCORES')
    return tonumber(item[2]) + 60000000 - now
end
redis.call('ZADD', KEYS[1], now, ARGV[2])
redis.call('EXPIRE', KEYS[1], 60)
return 0`)

func (s *apiKeyWindowStore) TryStart(ctx context.Context, id int64, rpm int) (time.Duration, error) {
	key := "rpm:key-window:" + strconv.FormatInt(id, 10)
	us, err := tryWindowRPM.Run(ctx, s.redis, []string{key}, rpm, uuid.NewString()).Int64()
	return time.Duration(us) * time.Microsecond, err
}

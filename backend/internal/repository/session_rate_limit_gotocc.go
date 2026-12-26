package repository

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Keep all rejected accounts for as long as this session stays active. Reading
// a new session does not create a key. A late success cannot remove a failure.
var sessionRateLimits = redis.NewScript(`
if ARGV[2] then
  redis.call('SADD', KEYS[1], ARGV[2])
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
  return {}
end
local ids = redis.call('SMEMBERS', KEYS[1])
if #ids > 0 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return ids
`)

func (c *gatewayCache) SessionRateLimitedAccounts(ctx context.Context, domain, digest string, add int64, ttl time.Duration) ([]int64, error) {
	args := []any{ttl.Milliseconds()}
	if add > 0 {
		args = append(args, add)
	}
	values, err := sessionRateLimits.Run(ctx, c.rdb, []string{"session_429:" + domain + ":" + digest}, args...).StringSlice()
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(values))
	for _, v := range values {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// Append atomically even when another request has moved the owner. A limit is
// scoped to this conversation, independent of the current owner generation.
func (r *OpenAISessionRouteRepository) RememberRateLimitedAccount(ctx context.Context, domain, digest string, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE openai_session_routes
		SET rate_limited_account_ids = array_append(rate_limited_account_ids, $3::bigint)
		WHERE authz_domain = $1 AND session_digest = $2 AND NOT ($3::bigint = ANY(rate_limited_account_ids))`, domain, digest, id)
	return err
}

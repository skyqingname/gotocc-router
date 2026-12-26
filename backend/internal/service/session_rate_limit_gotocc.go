package service

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Same-account 429 retries require a positive budget and an explicit status
// list. Configuring only the pool size or retry count never opts an account in.
func (a *Account) Retry429Enabled() bool {
	return a != nil && a.IsPoolMode() && a.GetPoolModeRetryCount() > 0 && a.IsPoolModeRetryableStatus(http.StatusTooManyRequests)
}

type sessionRateLimitCache interface {
	SessionRateLimitedAccounts(context.Context, string, string, int64, time.Duration) ([]int64, error)
}

func session429(ctx context.Context, cache GatewayCache, key openAISessionKey, add int64, ttl time.Duration) []int64 {
	if key.digest == "" {
		return nil
	}
	store, ok := cache.(sessionRateLimitCache)
	if !ok {
		return nil
	}
	ids, err := store.SessionRateLimitedAccounts(ctx, key.domain, key.digest, add, ttl)
	if err != nil {
		slog.WarnContext(ctx, "gateway.session_429_cache_failed", "account_id", add, "error", err)
	}
	return ids
}

func rateLimitSessionKey(groupID *int64, hash string) openAISessionKey {
	return openAISessionKey{domain: openAISessionRouteDomain(derefGroupID(groupID)), digest: OpenAISessionRouteDigest(hash)}
}

func excludeSession429(excluded map[int64]struct{}, ids []int64) map[int64]struct{} {
	if len(ids) == 0 {
		return excluded
	}
	out := make(map[int64]struct{}, len(ids)+len(excluded))
	for id := range excluded {
		out[id] = struct{}{}
	}
	for _, id := range ids {
		out[id] = struct{}{}
	}
	return out
}

func (s *GatewayService) RememberSession429(ctx context.Context, groupID *int64, hash string, accountID int64) {
	session429(ctx, s.cache, rateLimitSessionKey(groupID, hash), accountID, stickySessionTTL)
}

func (s *OpenAIGatewayService) RememberSession429(ctx context.Context, groupID *int64, hash string, accountID int64) {
	s.rememberOpenAISession429(ctx, rateLimitSessionKey(groupID, hash), accountID)
}

type sessionRateLimitRecorder interface {
	RememberRateLimitedAccount(context.Context, string, string, int64) error
}

func (s *OpenAIGatewayService) rememberOpenAISession429(ctx context.Context, session openAISessionKey, accountID int64) {
	session429(ctx, s.cache, session, accountID, s.openAIWSSessionStickyTTL())
	if session.digest == "" || openAIRouteAttempt(ctx) == nil {
		return
	}
	if store, ok := s.openAISessionRouteStoreForRequest(ctx).(sessionRateLimitRecorder); ok {
		if err := store.RememberRateLimitedAccount(ctx, session.domain, session.digest, accountID); err != nil {
			slog.WarnContext(ctx, "gateway.session_429_record_failed", "account_id", accountID, "error", err)
		}
	}
}

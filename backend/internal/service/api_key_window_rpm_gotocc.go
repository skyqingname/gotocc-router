package service

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/config"
	"golang.org/x/sync/semaphore"
)

type APIKeyWindowStore interface {
	Current(context.Context, int64) (*APIKey, error)
	TryStart(context.Context, int64, int) (time.Duration, error)
}

func (k *APIKey) WindowRPMEnabled() bool {
	return k != nil && k.QuotaRPMEnabled && k.QuotaRPMLimit > 0 && k.HasRateLimits()
}

// Among exhausted windows, throttling ends when the last one recovers.
func (k *APIKey) windowThrottleUntil() (time.Time, error) {
	var exceeded error
	var until time.Time
	include := func(start *time.Time, span time.Duration, usage, limit float64, err error) {
		if start != nil && limit > 0 && usage >= limit && start.Add(span).After(until) {
			until = start.Add(span)
			exceeded = err
		}
	}
	include(k.Window5hStart, RateLimitWindow5h, k.Usage5h, k.RateLimit5h, ErrAPIKeyRateLimit5hExceeded)
	include(k.Window1dStart, RateLimitWindow1d, k.Usage1d, k.RateLimit1d, ErrAPIKeyRateLimit1dExceeded)
	include(k.Window7dStart, RateLimitWindow7d, k.Usage7d, k.RateLimit7d, ErrAPIKeyRateLimit7dExceeded)
	return until, exceeded
}

type windowRPMQueue struct {
	store APIKeyWindowStore
	mu    sync.Mutex
	lanes map[int64]*windowRPMLane
}

type windowRPMLane struct {
	gate *semaphore.Weighted
	refs int
}

// Only the head waits for Redis capacity. Release the FIFO gate on admission,
// before acquiring a user/account slot or forwarding any part of the request.
func (q *windowRPMQueue) wait(ctx context.Context, id int64) error {
	q.mu.Lock()
	lane := q.lanes[id]
	if lane == nil {
		lane = &windowRPMLane{gate: semaphore.NewWeighted(1)}
		q.lanes[id] = lane
	}
	lane.refs++
	q.mu.Unlock()
	defer func() {
		q.mu.Lock()
		lane.refs--
		if lane.refs == 0 {
			delete(q.lanes, id)
		}
		q.mu.Unlock()
	}()
	if err := lane.gate.Acquire(ctx, 1); err != nil {
		return err
	}
	defer lane.gate.Release(1)
	for {
		k, err := q.store.Current(ctx, id)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, ErrAPIKeyNotFound) {
				return err
			}
			return ErrBillingServiceUnavailable.WithCause(err)
		}
		if k.IsExpired() {
			return ErrAPIKeyExpired
		}
		if k.IsQuotaExhausted() || k.Status == StatusAPIKeyQuotaExhausted {
			return ErrAPIKeyQuotaExhausted
		}
		if !k.IsActive() {
			return ErrAPIKeyNotFound
		}
		until, exceeded := k.windowThrottleUntil()
		remaining := time.Until(until)
		if remaining <= 0 {
			return nil
		}
		if !k.WindowRPMEnabled() {
			return exceeded
		}
		delay, err := q.store.TryStart(ctx, id, k.QuotaRPMLimit)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			// Same availability policy as the user and group RPM counters.
			slog.WarnContext(ctx, "gateway.key_window_rpm_unavailable", "api_key_id", id, "error", err)
			return nil
		}
		if delay == 0 {
			return ctx.Err()
		}
		timer := time.NewTimer(min(delay, remaining))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// HTTP retries, detached workers and repeat billing checks share one admission.
// Each subsequent Responses WS turn has its own scope.
func (s *BillingCacheService) AdmitKeyWindow(ctx context.Context, key *APIKey) error {
	if !key.WindowRPMEnabled() || s == nil || (s.cfg != nil && s.cfg.RunMode == config.RunModeSimple && !s.cfg.SimpleModeKeyRateLimitEnabled) {
		return nil
	}
	if s.windowRPM.store == nil {
		return ErrBillingServiceUnavailable
	}
	scope, _ := ctx.Value(rpmAdmissionScopeKey{}).(*rpmAdmissionScope)
	if scope == nil {
		return s.windowRPM.wait(ctx, key.ID)
	}
	scope.windowOnce.Do(func() { scope.windowErr = s.windowRPM.wait(ctx, key.ID) })
	return scope.windowErr
}

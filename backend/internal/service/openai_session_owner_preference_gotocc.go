package service

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"sync"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/accountbalance"
	"github.com/gin-gonic/gin"
)

// The session owner is a preference. It decides which account a session's next
// request tries first; it never refuses, fences or times a request. When the
// owner cannot serve, or just failed this session, the request runs on the
// account that does serve, and that account becomes the owner once it answers.
// A request that continues state held by the owner (previous_response_id, item
// references, tool outputs without their calls) stays with the owner as before.

type openAISessionCandidateSelector func(context.Context, string, map[int64]struct{}) (*AccountSelectionResult, OpenAIAccountScheduleDecision, error)

// selectAccountPreferringSessionOwner selects by session owner. When that ends
// with no account while accounts of the group sit in the gateway's own
// account+model cooldown, the cooldown yields and selection runs once more.
func (s *OpenAIGatewayService) selectAccountPreferringSessionOwner(
	ctx context.Context, req OpenAIAccountScheduleRequest, selectCandidate openAISessionCandidateSelector,
) (*AccountSelectionResult, OpenAIAccountScheduleDecision, error) {
	if req.SessionHash != "" && openAISessionRequestCanMove(ctx) && (req.PreviousResponseID == "" || req.PreviousResponseCanMove) {
		ids := session429(ctx, s.cache, rateLimitSessionKey(req.GroupID, req.SessionHash), 0, s.openAIWSSessionStickyTTL())
		// The canonical lookup adds durable exclusions to the same request-local
		// map so that owner-independent selection also respects them.
		req.sessionRateLimited = make(map[int64]struct{}, len(ids))
		for _, id := range ids {
			req.sessionRateLimited[id] = struct{}{}
		}
		req.ExcludedIDs = excludeSession429(req.ExcludedIDs, ids)
	}
	selection, decision, err := s.selectAccountBySessionOwner(ctx, req, selectCandidate)
	if errors.Is(err, ErrNoAvailableAccounts) && s.liftOpenAIModelTransientCooldowns(ctx, req) {
		return s.selectAccountBySessionOwner(ctx, req, selectCandidate)
	}
	return selection, decision, err
}

func (s *OpenAIGatewayService) selectAccountBySessionOwner(
	ctx context.Context, req OpenAIAccountScheduleRequest, selectCandidate openAISessionCandidateSelector,
) (*AccountSelectionResult, OpenAIAccountScheduleDecision, error) {
	store := s.openAISessionRouteStoreForRequest(ctx)
	if !openAISessionRouteApplies(req) || store == nil || req.SessionHash == "" {
		return s.selectAccountWithCanonicalRoute(ctx, req, selectCandidate)
	}
	session := openAISessionKey{
		domain: openAISessionRouteDomain(derefGroupID(req.GroupID)),
		digest: OpenAISessionRouteDigest(req.SessionHash),
	}
	recovery, _ := ctx.Value(openAISessionRecoveryKey{}).(openAISessionRecovery)
	// A same-account retry stays with its account; the failure it retries counts
	// from the session's next request.
	if failed := openAISessionFailedAccounts.active(session, time.Now()); len(failed) > 0 && !recovery.retry && openAISessionRequestCanMove(ctx) {
		leaving, leaveCtx := req, ctx
		leaving.ExcludedIDs = cloneExcludedAccountIDs(req.ExcludedIDs)
		if leaving.ExcludedIDs == nil {
			leaving.ExcludedIDs = make(map[int64]struct{}, len(failed))
		}
		for accountID := range failed {
			leaving.ExcludedIDs[accountID] = struct{}{}
		}
		if route, err := store.Get(ctx, session.domain, session.digest); err == nil {
			if _, ownerFailed := failed[route.OwnerAccountID]; ownerFailed {
				leaveCtx = context.WithValue(ctx, openAISessionRecoveryKey{}, openAISessionRecovery{accountID: route.OwnerAccountID, exhaustedOwner: route})
			}
		}
		if selection, decision, err := s.selectAccountWithCanonicalRoute(leaveCtx, leaving, selectCandidate); err == nil && selection != nil {
			settleOpenAISessionOwner(ctx, selection)
			return selection, decision, nil
		}
		// No other account can take the session: the failed one serves it.
	}
	selection, decision, err := s.selectAccountWithCanonicalRoute(ctx, req, selectCandidate)
	if (IsOpenAISessionRouteError(err) || errors.Is(err, ErrNoAvailableAccounts)) && openAISessionRequestCanMove(ctx) {
		// A request that carries its whole conversation runs without an owner.
		if len(req.sessionRateLimited) > 0 {
			ids := maps.Clone(req.sessionRateLimited)
			maps.Copy(ids, req.ExcludedIDs)
			req.ExcludedIDs = ids
		}
		selection, decision, err = selectCandidate(WithoutOpenAISessionRoute(ctx), req.SessionHash, req.ExcludedIDs)
		if selection != nil {
			selection.sessionRouteDisabled = true
		}
		return selection, decision, err
	}
	if err == nil && selection != nil {
		settleOpenAISessionOwner(ctx, selection)
	}
	return selection, decision, err
}

// settleOpenAISessionOwner lets the selected account run the request as the
// session's owner. When the recorded owner did not take the request, the change
// waits for the account's answer (recordOpenAISessionOwner).
func settleOpenAISessionOwner(ctx context.Context, selection *AccountSelectionResult) {
	a := selection.routeAttempt
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	var move *openAISessionOwnerMove
	if !a.preserveOwner && a.route.OwnerAccountID != a.accountID {
		if !openAISessionRequestCanMove(ctx) {
			// The forwarder answers this request with the resend-history error.
			return
		}
		move = &openAISessionOwnerMove{store: a.store, from: a.route}
		a.route.OwnerAccountID = a.accountID
	}
	a.route.LeaseID, a.route.LeaseExpiresAt = "", time.Time{}
	a.store = selectedOpenAISessionRoute{route: a.route, move: move}
}

// recordOpenAISessionOwner runs when the attempt's account answers the request.
// An account that answered in place of the recorded owner becomes the owner,
// unless another request of the session changed the owner first. An account
// that answers is off the session's failure list, also after a same-account
// retry. Call with the attempt locked.
func (a *openAISessionRouteAttempt) recordOpenAISessionOwner(ctx context.Context) {
	openAISessionFailedAccounts.forget(openAISessionKey{domain: a.route.AuthzDomain, digest: a.route.SessionDigest}, a.accountID)
	selected, ok := a.store.(selectedOpenAISessionRoute)
	if !ok || selected.move == nil {
		return
	}
	store, from := selected.move.store, selected.move.from
	// The owner change outlives a client that leaves after the first output, and
	// waits for the database no longer than its budget: the answer goes out either way.
	budget := accountbalance.SessionOwnerRecordTimeoutSeconds * time.Second
	recordCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), budget)
	defer cancel()
	a.store = selectedOpenAISessionRoute{route: a.route}
	lease := openAISessionRouteLeaseID()
	if _, err := store.BeginMigration(recordCtx, from.AuthzDomain, from.SessionDigest, from.Generation, a.accountID, lease, a.reason, time.Minute); err == nil {
		if moved, err := store.CommitOwner(recordCtx, from.AuthzDomain, from.SessionDigest, lease, a.accountID); err == nil {
			a.route = moved
			a.route.LeaseID, a.route.LeaseExpiresAt = "", time.Time{}
			a.store = selectedOpenAISessionRoute{route: a.route}
			a.log(recordCtx, "committed", a.reason)
			return
		}
	}
	// Not recorded: the lease this change may hold, also one written just before
	// the budget ran out, is released on a budget of its own, so the session's
	// next request does not meet it.
	releaseCtx, release := context.WithTimeout(context.WithoutCancel(ctx), budget)
	defer release()
	_ = store.AbandonMigration(releaseCtx, from.AuthzDomain, from.SessionDigest, lease)
}

// restoreOpenAISessionRoute hands a closed attempt whose account never answered
// back to the recorded route, so the request's next selection (the same account
// again, or another one) starts from the session's recorded owner. Call with
// the attempt locked.
func (a *openAISessionRouteAttempt) restoreOpenAISessionRoute() {
	if selected, ok := a.store.(selectedOpenAISessionRoute); ok && selected.move != nil {
		a.store, a.route = selected.move.store, selected.move.from
	}
}

// openAISessionRequestCanMove reports whether the request carries its whole
// conversation, so an account other than the session's owner can answer it.
func openAISessionRequestCanMove(ctx context.Context) bool {
	request, ok := ctx.Value(openAIClientRestrictionKey{}).(openAIClientRestrictionRequest)
	return !ok || openAISessionHistoryComplete(request.body)
}

// selectedOpenAISessionRoute is the route one request was selected on. A later
// owner change by another request of the same session leaves this one running.
type selectedOpenAISessionRoute struct {
	route OpenAISessionRoute
	move  *openAISessionOwnerMove
}

// openAISessionOwnerMove is an owner change that waits for the selected
// account's answer: the recorded route and the store that holds it.
type openAISessionOwnerMove struct {
	store OpenAISessionRouteStore
	from  OpenAISessionRoute
}

func (r selectedOpenAISessionRoute) Get(context.Context, string, string) (OpenAISessionRoute, error) {
	return r.route, nil
}

func (r selectedOpenAISessionRoute) CreateIfAbsent(context.Context, OpenAISessionRoute) (OpenAISessionRoute, error) {
	return r.route, nil
}

func (r selectedOpenAISessionRoute) BeginMigration(context.Context, string, string, int64, int64, string, string, time.Duration) (OpenAISessionRoute, error) {
	return r.route, nil
}

func (r selectedOpenAISessionRoute) CommitOwner(context.Context, string, string, string, int64) (OpenAISessionRoute, error) {
	return r.route, nil
}

func (r selectedOpenAISessionRoute) AbandonMigration(context.Context, string, string, string) error {
	return nil
}

func (r selectedOpenAISessionRoute) MarkSuspended(context.Context, string, string, int64, string) error {
	return nil
}

type openAISessionKey struct {
	domain string
	digest string
}

// openAISessionFailedAccounts holds, per session, the accounts whose upstream
// failed that session inside the avoidance window.
var openAISessionFailedAccounts = &openAISessionAccountFailures{entries: make(map[openAISessionKey]map[int64]time.Time)}

type openAISessionAccountFailures struct {
	mu      sync.Mutex
	entries map[openAISessionKey]map[int64]time.Time
}

func (f *openAISessionAccountFailures) note(session openAISessionKey, accountID int64, now time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for key, accounts := range f.entries {
		for id, until := range accounts {
			if !until.After(now) {
				delete(accounts, id)
			}
		}
		if len(accounts) == 0 {
			delete(f.entries, key)
		}
	}
	if f.entries[session] == nil {
		f.entries[session] = make(map[int64]time.Time)
	}
	f.entries[session][accountID] = now.Add(accountbalance.SessionFailedAccountAvoidSeconds * time.Second)
}

func (f *openAISessionAccountFailures) forget(session openAISessionKey, accountID int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.entries[session], accountID)
	if len(f.entries[session]) == 0 {
		delete(f.entries, session)
	}
}

func (f *openAISessionAccountFailures) active(session openAISessionKey, now time.Time) map[int64]struct{} {
	f.mu.Lock()
	defer f.mu.Unlock()
	var failed map[int64]struct{}
	for id, until := range f.entries[session] {
		if until.After(now) {
			if failed == nil {
				failed = make(map[int64]struct{})
			}
			failed[id] = struct{}{}
		}
	}
	return failed
}

// noteOpenAISessionAccountFailure remembers that this request's account broke
// the session's stream, so the session's next request selects another account.
// 502 failures are short-lived preferences. A terminal 429 lasts for the session.
func (s *OpenAIGatewayService) noteOpenAISessionAccountFailure(c *gin.Context, upstreamStatus int) {
	if upstreamStatus != http.StatusBadGateway && upstreamStatus != http.StatusTooManyRequests {
		return
	}
	a := openAIRouteAttempt(c.Request.Context())
	if a == nil {
		return
	}
	a.mu.Lock()
	session, accountID := openAISessionKey{domain: a.route.AuthzDomain, digest: a.route.SessionDigest}, a.accountID
	a.mu.Unlock()
	if upstreamStatus == http.StatusTooManyRequests {
		s.rememberOpenAISession429(c.Request.Context(), session, accountID)
		return
	}
	openAISessionFailedAccounts.note(session, accountID, time.Now())
}

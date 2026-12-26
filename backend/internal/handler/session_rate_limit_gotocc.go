package handler

import (
	"context"
	"net/http"

	"github.com/LuckyKuang/sub2api-plus/internal/service"
)

func (s *FailoverState) handleAccountFailure(ctx context.Context, gateway *service.GatewayService, group *int64, session string, account *service.Account, failure *service.UpstreamFailoverError) FailoverAction {
	if failure.StatusCode == http.StatusTooManyRequests && !failure.BoundUpstreamPassthrough && failure.ShouldRetryNextAccount() {
		failure.RetryableOnSameAccount = account.Retry429Enabled()
		if !sameAccountRetryAllowed(failure, s.SameAccountRetryCount[account.ID], effectiveSameAccountRetryLimit(failure, account)) {
			s.rateLimited = true
			gateway.RememberSession429(ctx, group, session, account.ID)
		}
	}
	return s.HandleFailoverError(ctx, gateway, account.ID, account.Platform, effectiveSameAccountRetryLimit(failure, account), failure)
}

// A tool request may have side effects upstream even before it returns any text.
// Leave that request alone, but keep the limit for the next movable turn.
func (h *OpenAIGatewayHandler) allowAccountFailover(ctx context.Context, group *int64, session string, account *service.Account, failure *service.UpstreamFailoverError) bool {
	if failure.ShouldRetryNextAccount() && (account.Platform != service.PlatformOpenAI || failure.AllowsOpenAIAccountSwitch()) {
		return true
	}
	if failure.StatusCode == http.StatusTooManyRequests && !failure.BoundUpstreamPassthrough {
		h.gatewayService.RememberSession429(ctx, group, session, account.ID)
	}
	return false
}

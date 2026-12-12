package service

import (
	"context"

	"github.com/LuckyKuang/sub2api-plus/internal/config"
)

type openAIImagesDirectModelRoutingCtxKey struct{}

func withOpenAIImagesDirectModelRouting(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, openAIImagesDirectModelRoutingCtxKey{}, true)
}

func openAIImagesDirectModelRoutingFromContext(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	enabled, _ := ctx.Value(openAIImagesDirectModelRoutingCtxKey{}).(bool)
	return enabled
}

func openAIAccountSupportsRequestedModel(ctx context.Context, account *Account, requestedModel string, requireCompact bool) bool {
	if account == nil {
		return false
	}
	if openAIImagesDirectModelRoutingFromContext(ctx) {
		return openAIAccountServesImagesModel(account, requestedModel)
	}
	return supportsOpenAIRequestModel(account, requestedModel, requireCompact)
}

// openAIAccountServesImagesModel reports whether the account takes an Images
// request for the model: under the requested name, or under the image model the
// account's own model mapping names for it. An OAuth account draws through
// Codex, which takes GPT image models only; other providers' image models
// (Gemini, Grok, nano-banana) are served by API keys.
func openAIAccountServesImagesModel(account *Account, requestedModel string) bool {
	if account.IsModelDirectlySupported(requestedModel) {
		return true
	}
	mappedModel, matched := account.ResolveMappedModel(requestedModel)
	if !matched {
		return false
	}
	if account.IsOpenAIApiKey() {
		return validateCompatibleImagesModel(mappedModel) == nil
	}
	return IsGPTImageGenerationModel(mappedModel)
}

// openAIImagesUpstreamModel is the model name an Images request carries to the
// account's upstream: the account's mapped model, and the requested name on a
// passthrough account.
func openAIImagesUpstreamModel(account *Account, requestModel string) string {
	if account.IsOpenAIPassthroughEnabled() {
		return requestModel
	}
	return account.GetMappedModel(requestModel)
}

func openAIAccountTransportCompatible(cfg *config.Config, resolver OpenAIWSProtocolResolver, account *Account, requiredTransport OpenAIUpstreamTransport) bool {
	if requiredTransport == OpenAIUpstreamTransportAny || requiredTransport == OpenAIUpstreamTransportHTTPSSE {
		return true
	}
	if account == nil || resolver == nil {
		return false
	}
	if requiredTransport == OpenAIUpstreamTransportResponsesWebsocketV2Ingress {
		if cfg == nil || !cfg.Gateway.OpenAIWS.ModeRouterV2Enabled {
			return resolver.Resolve(account).Transport == OpenAIUpstreamTransportResponsesWebsocketV2
		}
		mode := account.ResolveOpenAIResponsesWebSocketV2Mode(cfg.Gateway.OpenAIWS.IngressModeDefault)
		switch mode {
		case OpenAIWSIngressModeCtxPool, OpenAIWSIngressModePassthrough, OpenAIWSIngressModeHTTPBridge, OpenAIWSIngressModeShared, OpenAIWSIngressModeDedicated:
			return true
		default:
			return false
		}
	}
	return resolver.Resolve(account).Transport == requiredTransport
}

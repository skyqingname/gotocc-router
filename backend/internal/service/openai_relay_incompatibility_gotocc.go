package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/accountbalance"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const (
	openAIRelayIncompatibleReason            GatewayFailureReason = "openai_relay_incompatible_request"
	codexSessionIdentityConflictCode                              = "codex_session_identity_conflict"
	openAISessionIdentityConflictRetryReason                      = "codex_session_identity_conflict_strip_metadata"
)

var codexOptionalSessionHeaders = [...]string{
	codexTurnMetadataHeader, openAIWSWindowIDHeader, codexParentThreadIDHeader,
	openAISubagentHeader, "x-openai-memgen-request",
}

// The attempt budget is local to one account/turn. Rebuilt requests can add the
// incoming or configured headers back, so remove them after each retry build.
type codexSessionConflictRetry struct{ used bool }

func (r codexSessionConflictRetry) applyHeaders(headers http.Header) {
	if !r.used {
		return
	}
	for _, key := range codexOptionalSessionHeaders {
		deleteOpenAIHeaderEqualFold(headers, key)
	}
}

func (r *codexSessionConflictRetry) prepare(c *gin.Context, account *Account, headers http.Header, body []byte, resp *http.Response, rejection []byte, passthrough bool) ([]byte, bool) {
	if r.used || account == nil || !account.IsOpenAIApiKey() || resp.StatusCode != http.StatusBadRequest ||
		extractUpstreamErrorCode(rejection) != codexSessionIdentityConflictCode ||
		!isOpenAIRelayIncompatible400(account, resp.StatusCode, "", rejection) {
		return nil, false
	}

	// Inspect the same Guardian projection as the HTTP builder. A request
	// whose only removable markers were stripped on first send needs no replay.
	body = stripAPIKeyGuardianBodyMetadata(c, account, body)
	next, changed := stripCodexSessionConflictMetadata(body)
	if !changed {
		for _, key := range codexOptionalSessionHeaders {
			if openAIWSHeaderValue(headers, key) != "" {
				changed = true
				break
			}
		}
	}
	if !changed {
		return nil, false
	}
	r.used = true
	appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
		AccountID: account.ID, AccountName: account.Name, Platform: account.Platform,
		ProxyID: opsUpstreamProxyID(account), ProxyName: opsUpstreamProxyName(account),
		UpstreamStatusCode: resp.StatusCode, UpstreamRequestID: resp.Header.Get("x-request-id"),
		Kind: "retry", Reason: openAISessionIdentityConflictRetryReason, Passthrough: passthrough,
	})
	return next, true
}

func stripCodexSessionConflictMetadata(body []byte) ([]byte, bool) {
	cm := gjson.GetBytes(body, "client_metadata")
	if !cm.IsObject() {
		return body, false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(cm.Raw), &fields); err != nil {
		return body, false
	}
	before := len(fields)
	for _, key := range codexOptionalSessionHeaders {
		delete(fields, key)
	}
	delete(fields, "subagent_kind")
	for _, field := range codexAccountIdentityFields {
		if field.kind != "installation" {
			delete(fields, field.name)
		}
	}
	if len(fields) == before {
		return body, false
	}
	// Keep protocol features (including Responses Lite) and unknown siblings.
	var raw []byte
	if len(fields) > 0 {
		var err error
		raw, err = json.Marshal(fields)
		if err != nil {
			return body, false
		}
	}
	return replaceCodexClientMetadata(body, "client_metadata", raw)
}

func isOpenAIRelayIncompatible400(account *Account, status int, message string, payload []byte) bool {
	if status != http.StatusBadRequest || account == nil || !account.IsOpenAIApiKey() || openAIInputTerminalCode(status, payload) != "" {
		return false
	}
	if hit, _, _ := detectOpenAICyberPolicy(payload); hit || isOpenAIContextWindowError(message, payload) {
		return false
	}
	body := strings.ToLower(string(payload))
	message = strings.ToLower(message + "\n" + extractUpstreamErrorMessage(payload))
	for _, keyword := range accountbalance.OpenAIRelayIncompatible400Keywords {
		keyword = strings.ToLower(keyword)
		if strings.Contains(body, keyword) || strings.Contains(message, keyword) {
			return true
		}
	}
	return false
}

// openAIClientRejectionText is the upstream 400/422 rejection text a client
// may read, without the account's credentials or its upstream host name.
func openAIClientRejectionText(account *Account, status int, payload []byte) string {
	return sanitizeOpenAIPassthroughClientErrorText(account, codexRequestRejectionMessage(status, payload))
}

func newOpenAIRelayIncompatibleFailoverError(account *Account, headers http.Header, payload []byte) *UpstreamFailoverError {
	rejection := openAIClientRejectionText(account, http.StatusBadRequest, payload)
	return &UpstreamFailoverError{
		openAIRejectionMessage: rejection,
		StatusCode:             http.StatusBadRequest,
		ResponseHeaders:        headers.Clone(),
		ResponseBody:           payload,
		Stage:                  GatewayFailureStageInference,
		Scope:                  GatewayFailureScopeAccount,
		Reason:                 openAIRelayIncompatibleReason,
		NextAccountAction:      NextAccountRetry,
		ClientMessage:          rejection,
	}
}

func (s *OpenAIGatewayService) openAIRelayEventFailover(c *gin.Context, account *Account, headers http.Header, payload []byte, passthrough bool) *UpstreamFailoverError {
	message := extractOpenAISSEErrorMessage(payload)
	if !isOpenAIRelayIncompatible400(account, openAIWSRejectionStatus(payload), message, payload) {
		return nil
	}
	s.recordOpenAIStreamUpstreamError(c, account, passthrough, headers.Get("x-request-id"), "failover", payload, message)
	return newOpenAIRelayIncompatibleFailoverError(account, headers, payload)
}

func (s *OpenAIGatewayService) openAIWSDialFailover(ctx context.Context, c *gin.Context, account *Account, err error, passthrough bool) *UpstreamFailoverError {
	var dialErr *openAIWSDialError
	if !errors.As(err, &dialErr) {
		return nil
	}
	body := s.redactAgentIdentitySensitiveBody(ctx, account, dialErr.ResponseBody)
	message := sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(body)))
	if !isOpenAIRelayIncompatible400(account, dialErr.StatusCode, message, body) {
		return nil
	}
	setOpsUpstreamError(c, dialErr.StatusCode, message, "")
	appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
		Platform:           account.Platform,
		AccountID:          account.ID,
		AccountName:        account.Name,
		ProxyID:            opsUpstreamProxyID(account),
		ProxyName:          opsUpstreamProxyName(account),
		UpstreamStatusCode: dialErr.StatusCode,
		UpstreamRequestID:  dialErr.ResponseHeaders.Get("x-request-id"),
		Passthrough:        passthrough,
		Kind:               "failover",
		Message:            message,
	})
	return newOpenAIRelayIncompatibleFailoverError(account, dialErr.ResponseHeaders, body)
}

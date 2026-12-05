package service

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const codexGuardianHeader = "x-codex-guardian"

// Official Guardian-v2 scopes reviewer to its backend review model and emits
// classifier from the Guardian sampler. Neither role follows API-key failover.
func applyOpenAICodexGuardianHeader(c *gin.Context, account *Account, headers http.Header, model string) {
	deleteOpenAIHeaderEqualFold(headers, codexGuardianHeader)
	if role := strippedCodexGuardianRole(c, account); role != "" {
		if isPairedGuardianSubagent(openAIWSHeaderValue(headers, openAISubagentHeader), role) {
			deleteOpenAIHeaderEqualFold(headers, openAISubagentHeader)
		}
		turn := openAIWSHeaderValue(headers, codexTurnMetadataHeader)
		if cleaned, changed := stripGuardianTurnKind(turn, role); changed {
			deleteOpenAIHeaderEqualFold(headers, codexTurnMetadataHeader)
			if cleaned != "" {
				headers.Set(codexTurnMetadataHeader, cleaned)
			}
		}
	}
	if c == nil || c.Request == nil || !account.IsOpenAIOAuthLike() || isOpenAIResponsesCompactPath(c) {
		return
	}
	values := c.Request.Header.Values(codexGuardianHeader)
	if len(values) != 1 {
		return
	}
	role := strings.TrimSpace(values[0])
	if (role == "reviewer" && model == codexAutoReviewModel) ||
		(role == "classifier" && model != "" && strings.TrimSpace(c.GetHeader(openAISubagentHeader)) == "guardian") {
		headers.Set(codexGuardianHeader, role)
	}
}

package service

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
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

func strippedCodexGuardianRole(c *gin.Context, account *Account) string {
	if c == nil || c.Request == nil || account == nil || !account.IsOpenAIApiKey() {
		return ""
	}
	roles := c.Request.Header.Values(codexGuardianHeader)
	if len(roles) != 1 {
		return ""
	}
	role := strings.TrimSpace(roles[0])
	if role == "classifier" || role == "reviewer" {
		return role
	}
	return ""
}

func isPairedGuardianSubagent(value, role string) bool {
	name := strings.TrimSpace(value)
	return name == "guardian" || (name == "review" && role == "reviewer")
}

func stripGuardianTurnKind(turn, role string) (string, bool) {
	if !isPairedGuardianSubagent(codexSubagentKindFromMetadata(turn), role) {
		return turn, false
	}
	next, err := sjson.Delete(turn, "subagent_kind")
	if err != nil {
		return turn, false
	}
	if len(gjson.Parse(next).Map()) == 0 {
		return "", true
	}
	return next, true
}

// Keep embedded turn JSON in its original representation (string or object).
func stripGuardianClientMetadata(raw, role string) (string, bool) {
	metadata := gjson.Parse(raw)
	next := raw
	for _, key := range []string{openAISubagentHeader, "subagent_kind"} {
		if isPairedGuardianSubagent(metadata.Get(key).String(), role) {
			next, _ = sjson.Delete(next, key)
		}
	}
	turn := metadata.Get(codexTurnMetadataHeader)
	if cleaned, changed := stripGuardianTurnKind(turn.String(), role); changed {
		switch {
		case cleaned == "":
			next, _ = sjson.Delete(next, codexTurnMetadataHeader)
		case turn.IsObject():
			next, _ = sjson.SetRaw(next, codexTurnMetadataHeader, cleaned)
		default:
			next, _ = sjson.Set(next, codexTurnMetadataHeader, cleaned)
		}
	}
	if next == raw {
		return raw, false
	}
	if len(gjson.Parse(next).Map()) == 0 {
		return "", true
	}
	return next, true
}

func stripAPIKeyGuardianBodyMetadata(c *gin.Context, account *Account, body []byte) []byte {
	role := strippedCodexGuardianRole(c, account)
	if role == "" {
		return body
	}
	path := "client_metadata"
	if gjson.GetBytes(body, "type").String() == "response.create" && gjson.GetBytes(body, "response").IsObject() {
		path = "response.client_metadata"
	}
	metadata := gjson.GetBytes(body, path)
	if !metadata.IsObject() {
		return body
	}
	cleaned, changed := stripGuardianClientMetadata(metadata.Raw, role)
	if !changed {
		return body
	}
	next, _ := replaceCodexClientMetadata(body, path, []byte(cleaned))
	return next
}

func replaceCodexClientMetadata(body []byte, path string, raw []byte) ([]byte, bool) {
	var next []byte
	var err error
	if len(raw) == 0 {
		next, err = sjson.DeleteBytes(body, path)
	} else {
		next, err = sjson.SetRawBytes(body, path, raw)
	}
	if err != nil {
		return body, false
	}
	return next, true
}

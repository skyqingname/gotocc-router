package service

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/openai_compat"
)

// OpenAIInputFileSupportedExtraKey stores the per-account result of the file
// input compatibility probe. A false value excludes the account from requests
// containing input_file. An absent value keeps the historical candidate set.
const OpenAIInputFileSupportedExtraKey = "openai_input_file_supported"

// SupportsOpenAIInputFile reports whether an account can receive a Responses
// request containing an input_file item. File input requires a Responses-capable
// OpenAI-compatible upstream and can be disabled per account after a probe.
func (a *Account) SupportsOpenAIInputFile() bool {
	if a == nil || !a.IsOpenAICompatible() || a.IsGrok() {
		return false
	}
	if a.Type == AccountTypeAPIKey {
		// Account 731 currently resolves to zzone.cc.cd. The provider-level probe
		// rejected both text and audio input_file bodies, so keep that endpoint out
		// of the file-input pool even before its account extra is refreshed.
		if openAIInputFileEndpointUnsupported(a.GetCredential("base_url")) {
			return false
		}
		if supported, ok := a.Extra[OpenAIInputFileSupportedExtraKey].(bool); ok && !supported {
			return false
		}
		if !openai_compat.ShouldUseResponsesAPI(a.Extra) {
			return false
		}
	}
	return a.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityResponses)
}

// OpenAIRequestContainsInputFile reports whether a JSON request contains an
// input_file/file_data/file_id object. It only inspects already validated JSON
// and never logs or returns file contents.
func OpenAIRequestContainsInputFile(body []byte) bool {
	hasFile, _ := inspectOpenAIInputFile(body)
	return hasFile
}

// OpenAIRequestContainsMP3Input reports whether a file input carries an MP3
// MIME type, MP3 data URI, or an MP3 filename.
func OpenAIRequestContainsMP3Input(body []byte) bool {
	_, hasMP3 := inspectOpenAIInputFile(body)
	return hasMP3
}

func inspectOpenAIInputFile(body []byte) (bool, bool) {
	s := string(body)
	if !strings.Contains(s, "input_file") && !strings.Contains(s, "file_data") && !strings.Contains(s, "file_id") {
		return false, false
	}
	var root any
	if err := json.Unmarshal(body, &root); err != nil {
		return false, false
	}
	return inspectOpenAIInputFileValue(root, false)
}

func inspectOpenAIInputFileValue(value any, fileContext bool) (bool, bool) {
	switch current := value.(type) {
	case []any:
		hasFile, hasMP3 := false, false
		for _, item := range current {
			itemFile, itemMP3 := inspectOpenAIInputFileValue(item, fileContext)
			hasFile = hasFile || itemFile
			hasMP3 = hasMP3 || itemMP3
		}
		return hasFile, hasMP3
	case map[string]any:
		currentFile := fileContext
		for key, item := range current {
			if key == "type" {
				if typ, ok := item.(string); ok && strings.EqualFold(strings.TrimSpace(typ), "input_file") {
					currentFile = true
				}
			}
			if key == "file_data" || key == "file_id" {
				currentFile = true
			}
		}
		if !currentFile {
			hasFile, hasMP3 := false, false
			for _, item := range current {
				childFile, childMP3 := inspectOpenAIInputFileValue(item, false)
				hasFile = hasFile || childFile
				hasMP3 = hasMP3 || childMP3
			}
			return hasFile, hasMP3
		}
		// Inline base64 audio (data:audio/...) and inline base64 video (data:video/...)
		// are normalized into input_audio or bridged via media_video_understanding,
		// so they are neither unsupported MP3 file_ids nor document input_file items.
		for _, field := range []string{"file_data", "fileData", "data", "url"} {
			if raw, ok := current[field].(string); ok {
				lower := strings.ToLower(strings.TrimSpace(raw))
				if strings.HasPrefix(lower, "data:audio/") || strings.HasPrefix(lower, "data:video/") {
					return false, false
				}
			}
		}
		hasMP3 := false
		for key, item := range current {
			if text, ok := item.(string); ok && openAIFileValueIsMP3(key, text) {
				hasMP3 = true
			}
			childFile, childMP3 := inspectOpenAIInputFileValue(item, currentFile)
			if childFile {
				hasMP3 = hasMP3 || childMP3
			}
		}
		return true, hasMP3
	default:
		return false, false
	}
}

func openAIInputFileEndpointUnsupported(rawBaseURL string) bool {
	parsed, err := url.Parse(strings.TrimSpace(rawBaseURL))
	return err == nil && strings.EqualFold(parsed.Hostname(), "zzone.cc.cd")
}

func openAIFileValueIsMP3(key, value string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	value = strings.ToLower(strings.TrimSpace(value))
	if strings.HasPrefix(value, "data:audio/mpeg") || strings.HasPrefix(value, "data:audio/mp3") {
		return true
	}
	if key == "mime_type" || key == "mimetype" || key == "media_type" || key == "mediatype" || key == "content_type" || key == "contenttype" {
		return value == "audio/mpeg" || value == "audio/mp3"
	}
	if key == "filename" || key == "file_name" || key == "name" {
		return strings.HasSuffix(value, ".mp3")
	}
	return false
}

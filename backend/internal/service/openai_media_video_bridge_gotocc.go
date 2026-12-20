package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

const (
	maxInlineVideoBytes         = 32 << 20
	maxBridgedMediaDecodedBytes = 24 << 20
)

func inlineVideoDataURL(value string) (mimeType string, data []byte, ok bool, err error) {
	trimmed := strings.TrimSpace(value)
	if !strings.HasPrefix(strings.ToLower(trimmed), "data:video/") {
		return "", nil, false, nil
	}
	comma := strings.IndexByte(trimmed, ',')
	if comma < 0 || !strings.Contains(strings.ToLower(trimmed[:comma]), ";base64") {
		return "", nil, false, errors.New("inline video must be base64 data URL")
	}
	mimeType = strings.ToLower(strings.TrimSpace(strings.SplitN(trimmed[5:comma], ";", 2)[0]))
	switch mimeType {
	case "video/mp4", "video/quicktime", "video/webm", "video/x-matroska":
	default:
		return "", nil, false, errors.New("unsupported inline video MIME type")
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(trimmed[comma+1:]))
	if err != nil || len(decoded) == 0 {
		return "", nil, false, errors.New("invalid inline video base64")
	}
	if len(decoded) > maxInlineVideoBytes {
		return "", nil, false, errors.New("inline video exceeds 32 MiB")
	}
	return mimeType, decoded, true, nil
}

// OpenAIRequestContainsInlineVideo performs a zero-allocation byte check first
// so normal non-video requests pay zero JSON decoding cost on the hot path.
func OpenAIRequestContainsInlineVideo(body []byte) bool {
	if !bytes.Contains(body, []byte("data:video/")) && !bytes.Contains(body, []byte(`data:video\/`)) {
		return false
	}
	var value any
	if json.Unmarshal(body, &value) != nil {
		return false
	}
	var found bool
	var walk func(any)
	walk = func(v any) {
		if found {
			return
		}
		switch x := v.(type) {
		case string:
			trimmed := strings.TrimSpace(x)
			if strings.HasPrefix(strings.ToLower(trimmed), "data:video/") {
				found = true
			}
		case []any:
			for _, item := range x {
				walk(item)
			}
		case map[string]any:
			for _, item := range x {
				walk(item)
			}
		}
	}
	walk(value)
	return found
}

// NormalizeOpenAIResponsesAudioInput normalizes Chat-shaped input_audio,
// audio_url, and audio file attachments sent directly to /v1/responses into
// canonical Responses {"type":"input_audio","audio_url":"data:audio/..."}.
func NormalizeOpenAIResponsesAudioInput(body []byte) []byte {
	if !bytes.Contains(body, []byte("input_audio")) &&
		!bytes.Contains(body, []byte("audio_url")) &&
		!bytes.Contains(body, []byte("data:audio/")) &&
		!bytes.Contains(body, []byte(`data:audio\/`)) {
		return body
	}
	var root map[string]any
	if json.Unmarshal(body, &root) != nil || root == nil {
		return body
	}
	changed := false
	var walk func(any) any
	walk = func(v any) any {
		switch x := v.(type) {
		case []any:
			for i := range x {
				x[i] = walk(x[i])
			}
			return x
		case map[string]any:
			if normalized, ok := normalizeResponsesAudioPartMap(x); ok {
				changed = true
				return normalized
			}
			for k, item := range x {
				x[k] = walk(item)
			}
			return x
		default:
			return v
		}
	}
	walk(root)
	if !changed {
		return body
	}
	encoded, err := json.Marshal(root)
	if err != nil {
		return body
	}
	return encoded
}

func normalizeResponsesAudioMime(format string) string {
	switch strings.TrimPrefix(strings.ToLower(strings.TrimSpace(format)), ".") {
	case "mp3", "mpeg":
		return "audio/mpeg"
	case "m4a", "mp4":
		return "audio/mp4"
	case "wav", "":
		return "audio/wav"
	case "ogg":
		return "audio/ogg"
	case "flac":
		return "audio/flac"
	case "aac":
		return "audio/aac"
	case "webm":
		return "audio/webm"
	default:
		return "audio/" + strings.TrimPrefix(strings.ToLower(strings.TrimSpace(format)), ".")
	}
}

func normalizeResponsesAudioPartMap(m map[string]any) (map[string]any, bool) {
	partType, _ := m["type"].(string)
	switch partType {
	case "input_audio":
		if nested, ok := m["input_audio"].(map[string]any); ok {
			data, _ := nested["data"].(string)
			format, _ := nested["format"].(string)
			data = strings.TrimSpace(data)
			if data != "" {
				audioURL := data
				if !strings.HasPrefix(strings.ToLower(data), "data:audio/") {
					audioURL = "data:" + normalizeResponsesAudioMime(format) + ";base64," + data
				}
				out := map[string]any{"type": "input_audio", "audio_url": audioURL}
				if bp, exists := m["prompt_cache_breakpoint"]; exists {
					out["prompt_cache_breakpoint"] = bp
				}
				return out, true
			}
		}
		if nestedURL, ok := m["audio_url"].(map[string]any); ok {
			if u, _ := nestedURL["url"].(string); strings.TrimSpace(u) != "" {
				out := map[string]any{"type": "input_audio", "audio_url": strings.TrimSpace(u)}
				if bp, exists := m["prompt_cache_breakpoint"]; exists {
					out["prompt_cache_breakpoint"] = bp
				}
				return out, true
			}
		}
	case "audio_url":
		var u string
		switch raw := m["audio_url"].(type) {
		case string:
			u = strings.TrimSpace(raw)
		case map[string]any:
			s, _ := raw["url"].(string)
			u = strings.TrimSpace(s)
		}
		if u != "" {
			out := map[string]any{"type": "input_audio", "audio_url": u}
			if bp, exists := m["prompt_cache_breakpoint"]; exists {
				out["prompt_cache_breakpoint"] = bp
			}
			return out, true
		}
	case "input_file", "file":
		fileData, _ := m["file_data"].(string)
		filename, _ := m["filename"].(string)
		if nested, ok := m["file"].(map[string]any); ok {
			if fileData == "" {
				fileData, _ = nested["file_data"].(string)
			}
			if filename == "" {
				filename, _ = nested["filename"].(string)
			}
		}
		fileData = strings.TrimSpace(fileData)
		if strings.HasPrefix(strings.ToLower(fileData), "data:audio/") {
			out := map[string]any{"type": "input_audio", "audio_url": fileData}
			if bp, exists := m["prompt_cache_breakpoint"]; exists {
				out["prompt_cache_breakpoint"] = bp
			}
			return out, true
		}
		lowerName := strings.ToLower(strings.TrimSpace(filename))
		for _, ext := range []string{"mp3", "wav", "m4a", "aac", "ogg", "flac", "webm"} {
			if strings.HasSuffix(lowerName, "."+ext) && strings.Contains(fileData, ";base64,") {
				b64 := strings.TrimSpace(strings.SplitN(fileData, ";base64,", 2)[1])
				if b64 != "" {
					out := map[string]any{
						"type":      "input_audio",
						"audio_url": "data:" + normalizeResponsesAudioMime(ext) + ";base64," + b64,
					}
					if bp, exists := m["prompt_cache_breakpoint"]; exists {
						out["prompt_cache_breakpoint"] = bp
					}
					return out, true
				}
			}
		}
	}
	return nil, false
}

func extractInlineVideoFromPartMap(m map[string]any) (mime string, data []byte, ok bool, err error) {
	if _, hasType := m["type"].(string); !hasType {
		return "", nil, false, nil
	}
	for _, key := range []string{"video_url", "input_video", "file_data", "fileData", "url", "data", "file"} {
		val, exists := m[key]
		if !exists {
			continue
		}
		switch typed := val.(type) {
		case string:
			if mime, data, ok, err := inlineVideoDataURL(typed); ok || err != nil {
				return mime, data, ok, err
			}
		case map[string]any:
			for _, subKey := range []string{"url", "data", "file_data", "fileData"} {
				if subVal, subExists := typed[subKey]; subExists {
					if subStr, isStr := subVal.(string); isStr {
						if mime, data, ok, err := inlineVideoDataURL(subStr); ok || err != nil {
							return mime, data, ok, err
						}
					}
				}
			}
		}
	}
	return "", nil, false, nil
}

func publicUploadTarget(raw string) (*url.URL, []net.IP, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return nil, nil, errors.New("media upload URL must use https without credentials")
	}
	ips, err := net.LookupIP(u.Hostname())
	if err != nil || len(ips) == 0 {
		return nil, nil, errors.New("media upload URL hostname cannot be resolved")
	}
	for _, ip := range ips {
		v4 := ip.To4()
		isCGNAT := v4 != nil && v4[0] == 100 && (v4[1]&0xc0) == 64
		isLinkLocal4 := v4 != nil && v4[0] == 169 && v4[1] == 254
		if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() ||
			ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
			ip.IsInterfaceLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() ||
			isCGNAT || isLinkLocal4 {
			return nil, nil, errors.New("media upload URL resolves to a non-public address")
		}
	}
	return u, ips, nil
}

func uploadInlineVideo(ctx context.Context, rawURL string, headers map[string]any, data []byte) error {
	u, ips, err := publicUploadTarget(rawURL)
	if err != nil {
		return err
	}
	port := u.Port()
	if port == "" {
		port = "443"
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	transport := &http.Transport{
		ForceAttemptHTTP2:   false,
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: 10 * time.Second,
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var lastErr error
			for _, ip := range ips {
				conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, errors.New("verified upload address unavailable")
		},
	}
	defer transport.CloseIdleConnections()

	client := &http.Client{
		Transport:     transport,
		Timeout:       90 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u.String(), bytes.NewReader(data))
	if err != nil {
		return err
	}
	for key, value := range headers {
		trimmedKey := strings.TrimSpace(key)
		if text, ok := value.(string); ok && trimmedKey != "" {
			lowerKey := strings.ToLower(trimmedKey)
			if lowerKey == "authorization" || lowerKey == "cookie" || lowerKey == "host" {
				continue
			}
			req.Header.Set(trimmedKey, text)
		}
	}
	req.ContentLength = int64(len(data))
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("media upload failed with status %d", resp.StatusCode)
	}
	return nil
}

func inlineVideoFilenameForMime(mime string) string {
	switch mime {
	case "video/quicktime":
		return "inline-video.mov"
	case "video/webm":
		return "inline-video.webm"
	case "video/x-matroska":
		return "inline-video.mkv"
	default:
		return "inline-video.mp4"
	}
}

func (s *OpenAIGatewayService) bridgeInlineVideo(ctx context.Context, account *Account, body []byte) ([]byte, error) {
	var root any
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, err
	}
	var (
		mime     string
		raw      []byte
		found    bool
		parseErr error
	)
	var find func(any)
	find = func(v any) {
		if found || parseErr != nil {
			return
		}
		switch x := v.(type) {
		case []any:
			for _, item := range x {
				find(item)
			}
		case map[string]any:
			if m, d, ok, err := extractInlineVideoFromPartMap(x); ok || err != nil {
				mime, raw, found, parseErr = m, d, ok, err
				return
			}
			for _, item := range x {
				find(item)
			}
		}
	}
	find(root)
	if parseErr != nil {
		return nil, parseErr
	}
	if !found {
		return body, nil
	}

	model := "gpt-6.3-astra"
	if value := strings.TrimSpace(gjson.GetBytes(body, "model").String()); value != "" {
		model = value
	}
	createBody, _ := json.Marshal(map[string]any{
		"filename":   inlineVideoFilenameForMime(mime),
		"size_bytes": len(raw),
		"mime_type":  mime,
		"model":      model,
	})
	createStatus, _, createPayload, err := s.forwardMediaVideo(ctx, account, "/media/videos", createBody, mediaVideoBodyLimit)
	if err != nil {
		return nil, err
	}
	if createStatus < 200 || createStatus >= 300 {
		return nil, fmt.Errorf("media video create failed with status %d", createStatus)
	}
	var created struct {
		VideoID       string         `json:"video_id"`
		UploadURL     string         `json:"upload_url"`
		UploadHeaders map[string]any `json:"upload_headers"`
	}
	if err := json.Unmarshal(createPayload, &created); err != nil || !validMediaVideoID(created.VideoID) {
		return nil, errors.New("media video create returned invalid video_id")
	}
	if err := uploadInlineVideo(ctx, created.UploadURL, created.UploadHeaders, raw); err != nil {
		return nil, err
	}

	endSeconds := 60.0
	deadline := time.Now().Add(45 * time.Second)
	for {
		completeStatus, _, completePayload, err := s.forwardMediaVideo(ctx, account, "/media/videos/"+created.VideoID+"/complete", []byte(`{}`), mediaVideoBodyLimit)
		if err != nil {
			return nil, err
		}
		if completeStatus < 200 || completeStatus >= 300 {
			return nil, fmt.Errorf("media video complete failed with status %d", completeStatus)
		}
		var state struct {
			Status   string `json:"status"`
			Metadata struct {
				DurationSeconds float64 `json:"duration_seconds"`
				Duration        float64 `json:"duration"`
			} `json:"metadata"`
		}
		if json.Unmarshal(completePayload, &state) != nil {
			return nil, errors.New("media video complete returned invalid JSON")
		}
		switch strings.ToLower(strings.TrimSpace(state.Status)) {
		case "ready":
			dur := state.Metadata.DurationSeconds
			if dur <= 0 {
				dur = state.Metadata.Duration
			}
			if dur > 0 && !math.IsNaN(dur) && !math.IsInf(dur, 0) && dur < endSeconds {
				endSeconds = math.Max(dur, 0.5)
			}
			goto videoReady
		case "failed", "expired":
			return nil, fmt.Errorf("media video processing %s", strings.ToLower(strings.TrimSpace(state.Status)))
		}
		if time.Now().After(deadline) {
			return nil, errors.New("media video extraction timed out")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(700 * time.Millisecond):
		}
	}

videoReady:
	isChatRequest := gjson.GetBytes(body, "messages").Exists() && !gjson.GetBytes(body, "input").Exists()
	replacement := make([]any, 0, 16)
	totalMediaBytes := 0
	cursor := ""
	for page := 0; page < 4; page++ {
		readReq := map[string]any{
			"start_seconds": 0,
			"end_seconds":   endSeconds,
			"fps":           1,
			"resolution":    720,
			"modalities":    []string{"frames", "audio"},
		}
		if cursor != "" {
			readReq["cursor"] = cursor
		}
		encodedReq, _ := json.Marshal(readReq)
		readStatus, _, readPayload, err := s.forwardMediaVideo(ctx, account, "/media/videos/"+created.VideoID+"/read", encodedReq, mediaVideoReadLimit)
		if err != nil {
			return nil, err
		}
		if readStatus < 200 || readStatus >= 300 {
			return nil, fmt.Errorf("media video read failed with status %d", readStatus)
		}
		var pageBody map[string]any
		if json.Unmarshal(readPayload, &pageBody) != nil {
			return nil, errors.New("media video read returned invalid JSON")
		}
		blocks, _ := pageBody["content"].([]any)
		for _, rawBlock := range blocks {
			block, ok := rawBlock.(map[string]any)
			if !ok {
				continue
			}
			blockType, _ := block["type"].(string)
			switch blockType {
			case "text":
				if txt, _ := block["text"].(string); strings.TrimSpace(txt) != "" {
					if isChatRequest {
						replacement = append(replacement, map[string]any{"type": "text", "text": txt})
					} else {
						replacement = append(replacement, map[string]any{"type": "input_text", "text": txt})
					}
				}
			case "image":
				data, _ := block["data"].(string)
				data = strings.TrimSpace(data)
				if data == "" {
					continue
				}
				totalMediaBytes += len(data) * 3 / 4
				if totalMediaBytes > maxBridgedMediaDecodedBytes {
					break
				}
				mt, _ := block["mimeType"].(string)
				if mt == "" {
					mt, _ = block["mime_type"].(string)
				}
				if mt == "" {
					mt = "image/jpeg"
				}
				if isChatRequest {
					replacement = append(replacement, map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:" + mt + ";base64," + data}})
				} else {
					replacement = append(replacement, map[string]any{"type": "input_image", "image_url": "data:" + mt + ";base64," + data})
				}
			case "audio":
				data, _ := block["data"].(string)
				data = strings.TrimSpace(data)
				if data == "" {
					continue
				}
				totalMediaBytes += len(data) * 3 / 4
				if totalMediaBytes > maxBridgedMediaDecodedBytes {
					break
				}
				mt, _ := block["mimeType"].(string)
				if mt == "" {
					mt, _ = block["mime_type"].(string)
				}
				if mt == "" {
					mt = "audio/wav"
				}
				if isChatRequest {
					replacement = append(replacement, map[string]any{
						"type": "input_audio",
						"input_audio": map[string]any{
							"data":   data,
							"format": chatAudioFormatFromMime(mt),
						},
					})
				} else {
					replacement = append(replacement, map[string]any{"type": "input_audio", "audio_url": "data:" + mt + ";base64," + data})
				}
			}
		}
		if totalMediaBytes > maxBridgedMediaDecodedBytes {
			break
		}
		hasMore, _ := pageBody["has_more"].(bool)
		next, _ := pageBody["next_cursor"].(string)
		if !hasMore || next == "" || !strings.HasPrefix(next, "vc_") {
			break
		}
		cursor = next
	}
	if len(replacement) == 0 {
		return nil, errors.New("media video read returned no usable content blocks")
	}

	var replace func(any) any
	replace = func(v any) any {
		switch x := v.(type) {
		case []any:
			out := make([]any, 0, len(x)+len(replacement))
			for _, item := range x {
				if m, ok := item.(map[string]any); ok {
					if _, _, isVid, _ := extractInlineVideoFromPartMap(m); isVid {
						out = append(out, replacement...)
						continue
					}
				}
				out = append(out, replace(item))
			}
			return out
		case map[string]any:
			out := make(map[string]any, len(x))
			for key, item := range x {
				out[key] = replace(item)
			}
			return out
		default:
			return v
		}
	}
	return json.Marshal(replace(root))
}

func chatAudioFormatFromMime(mime string) string {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "audio/mpeg", "audio/mp3":
		return "mp3"
	case "audio/mp4", "audio/m4a":
		return "m4a"
	case "audio/ogg":
		return "ogg"
	case "audio/flac":
		return "flac"
	case "audio/aac":
		return "aac"
	case "audio/webm":
		return "webm"
	default:
		return "wav"
	}
}

// BridgeInlineVideo performs the zero-config MuxSense extraction after account selection.
func (s *OpenAIGatewayService) BridgeInlineVideo(ctx context.Context, account *Account, body []byte) ([]byte, error) {
	return s.bridgeInlineVideo(ctx, account, body)
}

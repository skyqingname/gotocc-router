package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

const maxInlineVideoBytes = 32 << 20

func inlineVideoDataURL(value string) (mimeType string, data []byte, ok bool, err error) {
	if !strings.HasPrefix(value, "data:video/") {
		return "", nil, false, nil
	}
	comma := strings.IndexByte(value, ',')
	if comma < 0 || !strings.Contains(value[:comma], ";base64") {
		return "", nil, false, errors.New("inline video must be base64 data URL")
	}
	mimeType = strings.TrimPrefix(strings.SplitN(value[5:comma], ";", 2)[0], "")
	if !strings.HasPrefix(mimeType, "video/") {
		return "", nil, false, errors.New("unsupported inline video MIME type")
	}
	switch strings.ToLower(mimeType) {
	case "video/mp4", "video/quicktime", "video/webm", "video/x-matroska":
	default:
		return "", nil, false, errors.New("unsupported inline video MIME type")
	}
	decoded, err := base64.StdEncoding.DecodeString(value[comma+1:])
	if err != nil {
		return "", nil, false, errors.New("invalid inline video base64")
	}
	if len(decoded) > maxInlineVideoBytes {
		return "", nil, false, errors.New("inline video exceeds 32 MiB")
	}
	return mimeType, decoded, true, nil
}

func OpenAIRequestContainsInlineVideo(body []byte) bool {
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
			_, _, found, _ = inlineVideoDataURL(x)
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

func mediaVideoInlineValue(v any) (mime string, data []byte, ok bool, err error) {
	switch x := v.(type) {
	case string:
		return inlineVideoDataURL(x)
	case map[string]any:
		for _, key := range []string{"url", "data", "file_data", "fileData"} {
			if val, exists := x[key]; exists {
				if mime, data, ok, err := mediaVideoInlineValue(val); ok || err != nil {
					return mime, data, ok, err
				}
			}
		}
	}
	return "", nil, false, nil
}

func publicUploadTarget(raw string) (*url.URL, []net.IP, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return nil, nil, errors.New("media upload URL must use https")
	}
	ips, err := net.LookupIP(u.Hostname())
	if err != nil || len(ips) == 0 {
		return nil, nil, errors.New("media upload URL hostname cannot be resolved")
	}
	for _, ip := range ips {
		if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsInterfaceLocalMulticast() || (ip.To4() != nil && ip.To4()[0] == 100 && ip.To4()[1]&0xc0 == 64) || (ip.To4() != nil && ip.To4()[0] == 169 && ip.To4()[1] == 254) {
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
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	transport := &http.Transport{ForceAttemptHTTP2: false, DisableKeepAlives: true, DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
		for _, ip := range ips {
			conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), func() string {
				if u.Port() != "" {
					return u.Port()
				}
				return "443"
			}()))
			if err == nil {
				return conn, nil
			}
		}
		return nil, errors.New("verified upload address unavailable")
	}}
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u.String(), bytes.NewReader(data))
	if err != nil {
		return err
	}
	for key, value := range headers {
		if text, ok := value.(string); ok && strings.TrimSpace(key) != "" {
			req.Header.Set(key, text)
		}
	}
	req.ContentLength = int64(len(data))
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("media upload failed with status %d", resp.StatusCode)
	}
	return nil
}

func (s *OpenAIGatewayService) bridgeInlineVideo(ctx context.Context, account *Account, body []byte) ([]byte, error) {
	var root any
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, err
	}
	var mime string
	var raw []byte
	var found bool
	var find func(any)
	find = func(v any) {
		if found {
			return
		}
		switch x := v.(type) {
		case string:
			mime, raw, found, _ = inlineVideoDataURL(x)
		case []any:
			for _, item := range x {
				find(item)
			}
		case map[string]any:
			for _, item := range x {
				find(item)
			}
		}
	}
	find(root)
	if !found {
		return body, nil
	}
	model := "gpt-6.3-astra"
	if value := gjson.GetBytes(body, "model").String(); value != "" {
		model = value
	}
	createBody, _ := json.Marshal(map[string]any{"filename": "inline-video", "size_bytes": len(raw), "mime_type": mime, "model": model})
	_, _, create, err := s.forwardMediaVideo(ctx, account, "/media/videos", createBody, mediaVideoBodyLimit)
	if err != nil {
		return nil, err
	}
	var created struct {
		VideoID       string         `json:"video_id"`
		UploadURL     string         `json:"upload_url"`
		UploadHeaders map[string]any `json:"upload_headers"`
	}
	if err := json.Unmarshal(create, &created); err != nil || !validMediaVideoID(created.VideoID) {
		return nil, errors.New("media video create returned invalid video_id")
	}
	if err := uploadInlineVideo(ctx, created.UploadURL, created.UploadHeaders, raw); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(45 * time.Second)
	for {
		_, _, complete, err := s.forwardMediaVideo(ctx, account, "/media/videos/"+created.VideoID+"/complete", []byte(`{}`), mediaVideoBodyLimit)
		if err != nil {
			return nil, err
		}
		var state struct {
			Status string `json:"status"`
		}
		_ = json.Unmarshal(complete, &state)
		if strings.EqualFold(state.Status, "ready") {
			break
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
	var pages []map[string]any
	cursor := ""
	for page := 0; page < 4; page++ {
		readBody := map[string]any{"start_seconds": 0, "end_seconds": 60, "fps": 1, "resolution": 720, "modalities": []string{"frames", "audio"}}
		if cursor != "" {
			readBody["next_cursor"] = cursor
		}
		encoded, _ := json.Marshal(readBody)
		_, _, read, err := s.forwardMediaVideo(ctx, account, "/media/videos/"+created.VideoID+"/read", encoded, mediaVideoReadLimit)
		if err != nil {
			return nil, err
		}
		var pageBody map[string]any
		if json.Unmarshal(read, &pageBody) != nil {
			return nil, errors.New("media video read returned invalid JSON")
		}
		pages = append(pages, pageBody)
		next, _ := pageBody["next_cursor"].(string)
		if next == "" || !strings.HasPrefix(next, "vc_") {
			break
		}
		cursor = next
	}
	text := strings.Builder{}
	replacement := make([]any, 0, 8)
	for _, page := range pages {
		if value, ok := page["text"].(string); ok {
			text.WriteString(value)
		}
		if image, ok := page["image"].(map[string]any); ok {
			if data, ok := image["data"].(string); ok {
				mt, _ := image["mime_type"].(string)
				replacement = append(replacement, map[string]any{"type": "input_image", "image_url": "data:" + mt + ";base64," + data})
			}
		}
		if audio, ok := page["audio"].(map[string]any); ok {
			if data, ok := audio["data"].(string); ok {
				mt, _ := audio["mime_type"].(string)
				replacement = append(replacement, map[string]any{"type": "input_audio", "audio_url": "data:" + mt + ";base64," + data})
			}
		}
	}
	replacement = append([]any{map[string]any{"type": "input_text", "text": text.String()}}, replacement...)
	var replace func(any) any
	replace = func(v any) any {
		switch x := v.(type) {
		case []any:
			out := make([]any, 0, len(x))
			for _, item := range x {
				out = append(out, replace(item))
			}
			return out
		case map[string]any:
			if _, _, ok, _ := mediaVideoInlineValue(x); ok {
				return replacement
			}
			out := make(map[string]any, len(x))
			for key, item := range x {
				out[key] = replace(item)
			}
			return out
		default:
			return v
		}
	}
	result, err := json.Marshal(replace(root))
	return result, err
}

// BridgeInlineVideo performs the zero-config MuxSense extraction after account selection.
func (s *OpenAIGatewayService) BridgeInlineVideo(ctx context.Context, account *Account, body []byte) ([]byte, error) {
	return s.bridgeInlineVideo(ctx, account, body)
}

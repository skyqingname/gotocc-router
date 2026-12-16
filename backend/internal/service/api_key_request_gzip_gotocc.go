package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/klauspost/compress/gzip"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/accountbalance"
)

// An API-key account sends its conversation through a relay. The relays in use
// (two sub2api-family sites and two new-api-family sites, checked on
// 2026-12-09 for Responses, Chat Completions, Messages and Gemini) all decode a
// gzip request body; the new-api family rejects zstd. The provider's own
// OpenAI API accepts only zstd and is not a relay, so it keeps the plain body.

type apiKeyRequestCompressionKey struct{}

// markAPIKeyRequestCompression runs in the shared outbound preparation, where
// the credential account is known; the transport encodes the body later. Grok
// accounts use gateway.grok. Ollama Cloud has no verified gzip support.
func markAPIKeyRequestCompression(req *http.Request, account *Account) {
	if account != nil && account.Type == AccountTypeAPIKey && !account.IsGrok() && !account.IsOllamaCloud() {
		*req = *req.WithContext(context.WithValue(req.Context(), apiKeyRequestCompressionKey{}, true))
	}
}

// AllowHostRequestGzip keeps the optional host list separate from account
// compression and from the native OpenAI and Grok transports.
func AllowHostRequestGzip(req *http.Request) bool {
	marked, _ := req.Context().Value(apiKeyRequestCompressionKey{}).(bool)
	profile := HTTPUpstreamProfileFromContext(req.Context())
	return !marked && profile != HTTPUpstreamProfileOpenAI && profile != HTTPUpstreamProfileGrok &&
		!isOfficialOpenAIModelsBaseURL(req.URL.String())
}

var apiKeyRequestGzipWriters = sync.Pool{New: func() any {
	writer, _ := gzip.NewWriterLevel(nil, accountbalance.APIKeyRequestGzipLevel)
	return writer
}}

// CompressAPIKeyRequestBody gzip-encodes a marked conversation body of at least
// the configured size right before it is sent, after every body rewrite and
// the outbound observation.
func CompressAPIKeyRequestBody(req *http.Request) error {
	marked, _ := req.Context().Value(apiKeyRequestCompressionKey{}).(bool)
	if !marked || req.ContentLength < accountbalance.APIKeyRequestGzipMinBytes ||
		req.Header.Get("Content-Encoding") != "" || isOfficialOpenAIModelsBaseURL(req.URL.String()) ||
		!slices.ContainsFunc(accountbalance.APIKeyRequestGzipPathSuffixes[:], func(suffix string) bool {
			return strings.HasSuffix(req.URL.Path, suffix)
		}) {
		return nil
	}
	writer := apiKeyRequestGzipWriters.Get().(*gzip.Writer)
	defer apiKeyRequestGzipWriters.Put(writer)
	var encoded bytes.Buffer
	encoded.Grow(int(req.ContentLength / 4))
	writer.Reset(&encoded)
	if _, err := io.Copy(writer, req.Body); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	_ = req.Body.Close()
	body := encoded.Bytes()
	req.Header.Set("Content-Encoding", "gzip")
	req.Body = io.NopCloser(bytes.NewReader(body))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}
	req.ContentLength = int64(len(body))
	return nil
}

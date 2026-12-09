package service

import (
	"bytes"
	"io"
	"net/http"
	"slices"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/accountbalance"
)

// A relay endpoint listed in the root parameters decodes a zstd request body
// (checked against the live relay on 2026-12-09, including bodies whose frame
// exceeds the 2 MiB window). A conversation body shrinks about five times, so
// its upload over the long path to the relay takes about a fifth of the time.
// The encoder is the one the Grok sampler routes use.
func compressOpenAIRelayRequest(req *http.Request) error {
	if req.ContentLength < accountbalance.OpenAIRelayRequestZstdMinBytes ||
		!slices.Contains(accountbalance.OpenAIRelayRequestZstdURLs[:], req.URL.Scheme+"://"+req.URL.Host+req.URL.Path) {
		return nil
	}
	plain := make([]byte, req.ContentLength)
	if _, err := io.ReadFull(req.Body, plain); err != nil {
		return err
	}
	_ = req.Body.Close()
	encoded, err := encodeGrokJSONRequest(req.Context(), plain)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Encoding", "zstd")
	req.Body = io.NopCloser(bytes.NewReader(encoded))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(encoded)), nil
	}
	req.ContentLength = int64(len(encoded))
	return nil
}

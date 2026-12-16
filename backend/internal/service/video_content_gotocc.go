package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/accountbalance"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/httputil"

	"github.com/gin-gonic/gin"
)

const videoContentUnavailableMessage = "The video was completed but its file is unavailable upstream. Stop automatic retries and check your saved copy."

var ErrVideoContentUnavailable = errors.New(videoContentUnavailableMessage)

// The persisted row is shared by the API-key and task-center routes even
// when the public ID and the provider's ID differ. Neither ID is a cache key.
func completedVideoContentKey(task *OpenAIVideoTask) string {
	if task == nil || task.ID <= 0 || task.Status != OpenAIVideoTaskStatusCompleted {
		return ""
	}
	return strconv.FormatInt(task.ID, 10)
}

func (s *OpenAIGatewayService) videoContentMissStatus(key string) int {
	if key == "" || s == nil || s.videoContentMisses == nil {
		return 0
	}
	status, _ := s.videoContentMisses.Get(key)
	code, _ := status.(int)
	return code
}

func writeVideoContentUnavailable(c *gin.Context, status int) error {
	if c != nil && c.Writer != nil && !c.Writer.Written() {
		// The error is entirely local. No provider message, body or headers
		// are forwarded, including when serving the cached status.
		MarkLocalOpenAIError(c)
		c.Header("Cache-Control", "no-store")
		c.JSON(status, gin.H{"error": gin.H{
			"type": "invalid_request_error", "code": "video_content_unavailable",
			"message": videoContentUnavailableMessage, "retryable": false,
		}})
	}
	return ErrVideoContentUnavailable
}

type browserVideoDeliveryKey struct{}

// BrowserVideoDelivery is set only on the authorized task-center file request,
// never on a status lookup or an API key request. Range requests ignore it.
func BrowserVideoDelivery(ctx context.Context) bool {
	return ctx.Value(browserVideoDeliveryKey{}) == true
}

// BrowserVideoURL accepts only short-lived, host-only signed storage GETs.
// The provider ticket, its API credentials and redirect headers stay private.
func BrowserVideoURL(target *url.URL) bool {
	if target.User != nil || target.Fragment != "" || target.Path == "" || target.Path == "/" || target.Scheme+"://"+target.Host != accountbalance.VideoDownloadOrigin {
		return false
	}
	// Accept exactly the six fields used by the storage signer. Never pass
	// through an extra provider ticket or an ambiguous duplicate parameter.
	q, err := url.ParseQuery(target.RawQuery)
	if err != nil || len(q) != 6 {
		return false
	}
	for _, values := range q {
		if len(values) != 1 {
			return false
		}
	}
	seconds, err := strconv.Atoi(q.Get("X-Amz-Expires"))
	return err == nil && seconds > 0 && seconds <= accountbalance.VideoDownloadMaxAgeSeconds &&
		q.Get("X-Amz-Algorithm") == "AWS4-HMAC-SHA256" && q.Get("X-Amz-SignedHeaders") == "host" &&
		q.Get("X-Amz-Signature") != "" && q.Get("X-Amz-Date") != "" && q.Get("X-Amz-Credential") != ""
}

// The caller closes response.Body on return, including the last resumed body.
// Only resume a full, unencoded GET of the same representation. A range
// requested by the client already has its own offsets.
func (s *OpenAIGatewayService) streamVideoContent(c *gin.Context, request *http.Request, response *http.Response, account *Account, proxyURL string) error {
	total := response.ContentLength
	full := request.Header.Get("Range") == ""
	if full && response.StatusCode == http.StatusPartialContent &&
		(total <= 0 || response.Header.Get("Content-Range") != fmt.Sprintf("bytes 0-%d/%d", total-1, total)) {
		return errors.New("upstream returned a partial video for a full download")
	}

	etag := response.Header.Get("ETag")
	resumable := full && request.Method == http.MethodGet && request.Body == nil &&
		response.StatusCode == http.StatusOK && total > 0 && response.Header.Get("Content-Encoding") == "" &&
		strings.EqualFold(response.Header.Get("Accept-Ranges"), "bytes") &&
		len(etag) >= 2 && etag[0] == '"' && etag[len(etag)-1] == '"'

	if total > 0 {
		c.Header("Content-Length", strconv.FormatInt(total, 10))
	}
	var written int64
	for attempt := 0; ; attempt++ {
		n, err := io.Copy(c.Writer, response.Body)
		written += n
		if err == nil && written > 0 && (total < 0 || written == total) {
			return nil
		}
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		var op *net.OpError
		readInterrupted := errors.Is(err, io.ErrUnexpectedEOF) || (errors.As(err, &op) && op.Op == "read")
		if !resumable || !readInterrupted || n == 0 || written >= total ||
			c.Request.Context().Err() != nil || attempt >= accountbalance.VideoContentResumeAttempts {
			return fmt.Errorf("video transfer stopped after %d bytes: %w", written, err)
		}

		next := request.Clone(request.Context())
		next.Header.Set("Range", fmt.Sprintf("bytes=%d-", written))
		next.Header.Set("If-Range", etag)
		part, err := s.httpUpstream.Do(next, proxyURL, account.ID, account.Concurrency)
		if err != nil {
			// The request URL may contain a signed download token.
			return fmt.Errorf("video resume failed at byte %d", written)
		}
		want := fmt.Sprintf("bytes %d-%d/%d", written, total-1, total)
		if part.StatusCode != http.StatusPartialContent || part.Header.Get("Content-Range") != want ||
			part.Header.Get("ETag") != etag || part.ContentLength != total-written || part.Header.Get("Content-Encoding") != "" {
			_ = part.Body.Close()
			return fmt.Errorf("invalid video resume response at byte %d (HTTP %d)", written, part.StatusCode)
		}
		_ = response.Body.Close()
		response.Body = part.Body
	}
}

// Once bytes have been sent, a normal return would end a chunked response
// successfully. Abort the HTTP/1 connection or just the affected HTTP/2 stream.
func interruptVideoContent(c *gin.Context) {
	if !c.Writer.Written() {
		c.Header("Content-Length", "")
		c.Header("Content-Type", "")
		return
	}
	if _, abort := httputil.GatewayIngressTransport(c.Request.Context()); abort != nil {
		abort()
	}
}

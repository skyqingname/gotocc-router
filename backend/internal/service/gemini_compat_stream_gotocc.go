package service

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/config"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/apicompat"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type geminiCompatProtocol int

const (
	geminiCompatProtocolMessages geminiCompatProtocol = iota
	geminiCompatProtocolChatCompletions
	geminiCompatProtocolResponses
)

// geminiCompatCommittedNoContentError 标记兼容流已向下游提交 HTTP 200 但未产出任何语义内容即失败，
// 保留原 cause 供 errors.Is 判定，同时匹配 antigravityCompatCommittedNoContentError 触发粘性会话解绑。
type geminiCompatCommittedNoContentError struct {
	cause error
}

// WrapCommittedNoContentError 将错误包装为"已提交 200 但无语义正文"，供 handler 原子释放当前粘性会话。
func WrapCommittedNoContentError(err error) error {
	if err == nil || IsAntigravityCompatCommittedNoContent(err) {
		return err
	}
	return &geminiCompatCommittedNoContentError{cause: err}
}

func (e *geminiCompatCommittedNoContentError) Error() string {
	return e.cause.Error()
}

func (e *geminiCompatCommittedNoContentError) Unwrap() error {
	return e.cause
}

func (e *geminiCompatCommittedNoContentError) As(target any) bool {
	if p, ok := target.(**antigravityCompatCommittedNoContentError); ok {
		*p = &antigravityCompatCommittedNoContentError{msg: e.cause.Error()}
		return true
	}
	return false
}

type geminiCompatScanItem struct {
	line string
	size int
	err  error
}

// geminiCompatStreamReader 为 Gemini 兼容流（Messages / Chat Completions / Responses）提供：
//  1. 首包内容到达前复用请求侧的 UpstreamHeaderWaitObserver 隐式发心跳（不污染 failover 判定）；
//  2. 流开始后按 gateway.stream_keepalive_interval 发空闲心跳；
//  3. 按 gateway.stream_data_interval_timeout 限制首包内容等待与分片间隔超时。
type geminiCompatStreamReader struct {
	syncReader *boundedSSELineReader

	reqCtx             context.Context
	resp               *http.Response
	ch                 chan geminiCompatScanItem
	done               chan struct{}
	queueBudget        *sseQueueBudget
	keepaliveInterval  time.Duration
	dataTimeout        time.Duration
	keepaliveTimer     *time.Timer
	dataTimeoutTimer   *time.Timer
	writeKeepalive     func() bool
	lastWriteAt        time.Time
	endPreContentWait  func()
	preContentWaitOpen bool
	meaningfulOutput   bool
	clientDisconnected bool
	closed             bool
}

func newGeminiCompatStreamReader(
	c *gin.Context,
	resp *http.Response,
	cfg *config.Config,
	writeKeepalive func() bool,
) *geminiCompatStreamReader {
	var keepaliveInterval, dataTimeout time.Duration
	if cfg != nil {
		if cfg.Gateway.StreamKeepaliveInterval > 0 {
			keepaliveInterval = time.Duration(cfg.Gateway.StreamKeepaliveInterval) * time.Second
		}
		if cfg.Gateway.StreamDataIntervalTimeout > 0 {
			dataTimeout = time.Duration(cfg.Gateway.StreamDataIntervalTimeout) * time.Second
		}
	}
	if keepaliveInterval <= 0 && dataTimeout <= 0 {
		return &geminiCompatStreamReader{
			syncReader: newBoundedSSELineReader(resp.Body, cfg),
		}
	}

	reqCtx := context.Background()
	if c != nil && c.Request != nil && c.Request.Context() != nil {
		reqCtx = c.Request.Context()
	}

	r := &geminiCompatStreamReader{
		reqCtx:            reqCtx,
		resp:              resp,
		ch:                make(chan geminiCompatScanItem, 16),
		done:              make(chan struct{}),
		queueBudget:       newSSEQueueBudget(cfg),
		keepaliveInterval: keepaliveInterval,
		dataTimeout:       dataTimeout,
		writeKeepalive:    writeKeepalive,
		lastWriteAt:       time.Now(),
	}
	if keepaliveInterval > 0 {
		if HasUpstreamHeaderWaitObserver(reqCtx) {
			r.endPreContentWait = BeginUpstreamHeaderWait(reqCtx)
			r.preContentWaitOpen = true
		}
		r.keepaliveTimer = time.NewTimer(keepaliveInterval)
	}
	if dataTimeout > 0 {
		r.dataTimeoutTimer = time.NewTimer(dataTimeout)
	}

	bounded := newBoundedSSELineReader(resp.Body, cfg)
	go func() {
		defer close(r.ch)
		for {
			raw, err := bounded.ReadLine()
			size := len(raw)
			line := string(raw)
			if size > 0 && !r.queueBudget.acquire(size, r.done) {
				return
			}
			select {
			case r.ch <- geminiCompatScanItem{line: line, size: size, err: err}:
			case <-r.done:
				return
			}
			if err != nil {
				return
			}
		}
	}()

	return r
}

func resetGeminiCompatTimer(t *time.Timer, d time.Duration) {
	if t == nil || d <= 0 {
		return
	}
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
	t.Reset(d)
}

// StopPreContentWait 在准备向下游写响应头与首包事件前关闭等待期保活窗口，确保与心跳写互斥。
func (r *geminiCompatStreamReader) StopPreContentWait() {
	if r == nil || !r.preContentWaitOpen {
		return
	}
	r.preContentWaitOpen = false
	if r.endPreContentWait != nil {
		r.endPreContentWait()
		r.endPreContentWait = nil
	}
	r.lastWriteAt = time.Now()
	if r.keepaliveTimer != nil {
		resetGeminiCompatTimer(r.keepaliveTimer, r.keepaliveInterval)
	}
}

// MarkMeaningfulOutput 标记已观测到有意义的模型输出，此后分片间隔超时按每次上游数据重置。
func (r *geminiCompatStreamReader) MarkMeaningfulOutput() {
	if r == nil || r.meaningfulOutput {
		return
	}
	r.meaningfulOutput = true
	if r.dataTimeoutTimer != nil {
		resetGeminiCompatTimer(r.dataTimeoutTimer, r.dataTimeout)
	}
}

// RecordWrite 记录最近一次向下游写出，推迟下一次流内空闲心跳。
func (r *geminiCompatStreamReader) RecordWrite() {
	if r == nil {
		return
	}
	r.lastWriteAt = time.Now()
	if r.keepaliveTimer != nil && !r.preContentWaitOpen {
		resetGeminiCompatTimer(r.keepaliveTimer, r.keepaliveInterval)
	}
}

func (r *geminiCompatStreamReader) Close() {
	if r == nil {
		return
	}
	r.StopPreContentWait()
	if r.closed {
		return
	}
	r.closed = true
	if r.done != nil {
		close(r.done)
	}
	if r.keepaliveTimer != nil {
		r.keepaliveTimer.Stop()
	}
	if r.dataTimeoutTimer != nil {
		r.dataTimeoutTimer.Stop()
	}
}

func (r *geminiCompatStreamReader) ReadLineString() (string, error) {
	if r.syncReader != nil {
		return r.syncReader.ReadLineString()
	}

	reqDone := r.reqCtx.Done()
	for {
		var keepaliveCh <-chan time.Time
		if r.keepaliveTimer != nil && !r.preContentWaitOpen && !r.clientDisconnected && r.writeKeepalive != nil {
			keepaliveCh = r.keepaliveTimer.C
		}
		var dataTimeoutCh <-chan time.Time
		if r.dataTimeoutTimer != nil {
			dataTimeoutCh = r.dataTimeoutTimer.C
		}

		select {
		case item, ok := <-r.ch:
			if !ok {
				return "", io.EOF
			}
			r.queueBudget.release(item.size)
			if r.meaningfulOutput && len(item.line) > 0 && r.dataTimeoutTimer != nil {
				resetGeminiCompatTimer(r.dataTimeoutTimer, r.dataTimeout)
			}
			return item.line, item.err

		case <-keepaliveCh:
			if wait := r.keepaliveInterval - time.Since(r.lastWriteAt); wait > 0 {
				r.keepaliveTimer.Reset(wait)
				continue
			}
			if !r.writeKeepalive() {
				r.clientDisconnected = true
				continue
			}
			r.lastWriteAt = time.Now()
			r.keepaliveTimer.Reset(r.keepaliveInterval)

		case <-dataTimeoutCh:
			r.Close()
			if r.resp != nil && r.resp.Body != nil {
				_ = r.resp.Body.Close()
			}
			if !r.meaningfulOutput {
				return "", errors.New("pre-content stream timeout")
			}
			return "", errors.New("stream data interval timeout")

		case <-reqDone:
			select {
			case item, ok := <-r.ch:
				if ok {
					r.queueBudget.release(item.size)
					return item.line, item.err
				}
			default:
			}
			r.Close()
			if r.resp != nil && r.resp.Body != nil {
				_ = r.resp.Body.Close()
			}
			return "", r.reqCtx.Err()
		}
	}
}

func extractGeminiResponseRequestID(resp *http.Response, requestIDHeader string) string {
	if resp == nil {
		return ""
	}
	if requestIDHeader != "" {
		if id := strings.TrimSpace(resp.Header.Get(requestIDHeader)); id != "" {
			return id
		}
	}
	if id := strings.TrimSpace(resp.Header.Get("x-request-id")); id != "" {
		return id
	}
	return strings.TrimSpace(resp.Header.Get("x-goog-request-id"))
}

func geminiStreamWriterCommittedSSE(c *gin.Context) bool {
	if c == nil || c.Writer == nil || !c.Writer.Written() {
		return false
	}
	ct := strings.ToLower(strings.TrimSpace(c.Writer.Header().Get("Content-Type")))
	return strings.Contains(ct, "text/event-stream")
}

func geminiInboundCompatProtocol(c *gin.Context, defaultProtocol geminiCompatProtocol) geminiCompatProtocol {
	if c == nil {
		return defaultProtocol
	}
	p := strings.TrimRight(c.FullPath(), "/")
	if p == "" && c.Request != nil && c.Request.URL != nil {
		p = strings.TrimRight(c.Request.URL.Path, "/")
	}
	switch {
	case strings.HasSuffix(p, "/responses") || strings.Contains(p, "/responses/"):
		return geminiCompatProtocolResponses
	case strings.HasSuffix(p, "/chat/completions"):
		return geminiCompatProtocolChatCompletions
	case strings.HasSuffix(p, "/messages"):
		return geminiCompatProtocolMessages
	default:
		return defaultProtocol
	}
}

func mapGeminiCompatResponsesErrorCode(errType, code string) string {
	if code != "" {
		return code
	}
	switch errType {
	case "rate_limit_error":
		return "rate_limit_exceeded"
	case "invalid_request_error":
		return "invalid_request"
	case "permission_error":
		return "permission_denied"
	case "authentication_error":
		return "authentication_failed"
	case "upstream_error":
		return "upstream_error"
	default:
		return "server_error"
	}
}

// responsesState 是这条流的 Responses 转换状态，没有流状态的调用方传 nil。
func writeGeminiCompatStreamErrorEvent(
	c *gin.Context,
	protocol geminiCompatProtocol,
	model string,
	statusCode int,
	errType string,
	code string,
	message string,
	responsesState *apicompat.AnthropicEventToResponsesState,
) {
	if c == nil || c.Writer == nil {
		return
	}
	MarkOpsStreamError(c, errType, message, statusCode)
	MarkResponseCommitted(c)
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		return
	}

	var frame string
	switch protocol {
	case geminiCompatProtocolResponses:
		respCode := mapGeminiCompatResponsesErrorCode(errType, code)
		// 只发过保活的流自成一个失败响应；已经发过 response.created 的流沿用它的响应 ID、创建时间和下一个序号，
		// 客户端才能用这一帧结束正在接收的那次响应。
		responseID := "resp_" + strings.ReplaceAll(uuid.NewString(), "-", "")
		createdAt := time.Now().Unix()
		sequenceNumber := 0
		if responsesState != nil && responsesState.CreatedSent {
			responseID, createdAt, sequenceNumber = responsesState.ResponseID, responsesState.Created, responsesState.SequenceNumber
			responsesState.SequenceNumber++
		}
		respObj := map[string]any{
			"id":         responseID,
			"object":     "response",
			"created_at": createdAt,
			"status":     "failed",
			"output":     []any{},
			"error": map[string]any{
				"code":    respCode,
				"type":    errType,
				"message": message,
			},
		}
		if strings.TrimSpace(model) != "" {
			respObj["model"] = model
		}
		payload, err := json.Marshal(map[string]any{
			"type":            "response.failed",
			"sequence_number": sequenceNumber,
			"response":        respObj,
		})
		if err != nil {
			return
		}
		frame = "event: response.failed\ndata: " + string(payload) + "\n\n"
	case geminiCompatProtocolChatCompletions:
		errObj := map[string]any{
			"type":    errType,
			"message": message,
		}
		if code != "" {
			errObj["code"] = code
		}
		payload, err := json.Marshal(map[string]any{"error": errObj})
		if err != nil {
			return
		}
		frame = "event: error\ndata: " + string(payload) + "\n\n"
	default:
		frame = buildAnthropicStreamErrorSSE(errType, message)
	}

	if _, err := io.WriteString(c.Writer, frame); err == nil {
		flusher.Flush()
	}
}

func writeGeminiCompatProtocolError(
	c *gin.Context,
	protocol geminiCompatProtocol,
	model string,
	statusCode int,
	errType string,
	code string,
	message string,
) {
	if geminiStreamWriterCommittedSSE(c) {
		writeGeminiCompatStreamErrorEvent(c, protocol, model, statusCode, errType, code, message, nil)
		return
	}
	MarkResponseCommitted(c)
	switch protocol {
	case geminiCompatProtocolResponses:
		c.JSON(statusCode, gin.H{
			"error": gin.H{
				"type":    errType,
				"code":    mapGeminiCompatResponsesErrorCode(errType, code),
				"message": message,
			},
		})
	case geminiCompatProtocolChatCompletions:
		errObj := gin.H{
			"type":    errType,
			"message": message,
		}
		if code != "" {
			errObj["code"] = code
		}
		c.JSON(statusCode, gin.H{"error": errObj})
	default:
		c.JSON(statusCode, gin.H{
			"type":  "error",
			"error": gin.H{"type": errType, "message": message},
		})
	}
}

func geminiSignalErrorBody(sig geminiResponseSignal) []byte {
	if strings.TrimSpace(sig.Detail) != "" {
		return []byte(sig.Detail)
	}
	raw, _ := json.Marshal(map[string]any{
		"error": map[string]any{
			"code":    sig.Status,
			"message": sig.Message,
			"status":  sig.Reason,
		},
	})
	return raw
}

func geminiStreamIncompleteFailoverBody(message string) []byte {
	if strings.TrimSpace(message) == "" {
		return geminiTransportFailoverBody
	}
	raw, err := json.Marshal(map[string]any{
		"error": map[string]any{
			"code":    http.StatusBadGateway,
			"message": message,
			"status":  "INTERNAL",
		},
	})
	if err != nil {
		return geminiTransportFailoverBody
	}
	return raw
}

func (s *GeminiMessagesCompatService) newGeminiCompatStreamEvent(
	account *Account,
	statusCode int,
	requestID string,
	kind string,
	message string,
	detail string,
) OpsUpstreamErrorEvent {
	ev := OpsUpstreamErrorEvent{
		ProxyID:            opsUpstreamProxyID(account),
		ProxyName:          opsUpstreamProxyName(account),
		Platform:           PlatformGemini,
		UpstreamStatusCode: statusCode,
		UpstreamRequestID:  strings.TrimSpace(requestID),
		Kind:               kind,
		Message:            message,
		Detail:             detail,
	}
	if account != nil {
		ev.Platform = account.Platform
		ev.AccountID = account.ID
		ev.AccountName = account.Name
	}
	return ev
}

func (s *GeminiMessagesCompatService) finalizeGeminiCompatStreamResult(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	resp *http.Response,
	requestID string,
	originalModel string,
	protocol geminiCompatProtocol,
	streamRes *geminiStreamResult,
	streamErr error,
	writeMappedError func(statusCode int, body []byte) error,
) (*geminiStreamResult, error) {
	if streamErr == nil {
		if streamRes != nil && streamRes.inbandSignal.Kind != geminiSignalNone {
			s.markGeminiResponseSignal(c, account, streamRes.inbandSignal, true, requestID)
		}
		return streamRes, nil
	}

	if errors.Is(streamErr, bufio.ErrTooLong) {
		if streamRes != nil && streamRes.downstreamCommitted && !streamRes.clientDisconnect && !clientRequestCanceled(c) {
			writeGeminiCompatStreamErrorEvent(
				c,
				protocol,
				originalModel,
				http.StatusBadGateway,
				"response_too_large",
				"response_too_large",
				"Upstream response exceeded the size limit",
				streamRes.responsesState,
			)
			if !streamRes.hasMeaningfulOutput {
				streamErr = WrapCommittedNoContentError(streamErr)
			}
		}
		return streamRes, streamErr
	}

	if isClientCanceledTransportError(ctx, streamErr) ||
		errors.Is(streamErr, context.Canceled) ||
		(errors.Is(streamErr, context.DeadlineExceeded) && errors.Is(ctx.Err(), context.DeadlineExceeded)) {
		return streamRes, streamErr
	}

	var respHeader http.Header
	if resp != nil {
		respHeader = resp.Header
	}

	if streamRes == nil || !streamRes.downstreamCommitted {
		if streamRes != nil && streamRes.inbandSignal.Kind == geminiSignalPromptBlocked {
			sig := streamRes.inbandSignal
			s.markGeminiResponseSignal(c, account, sig, true, requestID)
			msg := sanitizeUpstreamErrorMessage(strings.TrimSpace(sig.Message))
			writeGeminiCompatProtocolError(c, protocol, originalModel, http.StatusBadRequest, "invalid_request_error", sig.Reason, msg)
			return nil, fmt.Errorf("%s", msg)
		}
		if streamRes != nil && streamRes.inbandSignal.Kind == geminiSignalError {
			sig := streamRes.inbandSignal
			evBody := geminiSignalErrorBody(sig)
			s.handleGeminiUpstreamError(ctx, account, sig.Status, respHeader, evBody)
			msg := sanitizeUpstreamErrorMessage(strings.TrimSpace(sig.Message))
			detail := s.upstreamErrorDetail([]byte(sig.Detail))
			isConfig400 := sig.Status == http.StatusBadRequest && isGoogleProjectConfigError(strings.ToLower(msg))
			if isConfig400 || s.shouldFailoverGeminiUpstreamError(sig.Status) {
				setOpsUpstreamError(c, sig.Status, msg, detail)
				appendOpsUpstreamError(c, s.newGeminiCompatStreamEvent(account, sig.Status, requestID, "failover", msg, detail))
				retryable := isConfig400 || (account != nil && account.IsPoolMode() && account.IsPoolModeRetryableStatus(sig.Status))
				return nil, &UpstreamFailoverError{
					StatusCode:             sig.Status,
					ResponseBody:           evBody,
					RetryableOnSameAccount: retryable,
				}
			}
			if writeMappedError != nil {
				return nil, writeMappedError(sig.Status, evBody)
			}
			return nil, streamErr
		}

		msg := sanitizeUpstreamErrorMessage(strings.TrimSpace(streamErr.Error()))
		if msg == "" {
			msg = "Gemini stream ended before completion"
		}
		setOpsUpstreamError(c, http.StatusBadGateway, msg, "")
		appendOpsUpstreamError(c, s.newGeminiCompatStreamEvent(account, http.StatusBadGateway, requestID, "failover", msg, ""))
		return nil, &UpstreamFailoverError{
			StatusCode:             http.StatusBadGateway,
			ResponseBody:           geminiStreamIncompleteFailoverBody(msg),
			RetryableOnSameAccount: account != nil && account.IsPoolMode() && account.IsPoolModeRetryableStatus(http.StatusBadGateway),
		}
	}

	if streamRes.inbandSignal.Kind == geminiSignalError || streamRes.inbandSignal.Kind == geminiSignalPromptBlocked {
		sig := streamRes.inbandSignal
		if sig.Kind == geminiSignalError {
			s.handleGeminiUpstreamError(ctx, account, sig.Status, respHeader, geminiSignalErrorBody(sig))
		}
		s.markGeminiResponseSignal(c, account, sig, true, requestID)
		if !streamRes.clientDisconnect && !clientRequestCanceled(c) {
			writeGeminiCompatStreamErrorEvent(
				c,
				protocol,
				originalModel,
				sig.Status,
				geminiSignalOpsErrorType(sig.Status),
				sig.Reason,
				sanitizeUpstreamErrorMessage(strings.TrimSpace(sig.Message)),
				streamRes.responsesState,
			)
		}
	} else if !streamRes.clientDisconnect && !clientRequestCanceled(c) {
		msg := sanitizeUpstreamErrorMessage(strings.TrimSpace(streamErr.Error()))
		if msg == "" {
			msg = "Gemini stream ended before completion"
		}
		setOpsUpstreamError(c, http.StatusBadGateway, msg, "")
		appendOpsUpstreamError(c, s.newGeminiCompatStreamEvent(account, http.StatusBadGateway, requestID, "stream_failed", msg, ""))
		if !streamRes.hasMeaningfulOutput {
			writeGeminiCompatStreamErrorEvent(
				c,
				protocol,
				originalModel,
				http.StatusBadGateway,
				"upstream_error",
				"upstream_error",
				"Upstream stream ended before producing content",
				streamRes.responsesState,
			)
		}
	}

	if !streamRes.hasMeaningfulOutput && !streamRes.clientDisconnect {
		streamErr = WrapCommittedNoContentError(streamErr)
	}
	return streamRes, streamErr
}

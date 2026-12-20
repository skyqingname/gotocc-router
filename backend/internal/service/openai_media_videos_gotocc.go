package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	mediaVideoBindingTTL = 3700 * time.Second
	mediaVideoBodyLimit  = 64 << 10
	mediaVideoReadLimit  = 36 << 20
)

var (
	mediaVideoIDPattern          = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
	ErrMediaVideoBindingNotFound = errors.New("media video binding not found")
	ErrInvalidMediaVideoRequest  = errors.New("invalid media video request")

	sharedMediaVideoHTTPClient = &http.Client{
		Transport: &http.Transport{
			ForceAttemptHTTP2:   false,
			MaxIdleConns:        64,
			MaxIdleConnsPerHost: 16,
			IdleConnTimeout:     90 * time.Second,
		},
		Timeout:       120 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
)

// MediaVideoBinding is the key/account ownership recorded for a MuxSense session.
type MediaVideoBinding struct {
	APIKeyID  int64 `json:"api_key_id"`
	UserID    int64 `json:"user_id"`
	TeamID    int64 `json:"team_id"`
	GroupID   int64 `json:"group_id"`
	AccountID int64 `json:"account_id"`
}

type MediaVideoBindingCache interface {
	SetMediaVideoBinding(context.Context, string, MediaVideoBinding, time.Duration) error
	GetMediaVideoBinding(context.Context, string) (MediaVideoBinding, error)
}

func ValidMediaVideoIDForHandler(videoID string) bool {
	return mediaVideoIDPattern.MatchString(strings.TrimSpace(videoID))
}

func validMediaVideoID(videoID string) bool { return ValidMediaVideoIDForHandler(videoID) }

func mediaVideoBaseURL(account *Account) (string, error) {
	if account == nil || !account.MediaVideoUnderstandingEnabled() {
		return "", errors.New("media video account unavailable")
	}
	base := strings.TrimRight(strings.TrimSpace(account.GetCredential("base_url")), "/")
	if base == "" {
		base = strings.TrimRight(account.GetOpenAIBaseURL(), "/")
	}
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("invalid media video account base URL")
	}
	if !strings.HasSuffix(strings.TrimRight(u.Path, "/"), "/v1") {
		u.Path = strings.TrimRight(u.Path, "/") + "/v1"
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func isUsableMediaVideoAccount(account *Account) bool {
	return account != nil &&
		account.IsActive() &&
		account.IsSchedulable() &&
		account.IsOpenAIApiKey() &&
		account.MediaVideoUnderstandingEnabled()
}

func (s *OpenAIGatewayService) mediaVideoAccount(ctx context.Context, groupID *int64, accountID int64, requestedModel string) (*Account, error) {
	if accountID > 0 {
		account, err := s.accountRepo.GetByID(ctx, accountID)
		if err != nil || !isUsableMediaVideoAccount(account) {
			return nil, ErrNoAvailableAccounts
		}
		if groupID != nil && *groupID > 0 && !accountBelongsToGroup(account, *groupID) {
			return nil, ErrNoAvailableAccounts
		}
		return account, nil
	}
	if groupID == nil || *groupID <= 0 {
		return nil, ErrNoAvailableAccounts
	}

	accounts, err := s.listSchedulableAccounts(ctx, groupID, PlatformOpenAI)
	if err != nil {
		return nil, err
	}
	fresh, freshErr := s.accountRepo.ListSchedulableByGroupIDAndPlatform(ctx, *groupID, PlatformOpenAI)
	if freshErr == nil {
		seen := make(map[int64]struct{}, len(accounts))
		for i := range accounts {
			seen[accounts[i].ID] = struct{}{}
		}
		for i := range fresh {
			if _, exists := seen[fresh[i].ID]; !exists {
				accounts = append(accounts, fresh[i])
			}
		}
	}

	candidates := make([]Account, 0, len(accounts))
	for i := range accounts {
		if isUsableMediaVideoAccount(&accounts[i]) {
			candidates = append(candidates, accounts[i])
		}
	}
	if len(candidates) == 0 {
		return nil, ErrNoAvailableAccounts
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].Priority != candidates[j].Priority {
			return candidates[i].Priority < candidates[j].Priority
		}
		return candidates[i].ID < candidates[j].ID
	})
	if model := strings.TrimSpace(requestedModel); model != "" {
		for i := range candidates {
			if candidates[i].IsModelSupported(model) {
				selected := candidates[i]
				return &selected, nil
			}
		}
	}
	selected := candidates[0]
	return &selected, nil
}

func accountBelongsToGroup(account *Account, groupID int64) bool {
	if account == nil || groupID <= 0 {
		return false
	}
	for _, id := range account.GroupIDs {
		if id == groupID {
			return true
		}
	}
	for _, group := range account.Groups {
		if group != nil && group.ID == groupID {
			return true
		}
	}
	return false
}

func (s *OpenAIGatewayService) forwardMediaVideo(ctx context.Context, account *Account, endpoint string, body []byte, maxResponse int64) (int, string, []byte, error) {
	base, err := mediaVideoBaseURL(account)
	if err != nil {
		return 0, "", nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, "", nil, err
	}
	req.Header.Set("Authorization", "Bearer "+account.GetCredential("api_key"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := sharedMediaVideoHTTPClient.Do(req)
	if err != nil {
		return 0, "", nil, err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return 0, "", nil, err
	}
	if int64(len(payload)) > maxResponse {
		return 0, "", nil, errors.New("media video response exceeds limit")
	}
	return resp.StatusCode, resp.Header.Get("Content-Type"), payload, nil
}

func parseMediaVideoJSONObject(body []byte) (map[string]any, error) {
	var obj map[string]any
	if err := json.Unmarshal(body, &obj); err != nil || obj == nil {
		return nil, ErrInvalidMediaVideoRequest
	}
	return obj, nil
}

func (s *OpenAIGatewayService) CreateMediaVideo(ctx context.Context, groupID *int64, binding MediaVideoBinding, body []byte) (int, string, []byte, error) {
	obj, err := parseMediaVideoJSONObject(body)
	if err != nil {
		return http.StatusBadRequest, "application/json", nil, ErrInvalidMediaVideoRequest
	}
	model, _ := obj["model"].(string)
	model = strings.TrimSpace(model)
	forwardBody := body
	if model == "" {
		model = "gpt-6.3-astra"
		obj["model"] = model
		encoded, encErr := json.Marshal(obj)
		if encErr != nil {
			return http.StatusBadRequest, "application/json", nil, ErrInvalidMediaVideoRequest
		}
		forwardBody = encoded
	}
	account, err := s.mediaVideoAccount(ctx, groupID, 0, model)
	if err != nil {
		return http.StatusServiceUnavailable, "application/json", nil, err
	}
	status, contentType, payload, err := s.forwardMediaVideo(ctx, account, "/media/videos", forwardBody, mediaVideoBodyLimit)
	if err != nil {
		return http.StatusBadGateway, "application/json", nil, err
	}
	if status >= 200 && status < 300 {
		var response struct {
			VideoID string `json:"video_id"`
		}
		if json.Unmarshal(payload, &response) == nil && validMediaVideoID(response.VideoID) {
			binding.AccountID, binding.GroupID = account.ID, derefGroupID(groupID)
			cache, ok := s.cache.(MediaVideoBindingCache)
			if !ok {
				return http.StatusServiceUnavailable, "application/json", nil, errors.New("media video binding cache unavailable")
			}
			if err := cache.SetMediaVideoBinding(ctx, response.VideoID, binding, mediaVideoBindingTTL); err != nil {
				return http.StatusBadGateway, "application/json", nil, err
			}
		}
	}
	return status, contentType, payload, nil
}

func (s *OpenAIGatewayService) ContinueMediaVideo(ctx context.Context, videoID string, callerAPIKeyID int64, action string, body []byte) (int, string, []byte, error) {
	if !validMediaVideoID(videoID) || (action != "complete" && action != "read") {
		return http.StatusNotFound, "application/json", nil, ErrMediaVideoBindingNotFound
	}
	if _, err := parseMediaVideoJSONObject(body); err != nil {
		return http.StatusBadRequest, "application/json", nil, ErrInvalidMediaVideoRequest
	}
	cache, ok := s.cache.(MediaVideoBindingCache)
	if !ok {
		return http.StatusServiceUnavailable, "application/json", nil, errors.New("media video binding cache unavailable")
	}
	binding, err := cache.GetMediaVideoBinding(ctx, videoID)
	if err != nil || binding.APIKeyID != callerAPIKeyID {
		return http.StatusNotFound, "application/json", nil, ErrMediaVideoBindingNotFound
	}
	var boundGroup *int64
	if binding.GroupID > 0 {
		gid := binding.GroupID
		boundGroup = &gid
	}
	account, err := s.mediaVideoAccount(ctx, boundGroup, binding.AccountID, "")
	if err != nil {
		return http.StatusNotFound, "application/json", nil, ErrMediaVideoBindingNotFound
	}
	limit := int64(mediaVideoBodyLimit)
	if action == "read" {
		limit = mediaVideoReadLimit
	}
	return s.forwardMediaVideo(ctx, account, fmt.Sprintf("/media/videos/%s/%s", videoID, action), body, limit)
}

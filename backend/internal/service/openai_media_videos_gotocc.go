package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	mediaVideoBindingTTL = 3700 * time.Second
	mediaVideoBodyLimit  = 64 << 10
	mediaVideoReadLimit  = 36 << 20
)

var mediaVideoIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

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

var ErrMediaVideoBindingNotFound = errors.New("media video binding not found")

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
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", errors.New("invalid media video account base URL")
	}
	if !strings.HasSuffix(strings.TrimRight(u.Path, "/"), "/v1") {
		u.Path = strings.TrimRight(u.Path, "/") + "/v1"
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func mediaVideoHTTPClient() *http.Client {
	return &http.Client{Transport: &http.Transport{ForceAttemptHTTP2: false}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (s *OpenAIGatewayService) mediaVideoAccount(ctx context.Context, groupID *int64, accountID int64) (*Account, error) {
	if accountID > 0 {
		account, err := s.accountRepo.GetByID(ctx, accountID)
		if err != nil || account == nil || !account.IsActive() || !account.Schedulable || !account.MediaVideoUnderstandingEnabled() || !account.IsOpenAIApiKey() {
			return nil, ErrNoAvailableAccounts
		}
		if groupID != nil && !accountBelongsToGroup(account, *groupID) {
			return nil, ErrNoAvailableAccounts
		}
		return account, nil
	}
	accounts, err := s.listSchedulableAccounts(ctx, groupID, PlatformOpenAI)
	if err != nil {
		return nil, err
	}
	if groupID != nil {
		fresh, freshErr := s.accountRepo.ListSchedulableByGroupIDAndPlatform(ctx, *groupID, PlatformOpenAI)
		if freshErr != nil {
			return nil, freshErr
		}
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
	all, allErr := s.accountRepo.ListSchedulableByPlatform(ctx, PlatformOpenAI)
	if allErr == nil {
		seen := make(map[int64]struct{}, len(accounts))
		for i := range accounts {
			seen[accounts[i].ID] = struct{}{}
		}
		for i := range all {
			if _, exists := seen[all[i].ID]; !exists {
				accounts = append(accounts, all[i])
			}
		}
	}
	for i := range accounts {
		if accounts[i].MediaVideoUnderstandingEnabled() && accounts[i].IsActive() && accounts[i].IsOpenAIApiKey() {
			return &accounts[i], nil
		}
	}
	marked, markedErr := s.accountRepo.FindByExtraField(ctx, accountExtraMediaVideoUnderstanding, true)
	if markedErr == nil {
		for i := range marked {
			if marked[i].MediaVideoUnderstandingEnabled() && marked[i].IsActive() && marked[i].IsOpenAIApiKey() && (groupID == nil || accountBelongsToGroup(&marked[i], *groupID)) {
				return &marked[i], nil
			}
		}
	}
	return nil, ErrNoAvailableAccounts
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
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+endpoint, strings.NewReader(string(body)))
	if err != nil {
		return 0, "", nil, err
	}
	req.Header.Set("Authorization", "Bearer "+account.GetCredential("api_key"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := mediaVideoHTTPClient().Do(req)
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

func (s *OpenAIGatewayService) CreateMediaVideo(ctx context.Context, groupID *int64, binding MediaVideoBinding, body []byte) (int, string, []byte, error) {
	var input struct {
		Model string `json:"model"`
	}
	if err := json.Unmarshal(body, &input); err != nil {
		return 400, "application/json", nil, err
	}
	if strings.TrimSpace(input.Model) == "" {
		input.Model = "gpt-6.3-astra"
	}
	account, err := s.mediaVideoAccount(ctx, groupID, 0)
	if err != nil {
		return http.StatusServiceUnavailable, "application/json", nil, err
	}
	status, contentType, payload, err := s.forwardMediaVideo(ctx, account, "/media/videos", body, mediaVideoBodyLimit)
	if err != nil {
		return 502, "application/json", nil, err
	}
	if status >= 200 && status < 300 {
		var response struct {
			VideoID string `json:"video_id"`
		}
		if json.Unmarshal(payload, &response) == nil && validMediaVideoID(response.VideoID) {
			binding.AccountID, binding.GroupID = account.ID, derefGroupID(groupID)
			cache, ok := s.cache.(MediaVideoBindingCache)
			if !ok {
				return 503, "application/json", nil, errors.New("media video binding cache unavailable")
			}
			if err := cache.SetMediaVideoBinding(ctx, response.VideoID, binding, mediaVideoBindingTTL); err != nil {
				return 502, "application/json", nil, err
			}
		}
	}
	return status, contentType, payload, nil
}

func (s *OpenAIGatewayService) ContinueMediaVideo(ctx context.Context, videoID string, callerAPIKeyID int64, action string, body []byte) (int, string, []byte, error) {
	if !validMediaVideoID(videoID) {
		return 404, "application/json", nil, ErrMediaVideoBindingNotFound
	}
	cache, ok := s.cache.(MediaVideoBindingCache)
	if !ok {
		return 503, "application/json", nil, errors.New("media video binding cache unavailable")
	}
	binding, err := cache.GetMediaVideoBinding(ctx, videoID)
	if err != nil || binding.APIKeyID != callerAPIKeyID {
		return 404, "application/json", nil, ErrMediaVideoBindingNotFound
	}
	account, err := s.mediaVideoAccount(ctx, nil, binding.AccountID)
	if err != nil {
		return 404, "application/json", nil, ErrMediaVideoBindingNotFound
	}
	if action != "complete" && action != "read" {
		return 404, "application/json", nil, ErrMediaVideoBindingNotFound
	}
	return s.forwardMediaVideo(ctx, account, fmt.Sprintf("/media/videos/%s/%s", videoID, action), body, mediaVideoReadLimit)
}

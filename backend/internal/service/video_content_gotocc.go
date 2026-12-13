package service

import (
	"errors"
	"strconv"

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

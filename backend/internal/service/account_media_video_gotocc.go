package service

import (
	"maps"

	infraerrors "github.com/LuckyKuang/sub2api-plus/internal/pkg/errors"
)

const accountExtraMediaVideoUnderstanding = "media_video_understanding"

// MediaVideoUnderstandingEnabled gates the MuxSense media API to OpenAI API-key accounts.
func (a *Account) MediaVideoUnderstandingEnabled() bool {
	if a == nil || a.Platform != PlatformOpenAI || a.Type != AccountTypeAPIKey {
		return false
	}
	enabled, _ := a.Extra[accountExtraMediaVideoUnderstanding].(bool)
	return enabled
}

func validateMediaVideoUnderstandingExtra(extra map[string]any) error {
	if value, exists := extra[accountExtraMediaVideoUnderstanding]; exists {
		if _, ok := value.(bool); !ok {
			return infraerrors.BadRequest("MEDIA_VIDEO_UNDERSTANDING_INVALID", "media_video_understanding must be a boolean")
		}
	}
	return nil
}

// normalizeAccountCapabilityExtras preserves existing capability flags on partial edits.
func normalizeAccountCapabilityExtras(platform, accountType string, extra, current map[string]any) (map[string]any, error) {
	normalized, err := normalizeImageEditsMultipartExtra(platform, accountType, extra, current)
	if err != nil {
		return nil, err
	}
	if err := validateMediaVideoUnderstandingExtra(normalized); err != nil {
		return nil, err
	}
	if platform != PlatformOpenAI || accountType != AccountTypeAPIKey {
		return normalized, nil
	}
	out := maps.Clone(normalized)
	if out == nil {
		out = make(map[string]any)
	}
	if _, provided := out[accountExtraMediaVideoUnderstanding]; !provided {
		enabled, _ := current[accountExtraMediaVideoUnderstanding].(bool)
		out[accountExtraMediaVideoUnderstanding] = enabled
	}
	return out, nil
}

func validateAccountCapabilityExtras(extra map[string]any) error {
	if err := validateImageEditsMultipartExtra(extra); err != nil {
		return err
	}
	return validateMediaVideoUnderstandingExtra(extra)
}

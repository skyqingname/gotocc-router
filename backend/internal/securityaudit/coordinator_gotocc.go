package securityaudit

import (
	"context"

	"github.com/LuckyKuang/sub2api-plus/internal/service"
)

// NewContentAuditCoordinator wires GoToCC's unified content audit: every
// ingress request crosses Content Moderation only, and Prompt Audit no longer
// joins the request path. Its admin data and history remain readable.
func NewContentAuditCoordinator(legacy LegacyEngine) *Coordinator {
	return &Coordinator{legacy: observeOffPathEngine{adapter: legacy.(*LegacyModerationAdapter)}}
}

// observeOffPathEngine keeps a record-only moderation check off the request
// path. Such a check allows every request, so the request proceeds at once
// while content extraction runs on its own copy of the body.
type observeOffPathEngine struct {
	adapter *LegacyModerationAdapter
}

func (e observeOffPathEngine) Check(ctx context.Context, req Request) (*LegacyDecision, error) {
	if !e.adapter.service.ObserveOnly(ctx, req.GroupID, req.Model) {
		return e.adapter.Check(ctx, req)
	}
	retained := req.Clone()
	go func() { _, _ = e.adapter.Check(context.WithoutCancel(ctx), retained) }()
	return &LegacyDecision{
		Allowed: true, ErrorCode: service.ContentModerationErrorCodePolicy, Action: service.ContentModerationActionAllow,
	}, nil
}

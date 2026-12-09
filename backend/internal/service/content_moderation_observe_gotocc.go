package service

import "context"

// ObserveOnly reports whether Check would read this request's content only to
// record it: the request is in audit scope, and observe mode with neither the
// hash pre-check nor session blocking allows every request whatever it holds.
func (s *ContentModerationService) ObserveOnly(ctx context.Context, groupID *int64, model string) bool {
	snapshot, err := s.loadRuntimeSnapshot(ctx)
	if err != nil {
		return false
	}
	cfg := snapshot.config
	return snapshot.riskControlEnabled && cfg.Enabled && cfg.Mode == ContentModerationModeObserve &&
		!cfg.PreHashCheckEnabled && !cfg.SessionBlockEnabled &&
		cfg.includesGroup(groupID) && cfg.includesModel(model)
}

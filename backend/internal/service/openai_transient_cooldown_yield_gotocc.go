package service

import (
	"context"
	"log/slog"
	"time"
)

// The account+model cooldown after consecutive upstream failures exists to send
// requests to a healthier account. It steers; it does not refuse. When it is
// the only thing between a request and every account of its group, it ends.

// liftOpenAIModelTransientCooldowns ends the cooldown of the group's accounts
// for the requested model and reports whether any account was cooling down.
// Accounts this request already tried stay excluded by the caller.
func (s *OpenAIGatewayService) liftOpenAIModelTransientCooldowns(ctx context.Context, req OpenAIAccountScheduleRequest) bool {
	accounts, err := s.listSchedulableAccounts(ctx, req.GroupID, req.Platform)
	if err != nil {
		return false
	}
	state := s.getOpenAIAccountModelTransientState()
	lifted := false
	for i := range accounts {
		account := &accounts[i]
		if _, tried := req.ExcludedIDs[account.ID]; tried || !s.isOpenAIAccountModelRuntimeBlocked(account, req.RequestedModel) {
			continue
		}
		model := openAIAccountModelTransientModel(canonicalOpenAIAccountSchedulingModel(account, req.RequestedModel))
		state.lift(account.ID, model, runtimeRecoveryGeneration(account))
		slog.Warn("openai_model_transient_cooldown_lifted", "account_id", account.ID, "model", model, "reason", "no_other_account")
		lifted = true
	}
	return lifted
}

// lift ends a cooldown and keeps the failure streak: the next failure cools the
// account down again, the next success clears the streak.
func (s *openAIAccountModelTransientState) lift(accountID int64, model, recoveryGeneration string) {
	key, _ := openAIAccountModelTransientKey(accountID, model, recoveryGeneration)
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entries[key]
	entry.blockUntil = time.Time{}
	s.entries[key] = entry
}

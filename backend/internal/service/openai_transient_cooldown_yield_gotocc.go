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
// for the requested model and reports whether any of them is in a failure
// streak for it, so selection runs once more. Accounts this request already
// tried stay excluded by the caller.
func (s *OpenAIGatewayService) liftOpenAIModelTransientCooldowns(ctx context.Context, req OpenAIAccountScheduleRequest) bool {
	accounts, err := s.listSchedulableAccounts(ctx, req.GroupID, req.Platform)
	if err != nil {
		return false
	}
	lifted := false
	for i := range accounts {
		if _, tried := req.ExcludedIDs[accounts[i].ID]; !tried {
			lifted = s.liftOpenAIModelTransientCooldown(&accounts[i], req.RequestedModel, "no_other_account") || lifted
		}
	}
	return lifted
}

// liftOpenAIModelTransientCooldown ends the account's cooldown for the model and
// reports whether the account is in a failure streak for it: cooling down now,
// or lifted moments ago by a concurrent request that met the same empty group.
func (s *OpenAIGatewayService) liftOpenAIModelTransientCooldown(account *Account, requestedModel, reason string) bool {
	model := openAIAccountModelTransientModel(canonicalOpenAIAccountSchedulingModel(account, requestedModel))
	cooling, streak := s.getOpenAIAccountModelTransientState().lift(account.ID, model, runtimeRecoveryGeneration(account), time.Now())
	if cooling {
		slog.Warn("openai_model_transient_cooldown_lifted", "account_id", account.ID, "model", model, "reason", reason)
	}
	return streak
}

// lift ends a cooldown and keeps the failure streak: the next failure cools the
// account down again, the next success clears the streak.
func (s *openAIAccountModelTransientState) lift(accountID int64, model, recoveryGeneration string, now time.Time) (cooling, streak bool) {
	key, ok := openAIAccountModelTransientKey(accountID, model, recoveryGeneration)
	if !ok {
		return false, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, found := s.entries[key]
	if !found || entry.failureStreak == 0 {
		return false, false
	}
	cooling = entry.blockUntil.After(now)
	entry.blockUntil = time.Time{}
	s.entries[key] = entry
	return cooling, true
}

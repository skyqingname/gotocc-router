package service

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"
)

// qualityRunnerTick 调度器扫描间隔。
const qualityRunnerTick = 30 * time.Second

// QualityInspectionRunner 定时巡检调度与单轮执行。
//
// 单 goroutine 扫描 + 计划级 inFlight 去重：巡检是"整轮"语义，不需要 per-plan
// ticker 的精度，30 秒扫描足以覆盖最小 30 分钟的间隔。
type QualityInspectionRunner struct {
	repo      QualityInspectionRepository
	plans     *QualityInspectionPlanService
	probe     QualityProber
	artifacts QualityArtifactWriter
	settings  QualitySettingsSource

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu       sync.Mutex
	inFlight map[int64]bool
	started  bool
}

func NewQualityInspectionRunner(repo QualityInspectionRepository, plans *QualityInspectionPlanService,
	probe QualityProber, artifacts QualityArtifactWriter, settings QualitySettingsSource) *QualityInspectionRunner {
	return &QualityInspectionRunner{
		repo: repo, plans: plans, probe: probe,
		artifacts: artifacts, settings: settings,
		inFlight: make(map[int64]bool),
	}
}

// Start 启动调度循环。总开关关闭时循环仍在，但每轮直接返回，不产生任何请求。
func (r *QualityInspectionRunner) Start(ctx context.Context) {
	r.mu.Lock()
	if r.started {
		r.mu.Unlock()
		return
	}
	r.started = true
	r.ctx, r.cancel = context.WithCancel(ctx)
	r.mu.Unlock()

	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		ticker := time.NewTicker(qualityRunnerTick)
		defer ticker.Stop()
		for {
			select {
			case <-r.ctx.Done():
				return
			case <-ticker.C:
				r.tick(r.ctx)
			}
		}
	}()
}

// Stop 优雅停止调度循环。
func (r *QualityInspectionRunner) Stop() {
	r.mu.Lock()
	cancel := r.cancel
	r.started = false
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	r.wg.Wait()
}

func (r *QualityInspectionRunner) enabled(ctx context.Context) bool {
	if r.settings == nil {
		return false
	}
	return r.settings.ModelQualityInspectionEnabled(ctx)
}

// validateRun 在入队与真正执行前读取当前约束，避免已保存计划绕过后续设置变更。
func (r *QualityInspectionRunner) validateRun(ctx context.Context, plan *QualityPlan) error {
	if plan.AccountID <= 0 {
		return qualityInvalid("请先编辑旧计划，指定巡检账号")
	}
	if !plan.Enabled {
		return qualityInvalid("计划未启用，不能运行")
	}
	if !r.enabled(ctx) {
		return ErrQualityInspectionDisabled
	}
	settings, err := r.settings.GetAllSettings(ctx)
	if err != nil {
		return err
	}
	if settings == nil {
		return errors.New("巡检运行设置不可用")
	}
	if !settings.ModelQualityInspectionEnabled {
		return ErrQualityInspectionDisabled
	}
	limit := settings.QualityInspectionMaxRequestsPerRound
	if limit <= 0 {
		limit = 30
	}
	if err := r.plans.validateRequestBudget(plan, limit); err != nil {
		return err
	}
	if hasDrawing(plan.Questions) && (r.artifacts == nil || !r.artifacts.Available()) {
		return ErrQualityStorageUnavailable
	}
	return nil
}

func (r *QualityInspectionRunner) tick(ctx context.Context) {
	if !r.enabled(ctx) {
		return
	}
	plans, err := r.repo.ListSchedulablePlans(ctx)
	if err != nil {
		slog.Warn("quality_inspection.list_plans_failed", "error", err)
		return
	}
	now := time.Now()
	for _, plan := range plans {
		if r.paused(plan, now) {
			continue
		}
		if err := r.validateRun(ctx, plan); err != nil {
			slog.Warn("quality_inspection.run_rejected", "plan_id", plan.ID, "error", err)
			continue
		}
		slot := now.Unix() / int64(qualityMaxInt(plan.IntervalMinutes, 1)*60)
		run := &QualityRun{
			AccountID: plan.AccountID, PlanID: plan.ID, PlanRevision: plan.Revision, Trigger: QualityTriggerTimer,
			Slot: slot, Status: QualityRunQueued, Model: plan.Model, Effort: plan.Effort,
		}
		created, createErr := r.repo.CreateRun(ctx, run)
		if createErr != nil {
			// 唯一键冲突表示该时间槽已排队或已执行，属于正常去重。
			continue
		}
		go r.execute(created.ID)
	}
}

// manualTimeSlot 为手动运行生成时间槽，避免与定时槽冲突。
func manualTimeSlot(now time.Time) int64 { return now.UnixNano() / int64(time.Millisecond) }

// RunManual 创建并异步执行一轮手动巡检。
func (r *QualityInspectionRunner) RunManual(ctx context.Context, planID int64, revision ...int64) (*QualityRun, error) {
	plan, err := r.repo.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	if err := r.validateRun(ctx, plan); err != nil {
		return nil, err
	}
	if len(revision) > 0 && revision[0] != plan.Revision {
		return nil, ErrQualityPlanConflict
	}
	run := &QualityRun{
		AccountID: plan.AccountID, PlanID: plan.ID, PlanRevision: plan.Revision, Trigger: QualityTriggerManual,
		Slot: manualTimeSlot(time.Now()), Status: QualityRunQueued,
		Model: plan.Model, Effort: plan.Effort,
	}
	created, err := r.repo.CreateRun(ctx, run)
	if err != nil {
		return nil, err
	}
	go r.execute(created.ID)
	return created, nil
}

// StopRun 将排队中的轮次标记为取消；运行中的轮次不再发起新请求。
func (r *QualityInspectionRunner) StopRun(ctx context.Context, runID int64) (*QualityRun, error) {
	run, err := r.repo.GetRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	if run.Status == QualityRunQueued || run.Status == QualityRunRunning {
		run.Status = QualityRunCancelled
		finished := time.Now()
		run.FinishedAt = &finished
		run.Message = "已取消；已发出的请求会自然结束"
		if err := r.repo.UpdateRun(ctx, run); err != nil {
			return nil, err
		}
		return r.repo.GetRun(ctx, runID)
	}
	return run, nil
}

func (r *QualityInspectionRunner) execute(runID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	run, err := r.repo.GetRun(ctx, runID)
	if err != nil || run == nil {
		return
	}
	if run.Status != QualityRunQueued {
		return
	}
	r.mu.Lock()
	if r.inFlight[run.PlanID] {
		r.mu.Unlock()
		// 上一轮仍在执行：把本次排队标记为取消，避免长期挂在 queued。
		r.finish(ctx, run, QualityRunCancelled, "上一轮仍在运行，本次未执行", nil)
		return
	}
	r.inFlight[run.PlanID] = true
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		delete(r.inFlight, run.PlanID)
		r.mu.Unlock()
	}()

	plan, err := r.repo.GetPlan(ctx, run.PlanID)
	if err != nil || plan == nil {
		r.finish(ctx, run, QualityRunFailed, "计划不存在", nil)
		return
	}
	if err := r.validateRun(ctx, plan); err != nil {
		r.finish(ctx, run, QualityRunWithError, err.Error(), nil)
		return
	}

	if plan.Revision != run.PlanRevision || plan.AccountID != run.AccountID || (run.Trigger == QualityTriggerTimer && !plan.ScheduleEnabled) {
		r.finish(ctx, run, QualityRunCancelled, "计划已更改，请重新确认后运行", nil)
		return
	}
	started := time.Now()
	run.Status = QualityRunRunning
	run.StartedAt = &started
	if err := r.repo.UpdateRun(ctx, run); err != nil {
		return
	}

	account, err := r.plans.accounts.GetByID(ctx, run.AccountID)
	if err != nil || account == nil || account.ID != run.AccountID || !qualityAccountAvailable(account, plan.Platform, time.Now()) || !account.IsModelSupported(run.Model) {
		r.finish(ctx, run, QualityRunWithError, "指定账号不可用或不支持该模型，本轮未发送请求", nil)
		r.prune(ctx, plan)
		return
	}
	run.ResolvedPlatform = account.Platform
	run.ResolvedUpstreamModel = account.GetMappedModel(run.Model)
	run.ResolvedEndpoint = plan.Endpoint
	run.ResolvedSource = "account"
	counts := make(map[string]int)
	statuses := make([]string, 0, 8)
	requestCount := 0
	message := ""

questions:
	for _, question := range plan.Questions {
		if !question.Enabled {
			continue
		}
		for round := 0; round < qualityMaxInt(question.Rounds, 1); round++ {
			current, getErr := r.repo.GetRun(ctx, run.ID)
			if getErr != nil {
				run.RequestCount = requestCount
				r.finish(ctx, run, QualityRunWithError, "无法读取运行状态，本轮已停止", nil)
				return
			}
			if current.Status == QualityRunCancelled {
				run.Status = QualityRunCancelled
				run.RequestCount = requestCount
				r.finish(ctx, run, QualityRunCancelled, "已取消", nil)
				return
			}
			prompt := BuildQualityPrompt(question)
			outcome, probeErr := r.probe.Run(ctx, run.AccountID, run.Model, prompt)
			requestCount++
			result := &QualityResult{
				RunID: run.ID, PlanID: plan.ID, AccountID: account.ID,
				QuestionID: question.ID, QuestionTitle: question.Title, Prompt: prompt, Kind: question.Kind,
				Expected: question.Expected, BankVersion: question.Version,
				CreatedAt: time.Now(), FirstTokenMs: outcome.FirstTokenMs, DurationMs: outcome.DurationMs,
			}
			switch {
			case probeErr != nil:
				result.Status = QualityStatusError
				result.FailureClass = QualityFailureLocal
				result.ErrorCode = "PROBE_UNAVAILABLE"
				result.Response = probeErr.Error()
			case outcome.Status == QualityStatusError || outcome.Status == QualityStatusQuota:
				result.Status = outcome.Status
				result.FailureClass = outcome.FailureClass
				result.ErrorCode = outcome.ErrorCode
				result.Response = truncateQualityText(outcome.Text, 12000)
			default:
				status, answer := GradeQualityQuestion(question, outcome.Text)
				result.Status = status
				result.Answer = answer
				result.Response = truncateQualityText(outcome.Text, 100000)
			}

			stored, insertErr := r.repo.InsertResult(ctx, result)
			if insertErr != nil {
				slog.Warn("quality_inspection.insert_result_failed", "error", insertErr)
				run.RequestCount = requestCount
				r.finish(ctx, run, QualityRunWithError, "本轮结果保存失败", nil)
				return
			}
			if stored != nil && result.Kind == QualityKindDrawing && result.Status == QualityStatusPass {
				r.saveArtifact(ctx, plan, run, stored)
			}
			counts[result.Status]++
			statuses = append(statuses, result.Status)
			if result.Status == QualityStatusQuota {
				message = "指定账号限流或额度不足，本轮已停止"
				break questions
			}
		}
	}

	verdict := AggregateQualityVerdict(statuses)
	stats := make(map[string]any, len(counts)+2)
	for key, value := range counts {
		stats[key] = value
	}
	stats["verdict"] = verdict
	stats["accounts"] = 1

	run.RequestCount = requestCount
	r.finish(ctx, run, QualityRunCompleted, message, stats)
	r.prune(ctx, plan)
}

func (r *QualityInspectionRunner) saveArtifact(ctx context.Context, plan *QualityPlan, run *QualityRun, result *QualityResult) {
	if r.artifacts == nil || !r.artifacts.Available() {
		return
	}
	key, size, truncated, err := r.artifacts.Save(ctx, plan.ID, run.ID, result.ID, result.Response)
	if err != nil {
		slog.Warn("quality_inspection.artifact_save_failed", "error", err, "result_id", result.ID)
		return
	}
	if err := r.repo.UpdateResultArtifact(ctx, result.ID, key, size, truncated); err != nil {
		slog.Warn("quality_inspection.artifact_key_update_failed", "error", err, "result_id", result.ID)
	}
}

func (r *QualityInspectionRunner) finish(ctx context.Context, run *QualityRun, status, message string, stats map[string]any) {
	if ctx.Err() != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
	}
	finished := time.Now()
	run.Status = status
	run.FinishedAt = &finished
	if message != "" {
		run.Message = message
	}
	if stats != nil {
		run.Stats = stats
	}
	if err := r.repo.UpdateRun(ctx, run); err != nil {
		slog.Warn("quality_inspection.update_run_failed", "error", err, "run_id", run.ID)
	}
}

func qualityAccountAvailable(account *Account, platform string, now time.Time) bool {
	return (platform == "" || account.Platform == platform) && account.Status == StatusActive && account.Schedulable &&
		(account.ExpiresAt == nil || account.ExpiresAt.After(now)) && !futureTime(account.RateLimitResetAt, now) &&
		!futureTime(account.OverloadUntil, now) && !futureTime(account.TempUnschedulableUntil, now)
}

func FilterQualityAccounts(all []Account, platform string, now time.Time, limit int) []Account {
	out := make([]Account, 0, len(all))
	for _, account := range all {
		if !qualityAccountAvailable(&account, platform, now) {
			continue
		}
		out = append(out, account)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

func futureTime(value *time.Time, now time.Time) bool { return value != nil && value.After(now) }

// paused 判断是否处于夜间暂停窗口。
func (r *QualityInspectionRunner) paused(plan *QualityPlan, now time.Time) bool {
	location, err := time.LoadLocation(plan.Timezone)
	if err != nil {
		location = time.UTC
	}
	local := now.In(location)
	start := parseClockMinutes(plan.PauseStart)
	end := parseClockMinutes(plan.PauseEnd)
	if start < 0 || end < 0 || start == end {
		return false
	}
	minute := local.Hour()*60 + local.Minute()
	if start < end {
		return minute >= start && minute < end
	}
	return minute >= start || minute < end
}

func parseClockMinutes(value string) int {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) != 2 || len(parts[0]) != 2 || len(parts[1]) != 2 {
		return -1
	}
	hour, hourErr := strconv.Atoi(parts[0])
	minute, minuteErr := strconv.Atoi(parts[1])
	if hourErr != nil || minuteErr != nil {
		return -1
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return -1
	}
	return hour*60 + minute
}

func (r *QualityInspectionRunner) prune(ctx context.Context, plan *QualityPlan) {
	keys, err := r.repo.PruneRuns(ctx, plan.ID, plan.MaxSavedRounds)
	if err != nil {
		slog.Warn("quality_inspection.prune_failed", "error", err)
		return
	}
	for _, key := range keys {
		if err := r.artifacts.Delete(ctx, key); err != nil && !errors.Is(err, errQualityDeleteUnsupported) {
			slog.Warn("quality_inspection.artifact_delete_failed", "error", err)
		}
	}
}

func truncateQualityText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return text[:limit]
}

func qualityMaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

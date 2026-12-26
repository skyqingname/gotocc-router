package service

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	qualityQuestionIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,39}$`)
	qualityKindValues        = map[string]bool{
		QualityKindNumber: true, QualityKindChoice: true, QualityKindJSON: true,
		QualityKindDrawing: true, QualityKindReference: true, QualityKindExact: true, QualityKindContains: true,
	}
)

// QualityValidationError 表示调用方输入不合法（HTTP 400）。
type QualityValidationError struct{ Message string }

func (e *QualityValidationError) Error() string { return e.Message }

func qualityInvalid(format string, args ...any) error {
	return &QualityValidationError{Message: fmt.Sprintf(format, args...)}
}

// ErrQualityPlanConflict 计划唯一键冲突或乐观锁冲突（HTTP 409）。
var ErrQualityPlanConflict = errors.New("quality inspection plan conflict")

var qualityEffortValues = map[string]bool{
	"none": true, "minimal": true, "low": true, "medium": true, "high": true, "xhigh": true, "max": true,
}

// QualityPlanSettings 来自系统设置的全局约束，由调用方注入，避免服务直接读设置。
type QualityPlanSettings struct {
	QuarantineEnabled      bool
	MaxRequestsPerRound    int
	DefaultStabilityRounds int
}

// QualityPlanParams 计划保存入参。
type QualityPlanParams struct {
	AccountID                 int64
	Name                      string
	Model                     string
	Endpoint                  string
	Effort                    string
	Enabled                   bool
	ScheduleEnabled           bool
	IntervalMinutes           int
	PauseStart                string
	PauseEnd                  string
	Timezone                  string
	MaxSavedRounds            int
	QuarantineEnabled         bool
	QuarantineCooldownMinutes int
	QuarantineFailRounds      int
	Questions                 []QualityQuestion
}

// QualityInspectionPlanService 计划的校验与编排。
type QualityInspectionPlanService struct {
	repo      QualityInspectionRepository
	groups    QualityGroupLookup
	artifacts QualityArtifactWriter
	accounts  QualityAccountLookup
}

func NewQualityInspectionPlanService(repo QualityInspectionRepository, groups QualityGroupLookup,
	artifacts QualityArtifactWriter, accounts QualityAccountLookup) *QualityInspectionPlanService {
	return &QualityInspectionPlanService{repo: repo, groups: groups, artifacts: artifacts, accounts: accounts}
}

func (s *QualityInspectionPlanService) List(ctx context.Context) ([]*QualityPlan, error) {
	plans, err := s.repo.ListPlans(ctx)
	if err != nil {
		return nil, err
	}
	s.fillGroupNames(ctx, plans)
	return plans, nil
}

func (s *QualityInspectionPlanService) Get(ctx context.Context, id int64) (*QualityPlan, error) {
	plan, err := s.repo.GetPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	s.fillGroupNames(ctx, []*QualityPlan{plan})
	return plan, nil
}

func (s *QualityInspectionPlanService) Create(ctx context.Context, params QualityPlanParams, settings QualityPlanSettings, actorID int64) (*QualityPlan, error) {
	plan, err := s.validate(ctx, params, settings, nil)
	if err != nil {
		return nil, err
	}
	plan.CreatedBy = actorID
	created, err := s.repo.CreatePlan(ctx, plan)
	if err != nil {
		if errors.Is(err, ErrQualityPlanConflict) {
			return nil, fmt.Errorf("%w: 该账号已有相同模型的巡检计划", ErrQualityPlanConflict)
		}
		return nil, err
	}
	s.fillGroupNames(ctx, []*QualityPlan{created})
	return created, nil
}

func (s *QualityInspectionPlanService) Update(ctx context.Context, id int64, params QualityPlanParams, settings QualityPlanSettings, expectedRevision int64) (*QualityPlan, error) {
	current, err := s.repo.GetPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	plan, err := s.validate(ctx, params, settings, current)
	if err != nil {
		return nil, err
	}
	plan.ID = id
	plan.CreatedBy = current.CreatedBy
	updated, err := s.repo.UpdatePlan(ctx, plan, expectedRevision)
	if err != nil {
		if errors.Is(err, ErrQualityPlanConflict) {
			return nil, err
		}
		return nil, err
	}
	s.fillGroupNames(ctx, []*QualityPlan{updated})
	return updated, nil
}

func (s *QualityInspectionPlanService) Delete(ctx context.Context, id int64) error {
	return s.repo.DeletePlan(ctx, id)
}

// Estimate returns the sum of enabled requests on the selected account.
func (s *QualityInspectionPlanService) Estimate(plan *QualityPlan) int {
	if plan == nil {
		return 0
	}
	total := 0
	for _, question := range plan.Questions {
		if question.Enabled {
			total += question.Rounds
		}
	}
	return total
}

func (s *QualityInspectionPlanService) validate(ctx context.Context, params QualityPlanParams, settings QualityPlanSettings, current *QualityPlan) (*QualityPlan, error) {
	if params.AccountID <= 0 {
		return nil, qualityInvalid("请选择巡检账号")
	}
	account, err := s.accounts.GetByID(ctx, params.AccountID)
	if err != nil || account == nil {
		return nil, qualityInvalid("巡检账号不存在或已删除")
	}
	model := strings.TrimSpace(params.Model)
	if model == "" || utf8.RuneCountInString(model) > 160 {
		return nil, qualityInvalid("模型不能为空且不超过 160 个字符")
	}
	effort := strings.TrimSpace(params.Effort)
	if effort == "" {
		effort = "medium"
	}
	if !qualityEffortValues[effort] {
		return nil, qualityInvalid("思考强度无效")
	}
	if !account.IsModelSupported(model) {
		return nil, qualityInvalid("该账号不支持所选模型")
	}
	if params.ScheduleEnabled && (params.PauseStart != "" && parseClockMinutes(params.PauseStart) < 0 || params.PauseEnd != "" && parseClockMinutes(params.PauseEnd) < 0) {
		return nil, qualityInvalid("请填写有效的暂停时间")
	}
	interval := defaultInt(params.IntervalMinutes, 60)
	if interval < 30 || interval > 1440 {
		return nil, qualityInvalid("巡检间隔应为 30–1440 分钟")
	}
	maxRounds := defaultInt(params.MaxSavedRounds, 20)
	if maxRounds < 1 || maxRounds > 200 {
		return nil, qualityInvalid("轮次保留上限应为 1–200")
	}
	cooldown := defaultInt(params.QuarantineCooldownMinutes, 60)
	if cooldown < 5 || cooldown > 10080 {
		return nil, qualityInvalid("剔除冷却时长应为 5–10080 分钟")
	}
	failRounds := defaultInt(params.QuarantineFailRounds, 2)
	if failRounds < 1 || failRounds > 5 {
		return nil, qualityInvalid("剔除门槛应为连续 1–5 轮")
	}
	if params.QuarantineEnabled && !settings.QuarantineEnabled {
		return nil, qualityInvalid("请先在系统设置中开启自动剔除能力")
	}

	questions, err := s.normalizeQuestions(params.Questions)
	if err != nil {
		return nil, err
	}
	if params.QuarantineEnabled {
		gradable := false
		for _, question := range questions {
			if question.Enabled && isGradableKind(question.Kind) {
				gradable = true
				break
			}
		}
		if !gradable {
			return nil, qualityInvalid("自动剔除需要至少一道启用的标准答案题")
		}
	}
	if hasDrawing(questions) && (s.artifacts == nil || !s.artifacts.Available()) {
		return nil, ErrQualityStorageUnavailable
	}

	name := strings.TrimSpace(params.Name)
	if name == "" {
		name = account.Name + " · " + model
	}
	if utf8.RuneCountInString(name) > 120 {
		return nil, qualityInvalid("计划名称不超过 120 个字符")
	}

	plan := &QualityPlan{
		AccountID: account.ID, Name: name, Platform: account.Platform,
		Model: model, Endpoint: CompositeRouteEndpointAny, Effort: effort,
		Enabled: params.Enabled, ScheduleEnabled: params.ScheduleEnabled,
		IntervalMinutes: interval, PauseStart: defaultString(params.PauseStart, "22:00"),
		PauseEnd: defaultString(params.PauseEnd, "09:00"), Timezone: defaultString(params.Timezone, "Asia/Shanghai"),
		MaxAccounts: 1, MaxSavedRounds: maxRounds,
		QuarantineEnabled: params.QuarantineEnabled, QuarantineCooldownMinutes: cooldown,
		QuarantineFailRounds: failRounds, Questions: questions,
	}
	if current != nil {
		plan.Revision = current.Revision
	}
	if err := s.validateRequestBudget(plan, settings.MaxRequestsPerRound); err != nil {
		return nil, err
	}
	return plan, nil
}

func (s *QualityInspectionPlanService) validateRequestBudget(plan *QualityPlan, limit int) error {
	if estimated := s.Estimate(plan); limit > 0 && estimated > limit {
		return qualityInvalid("单轮预估请求数 %d 超过上限 %d，请减少题目或请求次数", estimated, limit)
	}
	return nil
}

// normalizeQuestions 补齐默认值、校验字段并重算版本。
func (s *QualityInspectionPlanService) normalizeQuestions(input []QualityQuestion) ([]QualityQuestion, error) {
	if len(input) == 0 {
		return nil, qualityInvalid("请添加至少一道题目")
	}
	if len(input) > 30 {
		return nil, qualityInvalid("题目数量不能超过 30 道")
	}
	enabled := false
	seen := make(map[string]bool, len(input))
	out := make([]QualityQuestion, 0, len(input))
	for index, raw := range input {
		question := raw
		question.ID = strings.TrimSpace(question.ID)
		if question.ID == "" || !qualityQuestionIDPattern.MatchString(question.ID) {
			return nil, qualityInvalid("题目 ID 无效：%s", raw.ID)
		}
		if seen[question.ID] {
			return nil, qualityInvalid("题目 ID 重复：%s", question.ID)
		}
		seen[question.ID] = true

		enabled = enabled || question.Enabled
		question.Title = strings.TrimSpace(question.Title)
		if question.Title == "" || utf8.RuneCountInString(question.Title) > 80 {
			return nil, qualityInvalid("第 %d 题标题应为 1–80 个字符", index+1)
		}
		if utf8.RuneCountInString(question.Unit) > 16 {
			return nil, qualityInvalid("题目 %s 的单位过长", question.Title)
		}
		question.Expected = strings.TrimSpace(question.Expected)
		if !qualityKindValues[question.Kind] {
			return nil, qualityInvalid("题目 %s 的判题类型无效", question.ID)
		}
		if strings.TrimSpace(question.Prompt) == "" {
			return nil, qualityInvalid("题目 %s 缺少题干", question.ID)
		}
		question.Rounds = defaultInt(question.Rounds, 1)
		if question.Rounds < 1 || question.Rounds > 3 {
			return nil, qualityInvalid("题目 %s 的请求次数应为 1–3", question.ID)
		}
		question.Position = index
		question.Version = QuestionVersion(question)
		switch question.Kind {
		case QualityKindNumber, QualityKindChoice, QualityKindJSON, QualityKindExact, QualityKindContains:
			if strings.TrimSpace(question.Expected) == "" {
				return nil, qualityInvalid("题目 %s 需要标准答案", question.ID)
			}
		}
		if question.Kind == QualityKindJSON {
			if _, ok := decodeQualityJSON(question.Expected); !ok {
				return nil, qualityInvalid("题目 %s 的标准答案不是有效的 JSON", question.Title)
			}
		}
		if question.Kind == QualityKindNumber {
			if _, ok := new(big.Rat).SetString(question.Expected); !ok {
				return nil, qualityInvalid("题目 %s 的标准答案应为数字", question.Title)
			}
		}
		if question.Kind == QualityKindChoice {
			for _, option := range question.Choices {
				if utf8.RuneCountInString(option) != 1 {
					return nil, qualityInvalid("题目 %s 的每个选项应为单个字符", question.Title)
				}
			}
			if len(question.Choices) == 0 {
				return nil, qualityInvalid("选择题 %s 需要选项", question.ID)
			}
			if !containsString(question.Choices, question.Expected) {
				return nil, qualityInvalid("题目 %s 的标准答案必须属于选项", question.ID)
			}
		}
		out = append(out, question)
	}
	if !enabled {
		return nil, qualityInvalid("请至少启用一道题目")
	}
	return out, nil
}

func (s *QualityInspectionPlanService) fillGroupNames(ctx context.Context, plans []*QualityPlan) {
	for _, plan := range plans {
		if plan == nil || plan.GroupID <= 0 {
			continue
		}
		if group, err := s.groups.GetByID(ctx, plan.GroupID); err == nil && group != nil {
			plan.GroupName = group.Name
		}
	}
}

func isGradableKind(kind string) bool {
	return kind == QualityKindExact || kind == QualityKindContains || kind == QualityKindNumber || kind == QualityKindChoice || kind == QualityKindJSON
}

func hasDrawing(questions []QualityQuestion) bool {
	for _, question := range questions {
		if question.Enabled && question.Kind == QualityKindDrawing {
			return true
		}
	}
	return false
}

func defaultInt(value, fallback int) int {
	if value == 0 {
		return fallback
	}
	return value
}

// parseIntWithRange 解析设置值并夹在合法区间；非法值回退默认值。
func parseIntWithRange(raw string, fallback, low, high int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return clampInt(value, low, high)
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

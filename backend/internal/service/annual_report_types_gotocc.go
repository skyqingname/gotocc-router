package service

import "time"

type AnnualReportSettings struct {
	Enabled               bool    `json:"enabled"`
	ActiveYear            int     `json:"active_year"`
	ShowEntryBanner       bool    `json:"show_entry_banner"`
	EasterEggEnabled      bool    `json:"easter_egg_enabled"`
	EasterEggRewardAmount float64 `json:"easter_egg_reward_amount"`
	EasterEggMaxClaims    int     `json:"easter_egg_max_claims"`
	EasterEggDoubleChance int     `json:"easter_egg_double_chance"`
	EasterEggRequireUsage bool    `json:"easter_egg_require_usage"`
}

type AnnualReportStats struct {
	Year             int     `json:"year"`
	TotalViewers     int64   `json:"total_viewers"`
	TotalViews       int64   `json:"total_views"`
	EggClaims        int64   `json:"egg_claims"`
	EggDoubledClaims int64   `json:"egg_doubled_claims"`
	EggTotalReward   float64 `json:"egg_total_reward"`
	RemainingClaims  int     `json:"remaining_claims"`
}

type AnnualReportAdmin struct {
	Settings AnnualReportSettings `json:"settings"`
	Stats    AnnualReportStats    `json:"stats"`
}

type AnnualReportMeta struct {
	Available        bool  `json:"available"`
	Enabled          bool  `json:"enabled"`
	ActiveYear       int   `json:"active_year"`
	AvailableYears   []int `json:"available_years"`
	ShowEntryBanner  bool  `json:"show_entry_banner"`
	HasViewedActive  bool  `json:"has_viewed_active"`
	EggClaimedActive bool  `json:"egg_claimed_active"`
}

type AnnualReportResponse struct {
	Year          int               `json:"year"`
	Timezone      string            `json:"timezone"`
	PeriodStart   string            `json:"period_start"`
	PeriodEnd     string            `json:"period_end"`
	IsPartialYear bool              `json:"is_partial_year"`
	GeneratedAt   time.Time         `json:"generated_at"`
	State         string            `json:"state"`
	SiteName      string            `json:"site_name"`
	InviteCode    string            `json:"invite_code,omitempty"`
	User          AnnualUser        `json:"user"`
	SitePulse     AnnualSitePulse   `json:"site_pulse"`
	Data          *AnnualReportData `json:"data,omitempty"`
	EasterEgg     *AnnualEgg        `json:"easter_egg,omitempty"`
}

type AnnualUser struct {
	DisplayName   string `json:"display_name"`
	JoinedAt      string `json:"joined_at"`
	DaysSinceJoin int    `json:"days_since_join"`
	MemberRank    int64  `json:"member_rank"`
}

type AnnualSitePulse struct {
	TotalTokens   string   `json:"total_tokens"`
	TotalRequests string   `json:"total_requests"`
	ActiveModels  int      `json:"active_models"`
	TopModelNames []string `json:"top_model_names"`
}

type AnnualReportData struct {
	Totals           AnnualTotals      `json:"totals"`
	Daily            []AnnualDay       `json:"daily"`
	Monthly          []AnnualMonth     `json:"monthly"`
	Hourly           []AnnualHour      `json:"hourly"`
	WeekdayVsWeekend AnnualWeekdays    `json:"weekday_vs_weekend"`
	PeakDay          AnnualPeak        `json:"peak_day"`
	LatestNight      *AnnualNight      `json:"latest_night"`
	ModelCount       int               `json:"model_count"`
	TopModels        []AnnualModel     `json:"top_models"`
	ModelQuarters    []AnnualQuarter   `json:"model_quarters"`
	Clients          []AnnualClient    `json:"clients"`
	BusiestKey       *AnnualKey        `json:"busiest_key"`
	Multimodal       AnnualMedia       `json:"multimodal"`
	Team             *AnnualTeam       `json:"team"`
	GotoccBond       AnnualBond        `json:"gotocc_bond"`
	Percentiles      AnnualPercentiles `json:"percentiles"`
	Persona          AnnualPersona     `json:"persona"`
	Quiz             AnnualQuiz        `json:"quiz"`
}

type AnnualTotals struct {
	Requests              int64   `json:"requests,string"`
	Tokens                int64   `json:"tokens,string"`
	InputTokens           int64   `json:"input_tokens,string"`
	OutputTokens          int64   `json:"output_tokens,string"`
	CacheCreationTokens   int64   `json:"cache_creation_tokens,string"`
	CacheReadTokens       int64   `json:"cache_read_tokens,string"`
	CacheHitRate          float64 `json:"cache_hit_rate"`
	CacheSavedUSD         float64 `json:"cache_saved_usd"`
	TotalCostUSD          float64 `json:"total_cost_usd"`
	ActiveDays            int     `json:"active_days"`
	LongestStreak         int     `json:"longest_streak"`
	LongestStreakStart    string  `json:"longest_streak_start"`
	LongestStreakEnd      string  `json:"longest_streak_end"`
	LongestStreakRequests int64   `json:"longest_streak_requests,string"`
	FirstRequestDate      string  `json:"first_request_date"`
	FirstRequestModel     string  `json:"first_request_model"`
	TotalDurationSeconds  int64   `json:"total_duration_seconds"`
	AvgTTFTMS             int     `json:"avg_ttft_ms"`
	FastestTTFTMS         int     `json:"fastest_ttft_ms"`
	DeepThinkingRequests  int64   `json:"deep_thinking_requests"`
	LongContextRequests   int64   `json:"long_context_requests"`
	WSRequests            int64   `json:"ws_requests"`
}

type AnnualDay struct {
	Date     string `json:"date"`
	Requests int64  `json:"requests,string"`
	Tokens   int64  `json:"tokens,string"`
	TopModel string `json:"top_model"`
}

type AnnualPeak struct {
	AnnualDay
	PeakHour int `json:"peak_hour"`
}

type AnnualMonth struct {
	Month    int    `json:"month"`
	Requests int64  `json:"requests,string"`
	Tokens   int64  `json:"tokens,string"`
	TopModel string `json:"top_model"`
}

type AnnualHour struct {
	Hour     int   `json:"hour"`
	Requests int64 `json:"requests"`
	Tokens   int64 `json:"tokens,string"`
}

type AnnualWeekdays struct {
	WeekdayRequests int64 `json:"weekday_requests"`
	WeekendRequests int64 `json:"weekend_requests"`
	BusiestWeekday  int   `json:"busiest_weekday"`
}

type AnnualNight struct {
	Date   string `json:"date"`
	Time   string `json:"time"`
	Model  string `json:"model"`
	Tokens int64  `json:"tokens,string"`
}

type AnnualModel struct {
	Name         string  `json:"name"`
	Requests     int64   `json:"requests,string"`
	Tokens       int64   `json:"tokens,string"`
	FirstUsed    string  `json:"first_used"`
	AvgTTFTMS    int     `json:"avg_ttft_ms"`
	CacheHitRate float64 `json:"cache_hit_rate"`
}

type AnnualQuarter struct {
	Quarter    int    `json:"quarter"`
	TopModel   string `json:"top_model"`
	Requests   int64  `json:"requests,string"`
	ModelCount int    `json:"model_count"`
}

type AnnualClient struct {
	Name     string  `json:"name"`
	Requests int64   `json:"requests"`
	Share    float64 `json:"share"`
}

type AnnualKey struct {
	Name           string `json:"name"`
	Requests       int64  `json:"requests,string"`
	IsSmartRouting bool   `json:"is_smart_routing"`
}

type AnnualMedia struct {
	ImageCount         int64   `json:"image_count"`
	VideoCount         int64   `json:"video_count"`
	VideoSeconds       int64   `json:"video_seconds"`
	ImageTaskCount     int64   `json:"image_task_count"`
	VideoTaskCount     int64   `json:"video_task_count"`
	SampleImageTaskIDs []int64 `json:"sample_image_task_ids"`
}

type AnnualTeam struct {
	TeamName           string  `json:"team_name"`
	MyTeamRequests     int64   `json:"my_team_requests,string"`
	TeamTotalRequests  int64   `json:"team_total_requests,string"`
	MySharePercent     float64 `json:"my_share_percent"`
	ActiveDaysTogether int     `json:"active_days_together"`
}

type AnnualBond struct {
	CheckinDays          int     `json:"checkin_days"`
	CheckinLongestStreak int     `json:"checkin_longest_streak"`
	CheckinMilestones    int     `json:"checkin_milestones"`
	CheckinRewardUSD     float64 `json:"checkin_reward_usd"`
	EasterEggFinds       int     `json:"easter_egg_finds"`
	EasterEggRewardUSD   float64 `json:"easter_egg_reward_usd"`
	WelfareClaims        int     `json:"welfare_claims"`
	WelfareDoubledCount  int     `json:"welfare_doubled_count"`
	InvitedFriends       int     `json:"invited_friends"`
	CanvasExchanges      int     `json:"canvas_exchanges"`
}

type AnnualPercentiles struct {
	Days     float64 `json:"days"`
	Requests float64 `json:"requests"`
	Tokens   float64 `json:"tokens"`
	Models   float64 `json:"models"`
}

type AnnualPersona struct {
	Code          string       `json:"code"`
	PrimaryMetric string       `json:"primary_metric"`
	Tags          []string     `json:"tags"`
	MelodyProfile AnnualMelody `json:"melody_profile"`
}

type AnnualMelody struct {
	Tempo int     `json:"tempo"`
	Mode  string  `json:"mode"`
	Notes [12]int `json:"notes"`
}

type AnnualQuiz struct {
	Kind        string   `json:"kind"`
	Options     []string `json:"options"`
	AnswerIndex int      `json:"answer_index"`
	FactValue   string   `json:"fact_value"`
}

type AnnualEgg struct {
	Enabled        bool    `json:"enabled"`
	Eligible       bool    `json:"eligible"`
	Claimed        bool    `json:"claimed"`
	ClaimedAmount  float64 `json:"claimed_amount"`
	ClaimedDoubled bool    `json:"claimed_doubled"`
	SoldOut        bool    `json:"sold_out"`
	ClueSequence   []int   `json:"clue_sequence,omitempty"`
	PuzzleMode     string  `json:"puzzle_mode"`
}

type AnnualClaim struct {
	Claimed      bool    `json:"claimed"`
	SoldOut      bool    `json:"sold_out"`
	RewardAmount float64 `json:"reward_amount"`
	Doubled      bool    `json:"doubled"`
	Balance      float64 `json:"balance"`
}

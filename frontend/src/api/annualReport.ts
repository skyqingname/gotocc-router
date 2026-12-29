/** 年度报告：每年一期。大数用字符串传，金额是余额单位，日期都是站点时区的日历日。站长客户拿不到（meta 恒为不可用，其余 403）。 */
import { apiClient } from './client'

export interface AnnualReportMeta {
  available: boolean
  enabled?: boolean
  active_year?: number
  available_years?: number[]
  show_entry_banner?: boolean
  has_viewed_active?: boolean
  egg_claimed_active?: boolean
}

export interface AnnualUser {
  display_name: string
  joined_at: string
  days_since_join: number
  member_rank: number
}

export interface AnnualSitePulse {
  total_tokens: string
  total_requests: string
  active_models: number
  top_model_names: string[]
}

export interface AnnualTotals {
  requests: string
  tokens: string
  input_tokens: string
  output_tokens: string
  cache_creation_tokens: string
  cache_read_tokens: string
  cache_hit_rate: number
  cache_saved_usd: number
  total_cost_usd: number
  active_days: number
  longest_streak: number
  longest_streak_start: string
  longest_streak_end: string
  longest_streak_requests: string
  first_request_date: string
  first_request_model: string
  total_duration_seconds: number
  avg_ttft_ms: number
  fastest_ttft_ms: number
  deep_thinking_requests: number
  long_context_requests: number
  ws_requests: number
}

export interface AnnualDay { date: string; requests: string; tokens: string; top_model: string }
export interface AnnualMonth { month: number; requests: string; tokens: string; top_model: string }
export interface AnnualHour { hour: number; requests: number; tokens: string }
export interface AnnualWeekSplit { weekday_requests: number; weekend_requests: number; busiest_weekday: number }
export interface AnnualPeakDay { date: string; requests: string; tokens: string; top_model: string; peak_hour: number }
/** 当地时间 00:00 至 05:30 之间最晚的一次。 */
export interface AnnualLatestNight { date: string; time: string; model: string; tokens: string }
export interface AnnualTopModel { name: string; requests: string; tokens: string; first_used: string; avg_ttft_ms: number; cache_hit_rate: number }
export interface AnnualQuarter { quarter: number; top_model: string; requests: string; model_count: number }
export interface AnnualClientShare { name: string; requests: number; share: number }
export interface AnnualBusiestKey { name: string; requests: string; is_smart_routing: boolean }
export interface AnnualMultimodal {
  image_count: number
  video_count: number
  video_seconds: number
  image_task_count: number
  video_task_count: number
  sample_image_task_ids: number[]
}
export interface AnnualTeam { team_name: string; my_team_requests: string; team_total_requests: string; my_share_percent: number; active_days_together: number }
export interface AnnualBond {
  checkin_days: number
  checkin_longest_streak: number
  checkin_milestones: number
  checkin_reward_usd: number
  easter_egg_finds: number
  easter_egg_reward_usd: number
  welfare_claims: number
  welfare_doubled_count: number
  invited_friends: number
  canvas_exchanges: number
}

export type AnnualMetric = 'days' | 'requests' | 'tokens' | 'models'
export type AnnualPercentiles = Record<AnnualMetric, number>
export type PersonaCode =
  | 'midnight_architect' | 'dawn_voyager' | 'cache_alchemist' | 'deep_thinker'
  | 'model_polymath' | 'multimodal_artisan' | 'streak_keeper' | 'speed_runner'
  | 'team_catalyst' | 'token_sculptor' | 'wave_chaser' | 'first_spark'
export type MelodyMode = 'dawn' | 'daylight' | 'dusk' | 'midnight'
export interface MelodyProfile { tempo: number; mode: MelodyMode; notes: number[] }
export interface AnnualPersonaData { code: PersonaCode; primary_metric: AnnualMetric; tags: string[]; melody_profile: MelodyProfile }
export interface AnnualQuizData { kind: 'peak_hour' | 'top_model' | 'busiest_month'; options: string[]; answer_index: number; fact_value: string }

export interface AnnualData {
  totals: AnnualTotals
  daily: AnnualDay[]
  monthly: AnnualMonth[]
  hourly: AnnualHour[]
  weekday_vs_weekend: AnnualWeekSplit
  peak_day: AnnualPeakDay
  latest_night: AnnualLatestNight | null
  model_count: number
  top_models: AnnualTopModel[]
  model_quarters: AnnualQuarter[]
  clients: AnnualClientShare[]
  busiest_key: AnnualBusiestKey | null
  multimodal: AnnualMultimodal
  team: AnnualTeam | null
  gotocc_bond: AnnualBond
  percentiles: AnnualPercentiles
  persona: AnnualPersonaData
  quiz: AnnualQuizData
}

export interface AnnualEasterEgg {
  enabled: boolean
  eligible: boolean
  claimed: boolean
  claimed_amount: number
  claimed_doubled: boolean
  sold_out: boolean
  /** 四个互不相同的键位（0 至 7）；彩蛋关闭或没资格时不返回。 */
  clue_sequence?: number[]
  puzzle_mode: 'reverse_4'
}

export interface AnnualReport {
  year: number
  timezone: string
  period_start: string
  period_end: string
  is_partial_year: boolean
  generated_at: string
  state: 'ready' | 'empty'
  site_name: string
  invite_code?: string
  user: AnnualUser
  site_pulse: AnnualSitePulse
  data?: AnnualData
  easter_egg: AnnualEasterEgg
}

export interface AnnualEggResult {
  claimed: boolean
  sold_out: boolean
  reward_amount: number
  doubled: boolean
  balance: number
}

export async function getAnnualReportMeta(): Promise<AnnualReportMeta> {
  const { data } = await apiClient.get<AnnualReportMeta>('/annual-report/meta')
  return data
}

export async function getAnnualReport(year: number): Promise<AnnualReport> {
  const { data } = await apiClient.get<AnnualReport>(`/annual-report/${year}`)
  return data
}

export async function refreshAnnualReport(year: number): Promise<AnnualReport> {
  const { data } = await apiClient.post<AnnualReport>(`/annual-report/${year}/refresh`)
  return data
}

export async function claimAnnualReportEasterEgg(year: number, keys: number[] = []): Promise<AnnualEggResult> {
  const { data } = await apiClient.post<AnnualEggResult>(`/annual-report/${year}/easter-egg/claim`, { keys })
  return data
}

// ==================== 管理端 ====================

export interface AnnualReportSettings {
  enabled: boolean
  active_year: number
  show_entry_banner: boolean
  easter_egg_enabled: boolean
  easter_egg_reward_amount: number
  /** 0 表示不限。 */
  easter_egg_max_claims: number
  /** 百分比，0 至 100。 */
  easter_egg_double_chance: number
  easter_egg_require_usage: boolean
}

export interface AnnualReportStats {
  year: number
  total_viewers: number
  total_views: number
  egg_claims: number
  egg_doubled_claims: number
  egg_total_reward: number
  /** 不限量时为 -1。 */
  remaining_claims: number
}

export interface AdminAnnualReportView { settings: AnnualReportSettings; stats: AnnualReportStats }

export async function getAdminAnnualReportConfig(year?: number): Promise<AdminAnnualReportView> {
  const { data } = await apiClient.get<AdminAnnualReportView>('/admin/annual-report/config', { params: year ? { year } : undefined })
  return data
}

export async function updateAdminAnnualReportConfig(settings: AnnualReportSettings): Promise<AdminAnnualReportView> {
  const { data } = await apiClient.put<AdminAnnualReportView>('/admin/annual-report/config', settings)
  return data
}

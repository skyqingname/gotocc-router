/** 后台使用记录的团队维度（GoToCC）：筛选选项、各团队汇总和单个团队的看板。时区由请求拦截器统一带上。 */
import { apiClient } from '../client'

export interface TeamOption {
  id: number
  name: string
  status: string
  dissolved: boolean
  owner_email: string
}

export type TeamUsageMetric = 'actual_cost' | 'request_count' | 'total_tokens'
export type TeamUsageAmounts = Record<TeamUsageMetric, number>
export type TeamUsageBucket = TeamUsageAmounts & { bucket: string }

export interface TeamUsageRankItem extends TeamUsageAmounts {
  team_id: number
  name: string
  status: string
  dissolved: boolean
  owner_email: string
  member_count: number
  balance: number
  active_members: number
  last_used_at: string | null
  trend: Array<{ bucket: string; actual_cost: number }>
}

export interface TeamUsageTotals extends TeamUsageAmounts {
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  cache_creation_tokens: number
  active_members: number
  active_keys: number
  average_duration_ms: number
}

export interface TeamUsageMember extends TeamUsageAmounts {
  user_id: number
  display_name: string
  email: string
  role: 'owner' | 'member'
  /** false：已离队，只有历史用量。 */
  in_team: boolean
  last_used_at: string | null
  top_model: string
  monthly_limit_usd: number
  monthly_usage_usd: number
  trend: TeamUsageBucket[]
}

export interface TeamUsageDashboard {
  granularity: 'day' | 'hour'
  start_date: string
  end_date: string
  previous_start_date: string
  previous_end_date: string
  team: {
    id: number
    name: string
    status: string
    dissolved: boolean
    owner_user_id: number
    owner_email: string
    owner_name: string
    member_count: number
    member_limit: number
    balance: number
    frozen_balance: number
    concurrency: number
    rpm_limit: number
    created_at: string
  }
  /** 最近 7 个完整自然日的日均消费，不受范围和筛选影响。 */
  recent_daily_cost: number
  summary: TeamUsageTotals
  previous: TeamUsageTotals
  /** 只含有用量的时段。 */
  trend: Array<TeamUsageBucket & { active_members: number }>
  previous_trend: Array<TeamUsageBucket & { active_members: number }>
  rhythm: Array<TeamUsageAmounts & { weekday: number; hour: number }>
  members: TeamUsageMember[]
  keys: Array<TeamUsageAmounts & { api_key_id: number; name: string; user_id: number; user_name: string; deleted: boolean; last_used_at: string | null }>
  models: Array<TeamUsageAmounts & { model: string }>
  groups: Array<TeamUsageAmounts & { group_id: number | null; group_name: string }>
}

export interface TeamUsageRange {
  start_date: string
  end_date: string
  granularity: 'day' | 'hour'
}

export async function listTeamOptions(): Promise<TeamOption[]> {
  const { data } = await apiClient.get<TeamOption[]>('/admin/usage/team-options')
  return data
}

export async function listTeamUsage(params: TeamUsageRange & Record<string, unknown>): Promise<TeamUsageRankItem[]> {
  const { data } = await apiClient.get<{ items: TeamUsageRankItem[] }>('/admin/usage/teams', { params })
  return data.items
}

export async function getTeamUsageDashboard(teamId: number, params: TeamUsageRange & Record<string, unknown>): Promise<TeamUsageDashboard> {
  const { data } = await apiClient.get<TeamUsageDashboard>(`/admin/usage/teams/${teamId}/dashboard`, { params })
  return data
}

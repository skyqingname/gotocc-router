import { apiClient } from '../client'
import type { TeamContext, TeamMembership, TeamStatus, TeamUsageQuery, TeamUsageSummary } from '../team'

// 管理员调整团队可用余额：增加、减少，或直接设为指定金额。
export type TeamBalanceOperation = 'add' | 'subtract' | 'set'

export interface AdminTeam {
  balance: number
  frozen_balance: number
  id: number
  name: string
  status: TeamStatus
  member_limit: number
  concurrency: number
  rpm_limit: number
  member_count: number
  created_at: string
  updated_at: string
  owner_user_id: number
  owner_email: string
}

const teamsAPI = {
  async list(): Promise<AdminTeam[]> {
    const { data } = await apiClient.get<AdminTeam[]>('/admin/teams')
    return data
  },
  async get(id: number): Promise<TeamContext> {
    const { data } = await apiClient.get<TeamContext>(`/admin/teams/${id}`)
    return data
  },
  async members(id: number): Promise<TeamMembership[]> {
    const { data } = await apiClient.get<TeamMembership[]>(`/admin/teams/${id}/members`)
    return data
  },
  async usage(id: number, query: TeamUsageQuery = {}): Promise<TeamUsageSummary> {
    const { data } = await apiClient.get<TeamUsageSummary>(`/admin/teams/${id}/usage`, { params: query })
    return data
  },
  async create(payload: { owner_user_id: number; name: string; member_limit: number }): Promise<TeamContext> {
    const { data } = await apiClient.post<TeamContext>('/admin/teams', payload)
    return data
  },
  async update(id: number, payload: { name?: string; status?: TeamStatus; member_limit?: number; concurrency?: number; rpm_limit?: number }): Promise<TeamContext> {
    const { data } = await apiClient.patch<TeamContext>(`/admin/teams/${id}`, payload)
    return data
  },
  async forceTransfer(id: number, targetUserID: number): Promise<TeamContext> {
    const { data } = await apiClient.post<TeamContext>(`/admin/teams/${id}/force-transfer`, { target_user_id: targetUserID })
    return data
  },
  async adjustBalance(id: number, operationID: string, operation: TeamBalanceOperation, amount: number): Promise<{ balance: number; frozen_balance: number }> {
    const { data } = await apiClient.patch<{ balance: number; frozen_balance: number }>(`/admin/teams/${id}/balance`, { operation_id: operationID, operation, amount })
    return data
  },
  // 团队专属分组倍率：团队密钥按它计费，与所有者个人倍率分开（键为分组 ID）。
  async groupRates(id: number): Promise<Record<number, number>> {
    const { data } = await apiClient.get<{ group_rates: Record<number, number> }>(`/admin/teams/${id}/group-rates`)
    return data.group_rates
  },
  async updateGroupRates(id: number, groupRates: Record<number, number | null>): Promise<Record<number, number>> {
    const { data } = await apiClient.put<{ group_rates: Record<number, number> }>(`/admin/teams/${id}/group-rates`, { group_rates: groupRates })
    return data.group_rates
  },
  async dissolve(id: number): Promise<void> {
    await apiClient.delete(`/admin/teams/${id}`)
  },
}

export default teamsAPI

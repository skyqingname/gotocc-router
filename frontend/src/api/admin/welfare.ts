/** 福利包管理（GoToCC）：每期的份数、金额、翻倍概率和开放时间，以及领取明细。 */
import { apiClient } from '../client'
import type { PaginatedResponse } from '@/types'
import type { WelfarePackStatus } from '../welfare'

export interface WelfarePackInput {
  title: string
  amount: number
  total_count: number
  /** 0–100 的百分数，0 即不翻倍。 */
  double_chance: number
  /** 仅限本月充值过的用户，判定与每日签到相同。 */
  require_recharge: boolean
  opens_at: string
  closes_at: string
}

export interface AdminWelfarePack extends WelfarePackInput {
  id: number
  issue_no: number
  status: WelfarePackStatus
  claimed_count: number
  doubled_count: number
  sent_amount: number
  redeemed_amount: number
  created_at: string
  updated_at: string
}

export interface AdminWelfareOverview extends Pick<PaginatedResponse<AdminWelfarePack>, 'items' | 'total' | 'page' | 'page_size'> {
  timezone: string
  server_time: string
  stats: { total_amount: number; claimed_count: number; opened_count: number; redeemed_amount: number; user_count: number }
}

export interface AdminWelfareClaim {
  id: number
  user_id: number
  user_email: string
  username: string
  doubled: boolean
  total_amount: number
  used_amount: number
  claimed_at: string
  codes: Array<{ code: string; amount: number; used: boolean; used_at: string | null; used_by: number | null }>
}

const BASE = '/admin/checkin/welfare'

export async function listWelfarePacks(page: number, pageSize: number): Promise<AdminWelfareOverview> {
  const { data } = await apiClient.get<AdminWelfareOverview>(BASE, { params: { page, page_size: pageSize } })
  return data
}

export async function createWelfarePack(input: WelfarePackInput): Promise<AdminWelfarePack> {
  const { data } = await apiClient.post<AdminWelfarePack>(BASE, input)
  return data
}

export async function updateWelfarePack(id: number, input: WelfarePackInput): Promise<AdminWelfarePack> {
  const { data } = await apiClient.put<AdminWelfarePack>(`${BASE}/${id}`, input)
  return data
}

export async function deleteWelfarePack(id: number): Promise<void> {
  await apiClient.delete(`${BASE}/${id}`)
}

export async function listWelfareClaims(id: number, page: number, pageSize: number): Promise<PaginatedResponse<AdminWelfareClaim>> {
  const { data } = await apiClient.get<PaginatedResponse<AdminWelfareClaim>>(`${BASE}/${id}/claims`, { params: { page, page_size: pageSize } })
  return data
}

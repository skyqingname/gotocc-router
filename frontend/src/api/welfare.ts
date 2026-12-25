/** 福利包：每期限量兑换码，每人每期一份。金额都是余额单位，时间是 RFC3339。 */
import { apiClient } from './client'
import type { PaginatedResponse } from '@/types'

export type WelfarePackStatus = 'upcoming' | 'open' | 'ended'

export interface WelfareCode {
  code: string
  amount: number
  used: boolean
  used_at: string | null
}

export interface WelfareClaim {
  claimed_at: string
  /** 幸运翻倍：拿到两个码，仍只占一份。 */
  doubled: boolean
  total_amount: number
  codes: WelfareCode[]
}

export interface WelfarePack {
  id: number
  issue_no: number
  title: string
  amount: number
  total_count: number
  remaining_count: number
  double_enabled: boolean
  opens_at: string
  closes_at: string
  status: WelfarePackStatus
  lock_reason: '' | 'recharge_required'
  claim: WelfareClaim | null
}

export interface WelfareOverview {
  timezone: string
  /** 站点时区的今天，YYYY-MM-DD。 */
  today: string
  server_time: string
  /** 正在开放的一期；没有则是最近将开放的，再没有则是最近结束的。 */
  pack: WelfarePack | null
}

export async function getOverview(): Promise<WelfareOverview> {
  const { data } = await apiClient.get<WelfareOverview>('/welfare')
  return data
}

export async function claim(id: number): Promise<WelfarePack> {
  const { data } = await apiClient.post<WelfarePack>(`/welfare/${id}/claim`)
  return data
}

export async function getHistory(page: number, pageSize: number): Promise<PaginatedResponse<WelfarePack>> {
  const { data } = await apiClient.get<PaginatedResponse<WelfarePack>>('/welfare/history', { params: { page, page_size: pageSize } })
  return data
}

export const welfareAPI = { getOverview, claim, getHistory }

export default welfareAPI

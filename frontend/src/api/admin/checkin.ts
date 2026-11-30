/**
 * 签到中心（GoToCC）：每日签到奖励、月累计里程碑和全站发放统计。
 */
import { apiClient } from '../client'

export interface CheckinMilestone {
  days: number
  reward: number
}

export interface CheckinRules {
  daily_reward: number
  milestones: CheckinMilestone[]
}

/** 按签到记录里的 milestone_days 汇总的领取次数，含规则里已删掉的档。 */
export interface CheckinMilestoneStat {
  days: number
  count: number
}

export interface CheckinStats {
  users: number
  checkins: number
  total_reward: number
  daily_reward: number
  milestone_reward: number
  milestones: CheckinMilestoneStat[]
}

export interface AdminCheckinView {
  rules: CheckinRules
  stats: CheckinStats
}

export async function getAdminCheckin(): Promise<AdminCheckinView> {
  const { data } = await apiClient.get<AdminCheckinView>('/admin/checkin')
  return data
}

export async function updateAdminCheckinRules(rules: CheckinRules): Promise<AdminCheckinView> {
  const { data } = await apiClient.put<AdminCheckinView>('/admin/checkin', rules)
  return data
}

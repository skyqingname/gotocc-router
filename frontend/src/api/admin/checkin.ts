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

/** 控制台彩蛋：全站每天最多被发现几次（0 即关闭）、每次送多少额度。 */
export interface EasterEggRules {
  daily_limit: number
  reward: number
}

/** today 是站点时区的今天；累计按每条发现记录里当时送的金额汇总。 */
export interface EasterEggStats {
  today: string
  today_found: number
  total_found: number
  total_reward: number
}

export interface AdminEasterEggView {
  rules: EasterEggRules
  stats: EasterEggStats
}

export async function getAdminEasterEgg(): Promise<AdminEasterEggView> {
  const { data } = await apiClient.get<AdminEasterEggView>('/admin/checkin/easter-egg')
  return data
}

export async function updateAdminEasterEgg(rules: EasterEggRules): Promise<AdminEasterEggView> {
  const { data } = await apiClient.put<AdminEasterEggView>('/admin/checkin/easter-egg', rules)
  return data
}

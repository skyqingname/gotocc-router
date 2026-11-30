import { ref } from 'vue'
import { usageAPI, type UserDashboardStats } from '@/api/usage'

// 仪表盘统计（/usage/dashboard/stats）在仪表盘重点卡和新手指引之间共用：同时打开只请求一次，结果放在同一处。
const stats = ref<UserDashboardStats | null>(null)
let pending: Promise<UserDashboardStats> | null = null

export function loadDashboardStats(): Promise<UserDashboardStats> {
  pending ??= usageAPI.getDashboardStats()
    .then((value) => (stats.value = value))
    .finally(() => { pending = null })
  return pending
}

export function useDashboardStats() {
  return { stats, load: loadDashboardStats }
}

import { apiClient } from './client'

// 用户端的 V3 状态快照页面已换成被动服务状态（api/serviceStatus.ts），这里只留管理端的 V3 配置。
export interface StatusConfig {
  version: number
  minimum_samples: number
  warning_error_rate: number
  outage_error_rate: number
  warning_ttft_ms: number
  abnormal_windows: number
  recovery_windows: number
  disabled_platforms: string[]
}

export async function getStatusConfig() {
  const { data } = await apiClient.get<StatusConfig>('/admin/channel-monitor-v3/config')
  return data
}
export async function updateStatusConfig(config: StatusConfig) {
  const { data } = await apiClient.put<StatusConfig>('/admin/channel-monitor-v3/config', config)
  return data
}

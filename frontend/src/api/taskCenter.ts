import config from '../../../task-center.json'
import { apiClient } from './client'

// 任务中心（GoToCC）：登录用户自己的视频任务与图片任务统计。图片任务列表、筛选项和下载沿用 api/imageTasks.ts。

export type TaskCenterStatus = 'processing' | 'completed' | 'failed'

// since/until 为 Unix 秒，until 不含；model 为空时不筛选。
export interface TaskCenterRange {
  since: number
  until: number
  model: string
}

export interface VideoTask {
  // 上游受理前为 null
  id: string | null
  model: string
  status: TaskCenterStatus
  seconds: number
  resolution: string
  billing_mode: 'per_request' | 'video'
  // 已完成为实付，结算完成前为 null；其余为 0
  cost: number | null
  created_at: number
  finished_at: number | null
  error: { code: string | null; message: string | null } | null
  content_available: boolean
}

export interface VideoTaskListResponse {
  object: 'list'
  data: VideoTask[]
  has_more: boolean
}

export interface TaskSummary {
  total: number
  completed: number
  processing: number
  failed: number
  cost: number
}

// 图片任务无法与用量记录逐条精确对应时 cost_available 为 false，费用以使用记录为准。
export interface ImageTaskSummary extends TaskSummary {
  cost_available: boolean
}

function rangeParams(range: TaskCenterRange): Record<string, string | number> {
  const params: Record<string, string | number> = { since: range.since, until: range.until }
  if (range.model) params.model = range.model
  return params
}

export async function listVideoTasks(range: TaskCenterRange, limit: number, offset: number): Promise<VideoTaskListResponse> {
  const { data } = await apiClient.get<VideoTaskListResponse>('/video-tasks', { params: { ...rangeParams(range), limit, offset } })
  return data
}

export async function getVideoTaskModels(): Promise<string[]> {
  const { data } = await apiClient.get<{ models: string[] }>('/video-tasks/filters')
  return data.models
}

export async function getVideoTaskSummary(range: TaskCenterRange): Promise<TaskSummary> {
  const { data } = await apiClient.get<TaskSummary>('/video-tasks/summary', { params: rangeParams(range) })
  return data
}

export async function getImageTaskSummary(range: TaskCenterRange): Promise<ImageTaskSummary> {
  const { data } = await apiClient.get<ImageTaskSummary>('/image-tasks/summary', { params: rangeParams(range) })
  return data
}

// 任务中心先用登录态确认归属。临时文件地址只交给浏览器，跨站读取不带本站凭据。
export async function fetchVideoTaskContent(taskId: string): Promise<Blob> {
  const { data } = await apiClient.get<Blob>(`/video-tasks/${encodeURIComponent(taskId)}/content`, {
    params: { delivery: 'browser' },
    responseType: 'blob',
    timeout: 0,
  })
  if (!data.type.startsWith('application/json')) return data

  const { download_url } = JSON.parse(await data.text())
  const url = new URL(download_url)
  if (url.origin !== config.video_download_origin) throw new Error('Invalid video download origin')

  const response = await fetch(url, {
    credentials: 'omit',
    referrerPolicy: 'no-referrer',
    redirect: 'error',
    cache: 'no-store',
  })
  if (response.status !== 200) throw response
  const video = await response.blob()
  if (!video.size || !(video.type.startsWith('video/') || video.type === 'application/octet-stream')) {
    throw new Error('Invalid video content')
  }
  return video
}

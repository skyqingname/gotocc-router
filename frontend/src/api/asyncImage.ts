// 网页生图（创作台）已下线；这里只留任务中心还在用的生图任务类型、下载校验和保存。

export type AsyncImageTaskStatus = 'processing' | 'completed' | 'failed' | string

export interface AsyncImageTaskResultItem {
  url?: string
  object_id?: string
  url_expires_at?: number
  content_type?: string
  bytes?: number
}

export interface AsyncImageTask {
  id: string
  task_id: string
  object: string
  request_type?: 'generation' | 'edit' | string
  model?: string
  prompt_preview?: string
  requested_images?: number
  actual_images?: number
  status: AsyncImageTaskStatus
  platform?: string
  api_key_deleted?: boolean
  archive_status?: 'archived' | 'incomplete' | 'unarchived'
  read_status?: 'readable' | 'object_missing' | 'storage_unavailable' | 'unarchived' | 'incomplete'
  execution_status?: 'unconfirmed'
  http_status?: number
  image_url?: string
  result?: {
    created?: number
    data?: AsyncImageTaskResultItem[]
  }
  error?: {
    type?: string
    code?: string
    message?: string
  }
  created_at: number
  completed_at?: number
  expires_at: number
}

export class AsyncImageDownloadValidationError extends Error {
  constructor() {
    super('async_image_download_invalid_archive')
    this.name = 'AsyncImageDownloadValidationError'
  }
}

// A 200 response that is not a real ZIP must be reported as a failure instead of being saved as an archive.
export async function assertAsyncImageZipResponse(contentType: string, blob: Blob): Promise<Blob> {
  if (!isZipContentType(contentType) || !(await hasZipFileHeader(blob))) {
    throw new AsyncImageDownloadValidationError()
  }
  return new Blob([blob], { type: 'application/zip' })
}

export function saveAsyncImageBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}

function isZipContentType(contentType: string): boolean {
  const mediaType = contentType.split(';', 1)[0]?.trim().toLowerCase()
  return mediaType === 'application/zip' || mediaType === 'application/x-zip-compressed' || mediaType === 'application/octet-stream'
}

async function hasZipFileHeader(blob: Blob): Promise<boolean> {
  if (blob.size < 4) return false
  const bytes = new Uint8Array(await readBlobAsArrayBuffer(blob.slice(0, 4)))
  return bytes[0] === 0x50 && bytes[1] === 0x4b && bytes[2] === 0x03 && bytes[3] === 0x04
}

function readBlobAsArrayBuffer(blob: Blob): Promise<ArrayBuffer> {
  if (typeof blob.arrayBuffer === 'function') return blob.arrayBuffer()
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onerror = () => reject(reader.error || new Error('failed to read download archive'))
    reader.onload = () => resolve(reader.result as ArrayBuffer)
    reader.readAsArrayBuffer(blob)
  })
}

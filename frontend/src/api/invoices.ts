import { apiClient } from './client'
import type { BasePaginationResponse } from '@/types'

export type InvoiceTitleType = 'personal' | 'enterprise'
export type InvoiceRequestStatus = 'pending' | 'issued' | 'rejected' | 'cancelled'
export type InvoiceOrderKind = 'payment' | 'shop'
export type InvoiceOrderScope = 'invoiceable' | 'all' | 'invoiced' | 'pending' | 'completed' | 'refunded' | 'failed'
export type InvoiceOrderState = 'invoiceable' | 'partial_invoiced' | 'pending_review' | 'invoiced' | 'not_invoiceable'

export interface InvoiceSettings {
  min_amount: number
  notice: string
}

export interface InvoiceConfig extends InvoiceSettings {
  default_notice: string
  default_notice_en: string
  max_titles_per_user: number
  max_orders_per_request: number
  max_upload_bytes: number
}

export interface InvoiceOrderItem {
  order_key: string
  order_kind: InvoiceOrderKind
  payment_order_id?: number
  shop_trade_no?: string
  order_no: string
  order_source: string
  order_type: string
  payment_type: string
  plan_name?: string
  product_name?: string
  currency: string
  pay_amount: number
  fee_rate: number
  credited_amount: number
  bonus_amount: number
  refund_amount: number
  principal_amount: number
  invoiced_amount: number
  pending_amount: number
  remaining_amount: number
  order_status: string
  invoice_status: InvoiceOrderState
  invoiceable: boolean
  ineligible_reason?: string
  provider_instance_id?: string
  created_at: string
}

export interface InvoiceTitle {
  id: number
  user_id: number
  title_type: InvoiceTitleType
  title_name: string
  tax_id: string
  email: string
  is_default: boolean
  created_at: string
  updated_at: string
}

export interface InvoiceTitleInput {
  title_type: InvoiceTitleType
  title_name: string
  tax_id?: string
  email?: string
  is_default?: boolean
}

export interface InvoiceRequestOrderInput {
  order_kind: InvoiceOrderKind
  payment_order_id?: number
  shop_trade_no?: string
  amount: number
}

export interface InvoiceCreateRequestInput {
  title_id?: number | null
  title_type: InvoiceTitleType
  title_name: string
  tax_id?: string
  recipient_email: string
  user_remark?: string
  save_title?: boolean
  items: InvoiceRequestOrderInput[]
}

export interface InvoiceRequestItem {
  id: number
  request_id: number
  order_kind: InvoiceOrderKind
  payment_order_id?: number
  shop_trade_no?: string
  order_no: string
  currency: string
  amount: number
  created_at: string
}

export interface InvoiceRequest {
  id: number
  request_no: string
  user_id: number
  user_email: string
  user_name: string
  title_id?: number
  title_type: InvoiceTitleType
  title_name: string
  tax_id: string
  recipient_email: string
  currency: string
  total_amount: number
  status: InvoiceRequestStatus
  user_remark: string
  invoice_no: string
  has_file: boolean
  file_name: string
  file_content_type?: string
  file_size: number
  download_url: string
  admin_remark: string
  reject_reason: string
  reviewed_by?: number
  reviewed_at?: string
  email_sent_at?: string
  email_error?: string
  created_at: string
  updated_at: string
  items: InvoiceRequestItem[]
}

export interface AdminInvoiceStats {
  pending_count: number
  pending_by_currency: Record<string, number>
  issued_count: number
  issued_by_currency: Record<string, number>
  rejected_count: number
  cancelled_count: number
}

export interface AdminInvoiceListResponse {
  stats: AdminInvoiceStats
  settings: InvoiceSettings
  items: InvoiceRequest[]
  total: number
  page: number
  page_size: number
}

export interface AdminInvoiceDeliveryPayload {
  invoice_no?: string
  download_url?: string
  admin_remark?: string
  send_email?: boolean
  remove_file?: boolean
  file?: File | null
}

function triggerBlobDownload(blob: Blob, fallbackName: string, contentDisposition?: string) {
  let filename = fallbackName || 'invoice.pdf'
  if (contentDisposition) {
    const utf8Match = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i)
    if (utf8Match?.[1]) {
      try {
        filename = decodeURIComponent(utf8Match[1])
      } catch {
        filename = utf8Match[1]
      }
    } else {
      const plainMatch = contentDisposition.match(/filename="?([^";]+)"?/i)
      if (plainMatch?.[1]) filename = plainMatch[1]
    }
  }
  const objectURL = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = objectURL
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  setTimeout(() => URL.revokeObjectURL(objectURL), 1000)
}

function buildDeliveryFormData(payload: AdminInvoiceDeliveryPayload): FormData {
  const fd = new FormData()
  fd.append('invoice_no', payload.invoice_no ?? '')
  fd.append('download_url', payload.download_url ?? '')
  fd.append('admin_remark', payload.admin_remark ?? '')
  if (payload.send_email !== undefined) {
    fd.append('send_email', payload.send_email ? 'true' : 'false')
  }
  if (payload.remove_file) {
    fd.append('remove_file', 'true')
  }
  if (payload.file) {
    fd.append('file', payload.file)
  }
  return fd
}

export const invoiceAPI = {
  async getConfig(): Promise<InvoiceConfig> {
    const { data } = await apiClient.get<InvoiceConfig>('/invoices/config')
    return data
  },

  async listOrders(params: {
    page?: number
    page_size?: number
    scope?: InvoiceOrderScope
    order_kind?: InvoiceOrderKind | ''
    keyword?: string
  }): Promise<BasePaginationResponse<InvoiceOrderItem>> {
    const { data } = await apiClient.get<BasePaginationResponse<InvoiceOrderItem>>('/invoices/orders', { params })
    return data
  },

  async listTitles(): Promise<InvoiceTitle[]> {
    const { data } = await apiClient.get<InvoiceTitle[]>('/invoices/titles')
    return data || []
  },

  async createTitle(payload: InvoiceTitleInput): Promise<InvoiceTitle> {
    const { data } = await apiClient.post<InvoiceTitle>('/invoices/titles', payload)
    return data
  },

  async updateTitle(id: number, payload: InvoiceTitleInput): Promise<InvoiceTitle> {
    const { data } = await apiClient.put<InvoiceTitle>(`/invoices/titles/${id}`, payload)
    return data
  },

  async deleteTitle(id: number): Promise<void> {
    await apiClient.delete(`/invoices/titles/${id}`)
  },

  async setDefaultTitle(id: number): Promise<InvoiceTitle> {
    const { data } = await apiClient.post<InvoiceTitle>(`/invoices/titles/${id}/default`)
    return data
  },

  async listRequests(params: {
    page?: number
    page_size?: number
    status?: InvoiceRequestStatus | ''
    keyword?: string
  }): Promise<BasePaginationResponse<InvoiceRequest>> {
    const { data } = await apiClient.get<BasePaginationResponse<InvoiceRequest>>('/invoices/requests', { params })
    return data
  },

  async createRequest(payload: InvoiceCreateRequestInput): Promise<InvoiceRequest> {
    const { data } = await apiClient.post<InvoiceRequest>('/invoices/requests', payload)
    return data
  },

  async cancelRequest(id: number): Promise<InvoiceRequest> {
    const { data } = await apiClient.post<InvoiceRequest>(`/invoices/requests/${id}/cancel`)
    return data
  },

  async downloadUserFile(id: number, fallbackName: string): Promise<void> {
    const response = await apiClient.get<Blob>(`/invoices/requests/${id}/file`, { responseType: 'blob' })
    triggerBlobDownload(response.data, fallbackName, response.headers?.['content-disposition'])
  },
}

export const adminInvoiceAPI = {
  async listRequests(params: {
    page?: number
    page_size?: number
    status?: InvoiceRequestStatus | ''
    keyword?: string
  }): Promise<AdminInvoiceListResponse> {
    const { data } = await apiClient.get<AdminInvoiceListResponse>('/admin/invoices', { params })
    return data
  },

  async getRequest(id: number): Promise<InvoiceRequest> {
    const { data } = await apiClient.get<InvoiceRequest>(`/admin/invoices/${id}`)
    return data
  },

  async issue(id: number, payload: AdminInvoiceDeliveryPayload): Promise<InvoiceRequest> {
    if (payload.file) {
      const { data } = await apiClient.post<InvoiceRequest>(`/admin/invoices/${id}/issue`, buildDeliveryFormData(payload), {
        headers: { 'Content-Type': undefined },
      })
      return data
    }
    const { data } = await apiClient.post<InvoiceRequest>(`/admin/invoices/${id}/issue`, {
      invoice_no: payload.invoice_no ?? '',
      download_url: payload.download_url ?? '',
      admin_remark: payload.admin_remark ?? '',
      send_email: payload.send_email ?? true,
    })
    return data
  },

  async updateDelivery(id: number, payload: AdminInvoiceDeliveryPayload): Promise<InvoiceRequest> {
    if (payload.file) {
      const { data } = await apiClient.put<InvoiceRequest>(`/admin/invoices/${id}/delivery`, buildDeliveryFormData(payload), {
        headers: { 'Content-Type': undefined },
      })
      return data
    }
    const { data } = await apiClient.put<InvoiceRequest>(`/admin/invoices/${id}/delivery`, {
      invoice_no: payload.invoice_no ?? '',
      download_url: payload.download_url ?? '',
      admin_remark: payload.admin_remark ?? '',
      send_email: payload.send_email ?? false,
      remove_file: payload.remove_file ?? false,
    })
    return data
  },

  async reject(id: number, reason: string): Promise<InvoiceRequest> {
    const { data } = await apiClient.post<InvoiceRequest>(`/admin/invoices/${id}/reject`, { reason })
    return data
  },

  async resendEmail(id: number): Promise<InvoiceRequest> {
    const { data } = await apiClient.post<InvoiceRequest>(`/admin/invoices/${id}/resend-email`)
    return data
  },

  async downloadFile(id: number, fallbackName: string): Promise<void> {
    const response = await apiClient.get<Blob>(`/admin/invoices/${id}/file`, { responseType: 'blob' })
    triggerBlobDownload(response.data, fallbackName, response.headers?.['content-disposition'])
  },

  async getSettings(): Promise<InvoiceConfig> {
    const { data } = await apiClient.get<InvoiceConfig>('/admin/invoices/settings')
    return data
  },

  async updateSettings(payload: InvoiceSettings): Promise<InvoiceSettings> {
    const { data } = await apiClient.put<InvoiceSettings>('/admin/invoices/settings', payload)
    return data
  },
}

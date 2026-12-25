import { currencySymbol } from '@/components/payment/currency'

export function formatInvoiceMoney(amount: number | null | undefined, currency = 'CNY'): string {
  const num = Number.isFinite(Number(amount)) ? Number(amount) : 0
  return `${currencySymbol(currency || 'CNY')}${num.toFixed(2)}`
}

export function formatInvoiceDateTime(iso: string | null | undefined): string {
  if (!iso) return '—'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}/${pad(date.getMonth() + 1)}/${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function formatFileSize(bytes: number | null | undefined): string {
  const n = Number(bytes || 0)
  if (n <= 0) return ''
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / (1024 * 1024)).toFixed(2)} MB`
}

export function roundMoney(value: number): number {
  if (!Number.isFinite(value)) return 0
  return Math.round((value + Number.EPSILON) * 100) / 100
}

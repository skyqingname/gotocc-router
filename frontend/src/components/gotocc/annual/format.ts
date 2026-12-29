import { getLocale } from '@/i18n'

// 年度报告里的数字、日期写法。中文用万、亿，英文用 K、M、B；日期是站点时区的日历日，只拿来排版。

const zh = () => getLocale() === 'zh'
const trim = (value: number, digits: number) => value.toFixed(digits).replace(/\.?0+$/, '')

export interface Scaled { value: string; unit: string }

export function scaled(input: string | number): Scaled {
  const value = Number(input)
  const steps: Array<[number, string]> = zh()
    ? [[1e12, '万亿'], [1e8, '亿'], [1e4, '万']]
    : [[1e12, 'T'], [1e9, 'B'], [1e6, 'M'], [1e4, 'K']]
  for (const [size, unit] of steps) {
    if (value >= size) {
      const amount = unit === 'K' ? value / 1e3 : value / size
      return { value: trim(amount, amount >= 100 ? 1 : 2), unit }
    }
  }
  return { value: Math.round(value).toLocaleString('en-US'), unit: '' }
}

export function compact(input: string | number): string {
  const { value, unit } = scaled(input)
  return unit ? (zh() ? `${value} ${unit}` : `${value}${unit}`) : value
}

export const full = (input: string | number) => Number(input).toLocaleString('en-US')
export const percent = (value: number) => `${trim(value, 1)}%`

export function toDate(day: string): Date {
  const [year, month, date] = day.split('-').map(Number) as [number, number, number]
  return new Date(year, month - 1, date)
}

export function isoDay(date: Date): string {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

export function monthDay(day: string): string {
  return new Intl.DateTimeFormat(getLocale() === 'zh' ? 'zh-CN' : 'en-US', { month: 'long', day: 'numeric' }).format(toDate(day))
}

export function yearMonthDay(day: string): string {
  const d = toDate(day.slice(0, 10))
  if (zh()) return `${d.getFullYear()} 年 ${d.getMonth() + 1} 月 ${d.getDate()} 日`
  return new Intl.DateTimeFormat('en-US', { year: 'numeric', month: 'short', day: 'numeric' }).format(d)
}

export const dotted = (day: string) => day.replace(/-/g, '.')

export function monthName(month: number, style: 'long' | 'short' = 'long'): string {
  if (zh()) return `${month} 月`
  return new Intl.DateTimeFormat('en-US', { month: style }).format(new Date(2026, month - 1, 1))
}

export function weekdayName(index: number, style: 'long' | 'short' = 'long'): string {
  // 2026-02-01 是周日，对应 0。
  return new Intl.DateTimeFormat(zh() ? 'zh-CN' : 'en-US', { weekday: style }).format(new Date(2026, 1, 1 + index))
}

export const clock = (hour: number) => `${String(hour).padStart(2, '0')}:00`
export const hourRange = (hour: number) => `${clock(hour)} ~ ${clock((hour + 1) % 24)}`

export interface Span { hours: number; minutes: number; seconds: number }
export function span(totalSeconds: number): Span {
  return { hours: Math.floor(totalSeconds / 3600), minutes: Math.floor((totalSeconds % 3600) / 60), seconds: Math.floor(totalSeconds % 60) }
}

export const latency = (ms: number) => (ms >= 1000 ? `${trim(ms / 1000, 2)} s` : `${Math.round(ms)} ms`)

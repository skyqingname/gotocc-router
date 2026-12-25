import { getLocale } from '@/i18n'
import { withCreditUnit } from '@/utils/credits'

// 福利包的时间都按站点时区显示和填写，不跟随浏览器时区；金额去掉末尾的 0。

export const formatPackAmount = (value: number): string =>
  withCreditUnit(new Intl.NumberFormat(getLocale(), { maximumFractionDigits: 2 }).format(value))

type ZonedPart = 'year' | 'month' | 'day' | 'hour' | 'minute'

function zonedParts(date: Date, timeZone: string): Record<ZonedPart, string> {
  const parts = new Intl.DateTimeFormat('en-CA', {
    timeZone, year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
  }).formatToParts(date)
  return Object.fromEntries(parts.map(part => [part.type, part.value])) as Record<ZonedPart, string>
}

/** 12-24 14:30 */
export function formatZonedShort(iso: string, timeZone: string): string {
  const { month, day, hour, minute } = zonedParts(new Date(iso), timeZone)
  return `${month}-${day} ${hour}:${minute}`
}

/** datetime-local 输入框的值：站点时区的 YYYY-MM-DDTHH:mm。 */
export function toZonedInput(iso: string, timeZone: string): string {
  const { year, month, day, hour, minute } = zonedParts(new Date(iso), timeZone)
  return `${year}-${month}-${day}T${hour}:${minute}`
}

const MINUTE_MS = 60_000

/** 把站点时区的 YYYY-MM-DDTHH:mm 还原成 RFC3339。 */
export function fromZonedInput(value: string, timeZone: string): string {
  const wall = Date.parse(`${value}:00Z`)
  const offsetAt = (time: number) => Date.parse(`${toZonedInput(new Date(time).toISOString(), timeZone)}:00Z`) - Math.floor(time / MINUTE_MS) * MINUTE_MS
  // 先按当作 UTC 的时刻取一次时差，再用修正后的时刻取一次，跨夏令时切换也对得上。
  const guess = wall - offsetAt(wall)
  return new Date(wall - offsetAt(guess)).toISOString()
}

export interface Remaining { days: number; hours: number; minutes: number; seconds: number }

export function remainingUntil(iso: string, now: number): Remaining {
  const total = Math.max(0, Math.ceil((Date.parse(iso) - now) / 1000))
  return { days: Math.floor(total / 86400), hours: Math.floor(total / 3600) % 24, minutes: Math.floor(total / 60) % 60, seconds: total % 60 }
}

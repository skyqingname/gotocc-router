import type { TeamUsageAmounts, TeamUsageBucket, TeamUsageMember, TeamUsageMetric } from '@/api/admin/teamUsage'
import { formatTeamCost } from '@/components/gotocc/team/teamFormat'
import { withCreditUnit } from '@/utils/credits'
import { formatCompactNumber, formatDateLocalInput, formatNumberLocaleString } from '@/utils/format'

// 团队看板的公共部分：指标、时段补齐和成员配色。

export const TEAM_METRICS: TeamUsageMetric[] = ['actual_cost', 'request_count', 'total_tokens']

export function formatTeamMetric(value: number, metric: TeamUsageMetric): string {
  if (value === 0) return metric === 'actual_cost' ? withCreditUnit(0) : '0'
  if (metric === 'actual_cost') return formatTeamCost(value)
  if (metric === 'total_tokens') return formatCompactNumber(value)
  return formatNumberLocaleString(Math.round(value))
}

export function formatTeamAxis(value: number, metric: TeamUsageMetric): string {
  if (metric === 'actual_cost') return withCreditUnit(Number(value.toFixed(2)))
  return formatCompactNumber(value)
}

// 八个分类色按固定顺序使用，浅色、深色各一组，都用色觉差异检查过；超出的成员并入「其他」。
const LIGHT = ['#6366f1', '#f47230', '#00b894', '#f2a600', '#ee7fac', '#008a17', '#0284c7', '#ec4647']
const DARK = ['#818cf8', '#e76624', '#00a888', '#d28e05', '#e24d8b', '#0aac23', '#338ced', '#eb6263']
export const OTHER_COLOR = { light: '#a3a3a3', dark: '#8a8580' }
export const MEMBER_SLOTS = LIGHT.length
export const slotColor = (slot: number, dark: boolean): string => (dark ? DARK : LIGHT)[slot]!

/** 颜色跟人走：同一团队里换筛选、换范围时，已经有颜色的成员不变，新进前几名的人用空出来的颜色。 */
export function assignSlots(previous: Map<number, number>, members: TeamUsageMember[]): Map<number, number> {
  const top = members.filter(member => member.actual_cost > 0 || member.request_count > 0).slice(0, MEMBER_SLOTS)
  const next = new Map<number, number>()
  for (const member of top) {
    const slot = previous.get(member.user_id)
    if (slot !== undefined) next.set(member.user_id, slot)
  }
  const taken = new Set(next.values())
  const free = Array.from({ length: MEMBER_SLOTS }, (_, slot) => slot).filter(slot => !taken.has(slot))
  for (const member of top) if (!next.has(member.user_id)) next.set(member.user_id, free.shift()!)
  return next
}

const pad = (value: number) => String(value).padStart(2, '0')

/** 范围内的全部时段；接口只返回有用量的时段。还没到的小时不列。 */
export function bucketsBetween(startDate: string, endDate: string, granularity: 'day' | 'hour'): string[] {
  const cursor = new Date(`${startDate}T00:00:00`)
  const end = new Date(`${endDate}T23:59:59`)
  const last = granularity === 'hour' ? new Date(Math.min(end.getTime(), Date.now())) : end
  const buckets: string[] = []
  while (cursor <= last) {
    const day = formatDateLocalInput(cursor)
    buckets.push(granularity === 'hour' ? `${day} ${pad(cursor.getHours())}:00` : day)
    if (granularity === 'hour') cursor.setHours(cursor.getHours() + 1)
    else cursor.setDate(cursor.getDate() + 1)
  }
  return buckets
}

export function valuesOn(buckets: string[], points: Array<Partial<TeamUsageAmounts> & Pick<TeamUsageBucket, 'bucket'>>, metric: TeamUsageMetric): number[] {
  const byBucket = new Map(points.map(point => [point.bucket, point[metric] ?? 0]))
  return buckets.map(bucket => byBucket.get(bucket) ?? 0)
}

import type { AnnualReport } from '@/api/annualReport'
import { compact, full, monthDay, percent, yearMonthDay } from './format'
import { withCreditUnit } from '@/utils/credits'

export type AchievementId =
  | 'night_frequent'
  | 'top_usage'
  | 'long_companion'
  | 'streak_master'
  | 'peak_day_burst'
  | 'cache_saver'
  | 'model_allrounder'
  | 'deep_reasoner'
  | 'weekend_builder'
  | 'media_creator'

export interface AchievementBadge {
  id: AchievementId
  unlocked: boolean
  tone: 'violet' | 'mint'
  params: Record<string, string | number>
}

export const TOTAL_ACHIEVEMENTS = 10

function isBeforeJuly(dateText: string | undefined, reportYear: number): boolean {
  if (!dateText) return false
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(dateText)
  if (!m) return false
  const year = Number(m[1])
  const month = Number(m[2])
  return year < reportYear || (year === reportYear && month <= 6)
}

// 10 项直观清晰的峰值年度成就：每项都以直白名称与真实数据规则判定，不再晦涩难懂。
export function evaluateAchievements(report: AnnualReport): AchievementBadge[] {
  const data = report.data
  if (!data) return []

  const { totals, hourly, percentiles, model_count, peak_day, weekday_vs_weekend, multimodal } = data
  const totalReq = Number(totals.requests)

  // 1. 深夜常客：22:00 至次日 05:00 使用频次高
  const nightRequests = hourly
    .filter(item => item.hour >= 22 || item.hour < 5)
    .reduce((sum, item) => sum + item.requests, 0)
  const nightShare = totalReq > 0 ? (nightRequests / totalReq) * 100 : 0
  const nightUnlocked = nightRequests >= 30 || (nightRequests >= 10 && nightShare >= 25)

  // 2. 全站前 10% 用量：Token 或请求次数超过全站 90% 活跃用户
  const bestUsagePct = Math.max(percentiles.tokens, percentiles.requests)
  const topUsageUnlocked = bestUsagePct >= 90

  // 3. 长情老朋友：上半年（6 月底前）加入或开始使用，或累计相伴满 180 天
  const companionUnlocked =
    isBeforeJuly(report.user.joined_at, report.year) ||
    isBeforeJuly(totals.first_request_date, report.year) ||
    report.user.days_since_join >= 180
  const companionDate = report.user.joined_at ? yearMonthDay(report.user.joined_at) : (totals.first_request_date ? yearMonthDay(totals.first_request_date) : '')

  // 4. 连续打卡达人：最长连续使用 >= 7 天
  const streakUnlocked = totals.longest_streak >= 7

  // 5. 单日高产冠军：单日最高请求 >= 30 次
  const peakReq = Number(peak_day.requests)
  const peakUnlocked = peakReq >= 30

  // 6. 缓存省钱高手：缓存省下满 $5 或命中率达 30%
  const cacheUnlocked = totals.cache_saved_usd >= 5 || totals.cache_hit_rate >= 30

  // 7. 多模型全能玩家：使用过 >= 4 款不同模型
  const modelsUnlocked = model_count >= 4

  // 8. 深度思考爱好者：深度思考请求 >= 20 次
  const deepUnlocked = totals.deep_thinking_requests >= 20

  // 9. 周末充电达人：周末请求满 15 次且占全年 >= 20%
  const weekTotal = weekday_vs_weekend.weekday_requests + weekday_vs_weekend.weekend_requests
  const weekendShare = weekTotal > 0 ? (weekday_vs_weekend.weekend_requests / weekTotal) * 100 : 0
  const weekendUnlocked = weekday_vs_weekend.weekend_requests >= 15 && weekendShare >= 20

  // 10. AI 绘图与视频玩家：生成过图片或视频作品
  const mediaTotal = multimodal.image_count + multimodal.video_count
  const mediaUnlocked = mediaTotal > 0

  return [
    {
      id: 'night_frequent',
      unlocked: nightUnlocked,
      tone: 'violet',
      params: { count: full(nightRequests), share: percent(nightShare) },
    },
    {
      id: 'top_usage',
      unlocked: topUsageUnlocked,
      tone: 'mint',
      params: { pct: percent(bestUsagePct), tokens: compact(totals.tokens) },
    },
    {
      id: 'long_companion',
      unlocked: companionUnlocked,
      tone: 'violet',
      params: { date: companionDate, days: full(Math.max(1, report.user.days_since_join)), year: report.year },
    },
    {
      id: 'streak_master',
      unlocked: streakUnlocked,
      tone: 'mint',
      params: { days: full(totals.longest_streak) },
    },
    {
      id: 'peak_day_burst',
      unlocked: peakUnlocked,
      tone: 'violet',
      params: { date: peak_day.date ? monthDay(peak_day.date) : '', count: full(peakReq) },
    },
    {
      id: 'cache_saver',
      unlocked: cacheUnlocked,
      tone: 'mint',
      params: { rate: percent(totals.cache_hit_rate), saved: withCreditUnit(totals.cache_saved_usd.toFixed(2)) },
    },
    {
      id: 'model_allrounder',
      unlocked: modelsUnlocked,
      tone: 'violet',
      params: { count: String(model_count) },
    },
    {
      id: 'deep_reasoner',
      unlocked: deepUnlocked,
      tone: 'mint',
      params: { count: full(totals.deep_thinking_requests) },
    },
    {
      id: 'weekend_builder',
      unlocked: weekendUnlocked,
      tone: 'violet',
      params: { count: full(weekday_vs_weekend.weekend_requests), share: percent(weekendShare) },
    },
    {
      id: 'media_creator',
      unlocked: mediaUnlocked,
      tone: 'mint',
      params: { images: full(multimodal.image_count), videos: full(multimodal.video_count), total: full(mediaTotal) },
    },
  ]
}

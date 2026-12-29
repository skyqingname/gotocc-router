<template>
  <section class="an-chapter">
    <div class="an-wrap journey">
      <div class="journey-top">
        <div class="an-rise"><AnnualDeskCalendar :target="peak.date" :start="report.period_start" /></div>
        <div class="journey-copy">
          <h2 class="an-title an-rise" :style="{ '--i': 1 }">{{ t('annualReport.journey.title', { date: monthDay(peak.date) }) }}</h2>
          <p class="an-lead an-rise" :style="{ '--i': 2 }">{{ t('annualReport.journey.treasureQuestion') }}</p>
          <p class="journey-meta an-rise" :style="{ '--i': 3 }">{{ t('annualReport.journey.lead', { requests: full(peak.requests), tokens: compact(peak.tokens) }) }}</p>
          <dl class="journey-facts an-rise" :style="{ '--i': 4 }">
            <div><dt>{{ t('annualReport.journey.peakHour') }}</dt><dd class="an-figure">{{ clock(peak.peak_hour) }}</dd></div>
            <div><dt>{{ t('annualReport.journey.peakModel') }}</dt><dd class="an-serif">{{ peak.top_model }}</dd></div>
          </dl>
        </div>
      </div>

      <!-- 365 天山脊时间轴：保留用户喜欢的像素小螃蟹在这里奔跑 -->
      <div class="an-paper ridge an-rise" :style="{ '--i': 5 }">
        <div class="ridge-head">
          <p aria-live="polite">
            <strong class="an-serif">{{ monthDay(day.date) }}</strong>
            <span v-if="day.requests > 0">{{ t('annualReport.journey.dayRead', { requests: full(day.requests), model: day.model }) }}</span>
            <span v-else class="an-soft">{{ t('annualReport.journey.dayQuiet') }}</span>
          </p>
          <div class="ridge-jumps">
            <button v-if="totals.longest_streak > 1" type="button" @click="jump(totals.longest_streak_end)">{{ t('annualReport.journey.streak', { days: totals.longest_streak }) }}</button>
            <button type="button" @click="jump(peak.date)">{{ t('annualReport.journey.peak') }}</button>
            <button v-if="totals.first_request_date" type="button" @click="jump(totals.first_request_date)">{{ t('annualReport.journey.first') }}</button>
          </div>
        </div>

        <div class="ridge-stage" data-an-drag>
          <svg viewBox="0 0 1000 150" preserveAspectRatio="none" aria-hidden="true">
            <defs>
              <linearGradient id="anRidgeBack" x1="0" y1="0" x2="1" y2="0"><stop offset="0%" stop-color="#c4f1ea" /><stop offset="55%" stop-color="#c6d8fc" /><stop offset="100%" stop-color="#d5c6fb" /></linearGradient>
              <linearGradient id="anRidgeFront" x1="0" y1="0" x2="1" y2="0"><stop offset="0%" stop-color="#3bc5b1" /><stop offset="52%" stop-color="#6c88eb" /><stop offset="100%" stop-color="#7c68e4" /></linearGradient>
            </defs>
            <rect v-if="streak" :x="streak.x" y="6" :width="streak.width" height="144" fill="#8b7af0" opacity=".16" />
            <path :d="backPath" fill="url(#anRidgeBack)" opacity=".72" />
            <path :d="frontPath" fill="url(#anRidgeFront)" />
            <line :x1="cursor * 1000" y1="0" :x2="cursor * 1000" y2="150" stroke="#5a49c4" stroke-width="2" stroke-dasharray="3 4" />
          </svg>
          <span class="ridge-runner" :style="{ left: `${cursor * 100}%`, bottom: `${day.height * 86 + 3}%` }">
            <AnnualMascot :walking="moving" :waving="!moving && day.date === peak.date" :smiling="day.date === peak.date" :mirrored="backwards" />
          </span>
          <input
            v-model.number="index"
            type="range"
            min="0"
            :max="days.length - 1"
            :aria-label="t('annualReport.journey.rail')"
            :aria-valuetext="`${monthDay(day.date)} · ${day.requests}`"
          />
        </div>
        <div class="ridge-months" aria-hidden="true"><span v-for="mark in monthMarks" :key="mark.month" :style="{ left: `${mark.left}%` }">{{ monthName(mark.month, 'short') }}</span></div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AnnualDeskCalendar from '../AnnualDeskCalendar.vue'
import AnnualMascot from '../AnnualMascot.vue'
import { useAnnual } from '../context'
import { clock, compact, full, isoDay, monthDay, monthName, toDate } from '../format'

const { t } = useI18n()
const annual = useAnnual()
const report = computed(() => annual.report.value!)
const totals = computed(() => annual.data.value.totals)
const peak = computed(() => annual.data.value.peak_day)

const days = computed(() => {
  const start = toDate(report.value.period_start)
  const end = toDate(report.value.period_end)
  const found = new Map(annual.data.value.daily.map(item => [item.date, item]))
  const top = Math.max(Number(peak.value.requests), 1)
  const count = Math.max(1, Math.round((end.getTime() - start.getTime()) / 864e5) + 1)
  return Array.from({ length: count }, (_, i) => {
    const date = isoDay(new Date(start.getFullYear(), start.getMonth(), start.getDate() + i))
    const item = found.get(date)
    const requests = Number(item?.requests ?? 0)
    return { date, requests, model: item?.top_model ?? '', height: Math.sqrt(requests / top) * .82 }
  })
})
const indexOf = (date: string) => days.value.findIndex(item => item.date === date)
const place = (i: number) => (days.value.length > 1 ? i / (days.value.length - 1) : 0)

const index = ref(indexOf(peak.value.date))
const day = computed(() => days.value[index.value]!)
const cursor = computed(() => place(index.value))

const outline = (heights: number[], base: number) =>
  `M0 150 ${heights.map((height, i) => `L${(place(i) * 1000).toFixed(1)} ${(150 - base - height * 129).toFixed(1)}`).join(' ')} L1000 150Z`
const frontPath = computed(() => outline(days.value.map(item => item.height), 3))
const backPath = computed(() => outline(days.value.map((_, i) => {
  const around = days.value.slice(Math.max(0, i - 10), i + 11)
  return around.reduce((sum, item) => sum + item.height, 0) / around.length * 1.1 + .1
}), 0))
const streak = computed(() => {
  if (totals.value.longest_streak < 2) return null
  const from = place(indexOf(totals.value.longest_streak_start)) * 1000
  return { x: from, width: place(indexOf(totals.value.longest_streak_end)) * 1000 - from }
})
const monthMarks = computed(() => days.value.flatMap((item, i) => (item.date.endsWith('-01') ? [{ month: Number(item.date.slice(5, 7)), left: place(i) * 100 }] : [])))

const moving = ref(false)
const backwards = ref(false)
let rest = 0
let frame = 0
watch(index, (next, previous) => {
  backwards.value = next < previous
  moving.value = true
  window.clearTimeout(rest)
  rest = window.setTimeout(() => { moving.value = false }, 320)
  if (Math.floor(next / 7) !== Math.floor(previous / 7)) annual.audio.playDialTick()
})

function jump(date: string) {
  cancelAnimationFrame(frame)
  const from = index.value
  const to = indexOf(date)
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) { index.value = to; return }
  const start = performance.now()
  const length = 420 + Math.abs(to - from) * 4
  const run = (now: number) => {
    const life = Math.min(1, (now - start) / length)
    index.value = Math.round(from + (to - from) * (1 - (1 - life) ** 3))
    if (life < 1) frame = requestAnimationFrame(run)
  }
  frame = requestAnimationFrame(run)
}
onBeforeUnmount(() => { window.clearTimeout(rest); cancelAnimationFrame(frame) })
</script>

<style scoped>
.journey { gap: 28px; }
.journey-top { display: grid; grid-template-columns: 320px minmax(0, 1fr); align-items: center; gap: 52px; }
.journey-copy { display: grid; gap: 14px; }
.journey-meta { font-size: 15px; color: #3c4d6b; text-shadow: var(--an-shade); }
.journey-facts { display: flex; flex-wrap: wrap; gap: 18px 48px; margin-top: 6px; }
.journey-facts dt { font-size: 13.5px; color: var(--an-fg-soft); text-shadow: var(--an-shade); }
.journey-facts dd { margin-top: 6px; font-size: 28px; font-weight: 700; line-height: 1.2; color: #4e40b4; text-shadow: var(--an-shade); overflow-wrap: anywhere; }
.ridge { padding: 18px 26px 14px; }
.ridge-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px 20px; }
.ridge-head p { display: flex; min-height: 30px; flex-wrap: wrap; align-items: baseline; gap: 2px 12px; }
.ridge-head strong { font-size: 19px; }
.ridge-jumps { display: flex; flex-wrap: wrap; gap: 8px; }
.ridge-jumps button { min-height: 34px; border: 1px solid rgb(124 106 230 / 26%); border-radius: 999px; padding: 0 14px; font-size: 13.5px; font-weight: 600; color: #4d3eb0; background-color: rgb(238 235 255 / 78%); transition: background-color 160ms; }
.ridge-jumps button:hover { background-color: rgb(216 244 238 / 92%); color: #167a6e; border-color: rgb(38 168 150 / 36%); }
.ridge-stage { position: relative; height: 126px; margin-top: 32px; }
.ridge-stage svg { height: 100%; width: 100%; overflow: visible; }
.ridge-runner { position: absolute; width: 50px; margin-left: -25px; pointer-events: none; transition: bottom 90ms linear; }
.ridge-runner :deep(.guide) { height: 37px; width: 50px; }
.ridge-stage input { position: absolute; inset: -32px 0 0; height: calc(100% + 32px); width: 100%; margin: 0; opacity: 0; cursor: ew-resize; touch-action: pan-y; }
.ridge-stage:has(input:focus-visible) { outline: 2.5px solid var(--an-accent); outline-offset: 5px; border-radius: 8px; }
.ridge-months { position: relative; height: 22px; margin-top: 6px; font-size: 12.5px; color: var(--an-ink-soft); }
.ridge-months span { position: absolute; white-space: nowrap; }
@media (max-width: 1023px) { .journey-top { grid-template-columns: minmax(0, 1fr); gap: 20px; } }
@media (max-width: 767px) { .ridge { padding: 16px; } .ridge-months span:nth-child(2n) { display: none; } .journey-facts dd { font-size: 22px; } }
</style>

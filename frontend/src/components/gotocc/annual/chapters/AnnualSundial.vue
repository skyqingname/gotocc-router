<template>
  <section class="an-chapter">
    <div class="an-wrap sundial">
      <div class="dial-side an-rise">
        <div
          ref="dialRef"
          class="dial"
          role="slider"
          tabindex="0"
          data-an-drag
          :aria-label="t('annualReport.sundial.slider')"
          aria-valuemin="0"
          aria-valuemax="23"
          :aria-valuenow="hour"
          :aria-valuetext="`${clock(hour)} · ${t('annualReport.sundial.requests', { n: full(current.requests) })}`"
          @pointerdown="grab"
          @pointermove="drag"
          @keydown="onKey"
        >
          <svg viewBox="0 0 520 520" aria-hidden="true">
            <circle class="dial-rim" cx="260" cy="260" r="246" />
            <circle class="dial-ring" cx="260" cy="260" r="196" />
            <g v-for="ray in rays" :key="ray.hour">
              <line class="dial-ray" :x1="ray.x1" :y1="ray.y1" :x2="ray.x2" :y2="ray.y2" :stroke="ray.color" :data-on="ray.hour === hour || undefined" />
              <text class="dial-mark" :x="ray.tx" :y="ray.ty" :data-on="ray.hour === hour || undefined">{{ ray.hour }}</text>
            </g>
            <polygon class="dial-shadow" points="260,82 271,134 260,250 249,134" :style="{ transform: `rotate(${turn}deg)` }" />
            <polygon class="dial-needle" points="260,82 271,134 260,250 249,134" fill="url(#needleGrad)" :style="{ transform: `rotate(${turn}deg)` }" />
            <defs>
              <linearGradient id="needleGrad" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="#28ad9a" />
                <stop offset="100%" stop-color="#6c5ad8" />
              </linearGradient>
            </defs>
          </svg>
          <div class="dial-core">
            <strong class="an-figure">{{ clock(hour) }}</strong>
            <span>{{ t('annualReport.sundial.requests', { n: full(current.requests) }) }}</span>
          </div>
        </div>
        <p class="dial-hint">{{ t('annualReport.sundial.hint') }}</p>
      </div>

      <div class="sundial-copy">
        <p class="sundial-part an-serif an-rise" :style="{ '--i': 1 }">{{ t(`annualReport.sundial.parts.${part}`) }}</p>
        <h2 class="an-title an-rise" :style="{ '--i': 2 }">{{ t(`annualReport.sundial.lines.${part}`) }}</h2>

        <div class="an-paper sundial-paper an-rise" :style="{ '--i': 3 }">
          <p class="sundial-peak an-serif">{{ t('annualReport.sundial.peak', { range: hourRange(busiest.hour), share: percent(busiestShare) }) }}</p>
          <div class="balance">
            <div class="balance-bar"><i :style="{ width: `${weekdayShare}%` }"></i></div>
            <p class="an-label">
              <span>{{ t('annualReport.sundial.weekday', { share: percent(weekdayShare) }) }}</span>
              <span>{{ t('annualReport.sundial.weekend', { share: percent(100 - weekdayShare) }) }}</span>
            </p>
            <p class="an-label">{{ t('annualReport.sundial.busiestWeekday', { day: weekdayName(split.busiest_weekday) }) }}</p>
          </div>
          <button v-if="night" type="button" class="night" @click="turnTo(Number(night.time.slice(0, 2)))">
            <span class="night-moon" aria-hidden="true"></span>
            <span>
              <strong class="an-figure">{{ night.time }}</strong>
              <span>{{ t('annualReport.sundial.night', { date: monthDay(night.date), time: night.time, model: night.model }) }}</span>
            </span>
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAnnual } from '../context'
import { clock, full, hourRange, monthDay, percent, weekdayName } from '../format'
import { daypart } from '../scenes'

const { t } = useI18n()
const { data, skyHour: hour, audio } = useAnnual()

const hourly = computed(() => {
  const byHour = new Map(data.value.hourly.map(item => [item.hour, item]))
  return Array.from({ length: 24 }, (_, h) => byHour.get(h) ?? { hour: h, requests: 0, tokens: '0' })
})
const total = computed(() => Math.max(hourly.value.reduce((sum, item) => sum + item.requests, 0), 1))
const peak = computed(() => Math.max(...hourly.value.map(item => item.requests), 1))
const busiest = computed(() => hourly.value.reduce((best, item) => (item.requests > best.requests ? item : best)))
const busiestShare = computed(() => (busiest.value.requests / total.value) * 100)
const current = computed(() => hourly.value[hour.value]!)
const part = computed(() => daypart(hour.value))
const split = computed(() => data.value.weekday_vs_weekend)
const weekdayShare = computed(() => {
  const sum = split.value.weekday_requests + split.value.weekend_requests
  return sum > 0 ? (split.value.weekday_requests / sum) * 100 : 50
})
const night = computed(() => data.value.latest_night)

const RAY_COLORS: Record<ReturnType<typeof daypart>, string> = {
  dawn: '#a796f2',
  morning: '#45c5b4',
  noon: '#2ea5a0',
  sunset: '#8a7be8',
  dusk: '#6a5cc9',
  midnight: '#45408e',
}
const rays = computed(() =>
  hourly.value.map(item => {
    const rad = ((item.hour * 15 + 90) * Math.PI) / 180
    const inner = 104
    const outer = inner + 16 + Math.sqrt(item.requests / peak.value) * 68
    const mark = 221
    return {
      hour: item.hour,
      x1: 260 + Math.cos(rad) * inner, y1: 260 + Math.sin(rad) * inner,
      x2: 260 + Math.cos(rad) * outer, y2: 260 + Math.sin(rad) * outer,
      tx: 260 + Math.cos(rad) * mark, ty: 260 + Math.sin(rad) * mark,
      color: RAY_COLORS[daypart(item.hour)],
    }
  }),
)

const turn = ref(hour.value * 15 + 180)
function turnTo(next: number) {
  if (next === hour.value) return
  const delta = ((next - hour.value + 36) % 24) - 12
  turn.value += delta * 15
  hour.value = next
  audio.playDialTick()
}

const dialRef = ref<HTMLElement | null>(null)
function hourAt(event: PointerEvent) {
  const box = dialRef.value!.getBoundingClientRect()
  const angle = (Math.atan2(event.clientX - box.left - box.width / 2, box.top + box.height / 2 - event.clientY) * 180) / Math.PI
  return ((Math.round((angle + 180) / 15) % 24) + 24) % 24
}
function grab(event: PointerEvent) {
  dialRef.value!.setPointerCapture(event.pointerId)
  turnTo(hourAt(event))
}
function drag(event: PointerEvent) {
  if (dialRef.value!.hasPointerCapture(event.pointerId)) turnTo(hourAt(event))
}
function onKey(event: KeyboardEvent) {
  const step = { ArrowRight: 1, ArrowUp: 1, ArrowLeft: -1, ArrowDown: -1 }[event.key]
  if (!step) return
  event.preventDefault()
  turnTo((hour.value + step + 24) % 24)
}
</script>

<style scoped>
.sundial { grid-template-columns: minmax(0, 1.05fr) minmax(0, 1fr); align-items: center; gap: 52px; }
.dial-side { display: grid; justify-items: center; gap: 12px; }
.dial {
  position: relative; aspect-ratio: 1; width: min(100%, 56vh, 510px); border-radius: 50%; cursor: grab; touch-action: none; user-select: none;
  background-color: #fbfdff; background-image: var(--an-fiber), radial-gradient(circle at 32% 24%, #ffffff, #f2f8fa 56%, #e1eef4);
  box-shadow:
    inset 0 2px 3px rgb(255 255 255 / 95%),
    inset 0 -14px 32px rgb(120 130 206 / 18%),
    0 0 0 7px rgb(198 192 248 / 68%),
    0 0 0 9px rgb(124 106 230 / 32%),
    0 34px 62px -24px rgb(54 62 126 / 38%);
  transform: perspective(1100px) rotateX(calc(6deg - var(--py, 0) * 2deg)) rotateY(calc(var(--px, 0) * 3deg));
}
.dial:active { cursor: grabbing; }
.dial svg { height: 100%; width: 100%; }
.dial-rim, .dial-ring { fill: none; stroke: rgb(118 112 204 / 26%); stroke-width: 1.4; }
.dial-ring { stroke-dasharray: 2 7; }
.dial-ray { stroke-width: 14; stroke-linecap: round; opacity: .82; transition: opacity 200ms, stroke-width 200ms; }
.dial-ray[data-on] { stroke-width: 20; opacity: 1; }
.dial-mark { font-family: var(--an-serif); font-size: 16px; font-weight: 600; fill: #5a678a; text-anchor: middle; dominant-baseline: central; }
.dial-mark[data-on] { font-size: 22px; fill: #5e4ec6; }
.dial-needle, .dial-shadow { transform-origin: 260px 260px; transition: transform 420ms cubic-bezier(.3, 1.35, .5, 1); }
.dial-shadow { fill: rgb(62 66 124 / 22%); filter: blur(4px); transition-duration: 620ms; translate: 5px 8px; }
.dial-core { position: absolute; inset: 32%; display: grid; place-content: center; border-radius: 50%; text-align: center; color: var(--an-ink); background-image: radial-gradient(circle at 38% 28%, #ffffff, #edf6f8); box-shadow: 0 8px 20px -8px rgb(74 86 146 / 34%), inset 0 1px 0 #ffffff; }
.dial-core strong { font-size: clamp(24px, 3vw, 36px); }
.dial-core span { margin-top: 6px; font-size: 13px; color: var(--an-ink-soft); }
.dial-hint { margin-top: 14px; font-size: 13.5px; color: var(--an-fg-soft); text-shadow: var(--an-shade); }
.sundial-copy { display: grid; gap: 14px; }
.sundial-part { font-size: 18px; font-weight: 600; color: var(--an-fg-soft); text-shadow: var(--an-shade); }
.sundial-copy .an-title { font-size: clamp(28px, 3.3vw, 44px); }
.sundial-paper { display: grid; gap: 20px; margin-top: 6px; padding: 24px 26px; }
.sundial-peak { font-size: 17.5px; font-weight: 600; }
.balance { display: grid; gap: 8px; }
.balance-bar { height: 12px; overflow: hidden; border-radius: 999px; background-image: linear-gradient(90deg, #9d8df4, #7161da); }
.balance-bar i { display: block; height: 100%; border-right: 3px solid #fafdff; background-image: linear-gradient(90deg, #4cd3be, #25a795); }
.balance p { display: flex; justify-content: space-between; }
.night {
  display: flex; align-items: center; gap: 18px; border-radius: 14px; padding: 17px 20px; text-align: left; color: #f4f8ff;
  background-image: linear-gradient(122deg, #27255c 0%, #443f8f 56%, #2c8a92 100%);
  box-shadow: inset 0 1px 0 rgb(214 236 255 / 30%), 0 14px 26px -14px rgb(34 38 92 / 64%);
  transition: filter 200ms, transform 200ms;
}
.night:hover { filter: brightness(1.08); transform: translateY(-1px); }
.night > span:last-child { display: grid; gap: 5px; }
.night strong { font-size: 28px; color: #bdf6ea; }
.night-moon { height: 34px; width: 34px; flex: none; border-radius: 50%; box-shadow: inset -10px -4px 0 0 #d9ecff; rotate: 14deg; filter: drop-shadow(0 0 12px rgb(196 232 255 / 72%)); }
@media (max-width: 1023px) { .sundial { grid-template-columns: minmax(0, 1fr); gap: 24px; } .dial { width: min(100%, 400px); } }
@media (max-width: 767px) { .dial { width: min(calc(100% - 24px), 330px); margin-top: 10px; } .dial-mark { font-size: 18px; } .sundial-paper { padding: 20px; } }
@media (prefers-reduced-motion: reduce) { .dial-needle, .dial-shadow { transition: none; } }
</style>

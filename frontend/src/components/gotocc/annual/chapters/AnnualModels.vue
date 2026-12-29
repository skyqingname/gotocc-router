<template>
  <section class="an-chapter">
    <div class="an-wrap models">
      <div class="models-head">
        <h2 class="an-title an-rise">{{ t('annualReport.models.title', { count: data.model_count }) }}</h2>
        <p class="an-lead an-rise" :style="{ '--i': 1 }">{{ t('annualReport.models.lead', { top: models[0]!.name }) }}</p>
      </div>

      <div class="models-sky">
        <div class="constellation an-rise" :style="{ '--i': 2 }">
          <svg viewBox="0 0 100 60" preserveAspectRatio="none" aria-hidden="true">
            <polyline :points="path" />
          </svg>
          <button
            v-for="(model, index) in models"
            :key="model.name"
            type="button"
            class="star"
            :aria-pressed="selected === index"
            :data-flip="SPOTS[index]!.flip || undefined"
            :style="{ left: `${SPOTS[index]!.x}%`, top: `${(SPOTS[index]!.y / 60) * 100}%`, '--size': `${sizes[index]}px`, '--i': index }"
            @click="select(index)"
          >
            <span class="star-body" aria-hidden="true"><svg viewBox="0 0 36 36"><path d="M18 0C19.5 13 23 16.5 36 18 23 19.5 19.5 23 18 36 16.5 23 13 19.5 0 18 13 16.5 16.5 13 18 0Z" /></svg></span>
            <span class="star-name">{{ model.name }}</span>
          </button>
        </div>

        <article class="an-paper bond-card an-rise" :style="{ '--i': 3 }" aria-live="polite">
          <div :key="active.name" class="bond-inner">
            <p class="an-label">{{ t('annualReport.models.rank', { n: selected + 1 }) }}</p>
            <h3 class="an-serif">{{ active.name }}</h3>
            <p class="bond-met">{{ t('annualReport.models.firstUsed', { date: monthDay(active.first_used) }) }}</p>
            <dl>
              <div><dt>{{ t('annualReport.models.requests') }}</dt><dd>{{ full(active.requests) }}</dd></div>
              <div><dt>{{ t('annualReport.models.tokens') }}</dt><dd>{{ compact(active.tokens) }}</dd></div>
              <div v-if="active.avg_ttft_ms > 0"><dt>{{ t('annualReport.models.ttft') }}</dt><dd>{{ full(active.avg_ttft_ms) }} ms</dd></div>
              <div v-if="active.cache_hit_rate > 0"><dt>{{ t('annualReport.models.cache') }}</dt><dd>{{ percent(active.cache_hit_rate) }}</dd></div>
            </dl>
          </div>
        </article>
      </div>

      <ol class="quarters an-rise" :style="{ '--i': 4 }">
        <li v-for="q in quarters" :key="q.quarter" :data-empty="!q.top_model || undefined">
          <span class="quarter-name">{{ t(`annualReport.models.quarters.q${q.quarter}`) }}</span>
          <strong class="an-serif">{{ q.top_model || t('annualReport.models.emptyQuarter') }}</strong>
          <span v-if="q.top_model" class="quarter-count">{{ t('annualReport.models.quarterMeta', { requests: full(q.requests), count: q.model_count }) }}</span>
        </li>
      </ol>

      <ul class="telemetry an-rise" :style="{ '--i': 5 }">
        <li v-if="totals.deep_thinking_requests > 0"><strong class="an-figure">{{ full(totals.deep_thinking_requests) }}</strong><span>{{ t('annualReport.models.thinking') }}</span></li>
        <li v-if="totals.fastest_ttft_ms > 0"><strong class="an-figure">{{ full(totals.fastest_ttft_ms) }} ms</strong><span>{{ t('annualReport.models.fastest') }}</span></li>
        <li v-if="totals.total_duration_seconds > 0"><strong class="an-figure">{{ duration }}</strong><span>{{ t('annualReport.models.duration') }}</span></li>
      </ul>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAnnual } from '../context'
import { compact, full, monthDay, percent, span } from '../format'

const { t } = useI18n()
const { data, audio } = useAnnual()
const totals = computed(() => data.value.totals)
const models = computed(() => data.value.top_models.slice(0, 5))
const selected = ref(0)
const active = computed(() => models.value[selected.value]!)

const SPOTS = [{ x: 46, y: 25, flip: false }, { x: 73, y: 13, flip: true }, { x: 20, y: 13, flip: false }, { x: 66, y: 48, flip: false }, { x: 15, y: 46, flip: false }]
const ORDER = [4, 2, 0, 1, 3]
const path = computed(() => ORDER.filter(i => i < models.value.length).map(i => `${SPOTS[i]!.x},${SPOTS[i]!.y}`).join(' '))
const sizes = computed(() => {
  const top = Number(models.value[0]!.requests)
  return models.value.map(item => Math.round(24 + 38 * Math.sqrt(Number(item.requests) / Math.max(top, 1))))
})
function select(index: number) {
  selected.value = index
  audio.playStarChime(index)
}

const quarters = computed(() => {
  const found = new Map(data.value.model_quarters.map(item => [item.quarter, item]))
  return [1, 2, 3, 4].map(quarter => found.get(quarter) ?? { quarter, top_model: '', requests: '0', model_count: 0 })
})
const duration = computed(() => {
  const { hours, minutes, seconds } = span(data.value.totals.total_duration_seconds)
  return hours > 0 ? t('annualReport.models.hours', { h: full(hours), m: minutes }) : t('annualReport.models.minutes', { m: minutes, s: seconds })
})
</script>

<style scoped>
.models { gap: 22px; }
.models-sky { display: grid; grid-template-columns: minmax(0, 1fr) 320px; align-items: center; gap: 36px; }
.constellation { position: relative; height: clamp(240px, 34vh, 340px); }
.constellation > svg { position: absolute; inset: 0; height: 100%; width: 100%; overflow: visible; }
.constellation polyline { fill: none; stroke: rgb(180 242 238 / 65%); stroke-width: 1.4; stroke-dasharray: 5 6; }
.star { position: absolute; display: flex; min-height: 44px; align-items: center; gap: 10px; transform: translate(-22px, -50%); color: #eef7ff; }
.star[data-flip] { flex-direction: row-reverse; transform: translate(calc(-100% + 22px), -50%); }
.star-body { display: grid; height: 44px; width: 44px; flex: none; place-items: center; }
.star-body svg { height: var(--size); width: var(--size); flex: none; fill: #b8f2ea; filter: drop-shadow(0 0 12px rgb(138 232 232 / 85%)); animation: star-glow 3.4s calc(var(--i) * -.8s) ease-in-out infinite alternate; transition: fill 200ms; }
@keyframes star-glow { from { transform: scale(.88) rotate(-3deg); } to { transform: scale(1.06) rotate(4deg); } }
.star[aria-pressed='true'] .star-body svg { fill: #ffffff; filter: drop-shadow(0 0 22px #a494ff); }
.star-name { max-width: 16em; border-radius: 999px; padding: 3px 10px; font-size: 14px; font-weight: 600; line-height: 1.35; text-align: left; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; text-shadow: var(--an-shade); transition: background-color 200ms, color 200ms; }
.star:hover .star-name { background-color: rgb(186 244 238 / 20%); }
.star[aria-pressed='true'] .star-name { color: #242654; background-color: #d8f8f2; text-shadow: none; }
.bond-card { padding: 24px 26px; }
.bond-inner { animation: bond-in 480ms var(--an-ease) both; }
@keyframes bond-in { from { opacity: 0; transform: translateY(10px); } }
.bond-card h3 { margin-top: 4px; font-size: 22px; font-weight: 700; line-height: 1.3; overflow-wrap: anywhere; }
.bond-met { margin-top: 6px; color: #229889; font-weight: 500; }
.bond-card dl { display: grid; gap: 10px; margin-top: 16px; border-top: 1px dashed var(--an-line); padding-top: 14px; }
.bond-card dl div { display: flex; justify-content: space-between; gap: 12px; }
.bond-card dt { color: var(--an-ink-soft); }
.bond-card dd { font-weight: 700; }
.quarters {
  display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); overflow: hidden;
  border: 1px solid rgb(206 236 250 / 28%); border-radius: 14px; backdrop-filter: blur(12px);
  background-image: linear-gradient(90deg, rgb(64 188 172 / 34%), rgb(96 154 226 / 34%) 38%, rgb(124 106 230 / 38%) 70%, rgb(68 58 142 / 52%));
}
.quarters li { display: grid; align-content: start; gap: 3px; padding: 14px 18px; }
.quarters li + li { border-left: 1px solid rgb(214 240 252 / 22%); }
.quarters strong { font-size: 16.5px; line-height: 1.35; overflow-wrap: anywhere; }
.quarter-name, .quarter-count { font-size: 13px; color: #dbeeff; }
.quarters li[data-empty] { opacity: .68; }
.telemetry { display: flex; flex-wrap: wrap; gap: 14px 52px; }
.telemetry li { display: grid; gap: 5px; }
.telemetry strong { font-size: 27px; color: #b8f6ec; text-shadow: var(--an-shade); }
.telemetry span { font-size: 13.5px; color: var(--an-fg-soft); text-shadow: var(--an-shade); }
@media (max-width: 1023px) { .models-sky { grid-template-columns: minmax(0, 1fr); gap: 20px; } }
@media (max-width: 767px) {
  .quarters { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .quarters li:nth-child(3) { border-left: 0; }
  .quarters li:nth-child(n + 3) { border-top: 1px solid rgb(214 240 252 / 22%); }
  .constellation { height: 268px; }
  .star, .star[data-flip] { flex-direction: column; gap: 2px; transform: translate(-50%, -44%); }
  .star-name { max-width: 134px; padding: 2px 8px; font-size: 11.5px; text-align: center; }
}
@media (prefers-reduced-motion: reduce) { .star-body svg, .bond-inner { animation: none; } }
</style>

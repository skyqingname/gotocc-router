<template>
  <section class="an-chapter">
    <div class="an-wrap compute">
      <div class="compute-top">
        <div class="compute-sum">
          <h2 class="an-lead an-serif an-rise">{{ t('annualReport.compute.lead') }}</h2>
          <p class="compute-total an-figure an-rise" :style="{ '--i': 1 }"><AnnualCount :value="totals.tokens" /><em>Token</em></p>
          <p class="compute-requests an-serif an-rise" :style="{ '--i': 2 }">{{ t('annualReport.compute.requests', { requests: full(totals.requests), days: totals.active_days }) }}</p>
          <ul class="compute-parts an-rise" :style="{ '--i': 3 }">
            <li v-for="part in parts" :key="part.key" :title="full(part.value)"><i :style="{ backgroundColor: part.color }"></i><span>{{ t(`annualReport.compute.parts.${part.key}`) }}</span><b>{{ compact(part.value) }}</b></li>
          </ul>
          <p class="compute-scale an-rise" :style="{ '--i': 4 }">{{ metaphor }}</p>
        </div>

        <article class="an-paper bill an-rise" :style="{ '--i': 3 }">
          <h3 class="an-serif">{{ t('annualReport.compute.bill.title') }}</h3>
          <template v-if="totals.cache_saved_usd > 0">
            <p class="an-label mt-4">{{ t('annualReport.compute.bill.saved') }}</p>
            <p class="bill-saved an-figure">{{ money(totals.cache_saved_usd) }}</p>
          </template>
          <p v-else class="bill-none an-serif">{{ t('annualReport.compute.bill.none') }}</p>
          <div class="bill-row">
            <svg class="bill-ring" viewBox="0 0 84 84" aria-hidden="true">
              <circle cx="42" cy="42" r="34" pathLength="100" />
              <circle cx="42" cy="42" r="34" pathLength="100" :style="{ '--rate': totals.cache_hit_rate }" />
            </svg>
            <p><strong class="an-figure">{{ percent(totals.cache_hit_rate) }}</strong><span class="an-label">{{ t('annualReport.compute.bill.rate') }}</span></p>
          </div>
          <p class="bill-note">{{ t('annualReport.compute.bill.note', { read: compact(totals.cache_read_tokens) }) }}</p>
        </article>
      </div>

      <div class="ribbon an-rise" :style="{ '--i': 5 }">
        <div class="ribbon-bars">
          <button
            v-for="month in months"
            :key="month.month"
            type="button"
            :aria-pressed="month.month === selected"
            :aria-label="t('annualReport.compute.month', { month: monthName(month.month), requests: full(month.requests), tokens: compact(month.tokens) })"
            :style="{ '--h': month.height, '--i': month.month }"
            @mouseenter="select(month.month)"
            @focus="select(month.month)"
            @click="select(month.month)"
          >
            <span class="ribbon-column"><span v-if="month.month === selected" class="ribbon-spark" aria-hidden="true"></span><i></i></span>
            <span class="ribbon-label">{{ monthName(month.month, 'short') }}</span>
          </button>
        </div>
        <p class="ribbon-read an-serif" aria-live="polite">
          <template v-if="Number(current.requests) > 0">{{ t('annualReport.compute.monthRead', { month: monthName(current.month), requests: full(current.requests), tokens: compact(current.tokens) }) }}<span class="an-tag">{{ current.top_model }}</span></template>
          <template v-else>{{ t('annualReport.compute.monthEmpty', { month: monthName(current.month) }) }}</template>
        </p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AnnualCount from '../AnnualCount.vue'
import { useAnnual } from '../context'
import { compact, full, monthName, percent } from '../format'
import { withCreditUnit } from '@/utils/credits'

const { t } = useI18n()
const { data, audio } = useAnnual()
const totals = computed(() => data.value.totals)
const money = (value: number) => withCreditUnit(value.toFixed(2))

const parts = computed(() => [
  { key: 'input', value: totals.value.input_tokens, color: '#6b8ef0' },
  { key: 'output', value: totals.value.output_tokens, color: '#8a76ee' },
  { key: 'cacheWrite', value: totals.value.cache_creation_tokens, color: '#58c7b8' },
  { key: 'cacheRead', value: totals.value.cache_read_tokens, color: '#219b8c' },
])

const metaphor = computed(() => {
  const output = Number(totals.value.output_tokens)
  const books = output / 880_000
  const lines = compact(Math.max(1, Math.round(output / 10)))
  if (books >= 1) return t('annualReport.compute.scaleNovel', { books: books >= 10 ? full(Math.round(books)) : books.toFixed(1), lines })
  return t('annualReport.compute.scaleLines', { lines })
})

const months = computed(() => {
  const byMonth = new Map(data.value.monthly.map(item => [item.month, item]))
  const peak = Math.max(...data.value.monthly.map(item => Number(item.tokens)), 1)
  return Array.from({ length: 12 }, (_, i) => {
    const item = byMonth.get(i + 1) ?? { month: i + 1, requests: '0', tokens: '0', top_model: '' }
    return { ...item, height: Number(item.tokens) > 0 ? Math.max(.08, Number(item.tokens) / peak) : .03 }
  })
})
const busiest = computed(() => months.value.reduce((best, item) => (Number(item.tokens) > Number(best.tokens) ? item : best)))
const selected = ref(busiest.value.month)
const current = computed(() => months.value[selected.value - 1]!)
function select(month: number) {
  if (selected.value === month) return
  selected.value = month
  audio.playDialTick()
}
</script>

<style scoped>
.compute { gap: 30px; }
.compute-top { display: grid; grid-template-columns: minmax(0, 1.35fr) minmax(280px, 340px); align-items: center; gap: 40px; }
.compute-sum { display: grid; gap: 16px; }
.compute-total {
  font-size: clamp(58px, 8.2vw, 120px);
  background-image: linear-gradient(135deg, #5e4ec6 8%, #4879d6 52%, #1d9a8c 95%);
  background-clip: text; -webkit-background-clip: text; color: transparent;
}
.compute-total em { margin-left: .12em; font-style: normal; font-size: .27em; font-weight: 700; color: #546482; -webkit-text-fill-color: #546482; }
.compute-requests { font-size: clamp(19px, 1.9vw, 25px); font-weight: 600; color: var(--an-ink); text-shadow: var(--an-shade); }
.compute-parts { display: flex; flex-wrap: wrap; gap: 10px; }
.compute-parts li {
  display: inline-flex; align-items: center; gap: 8px; border: 1px solid rgb(255 255 255 / 80%); border-radius: 999px; padding: 6px 14px;
  font-size: 13.5px; color: var(--an-ink); background-color: rgb(252 254 255 / 78%); backdrop-filter: blur(10px);
  box-shadow: 0 6px 16px -10px rgb(74 86 146 / 24%);
}
.compute-parts i { height: 9px; width: 9px; border-radius: 50%; }
.compute-parts b { font-weight: 700; }
.compute-scale { max-width: 34em; font-size: 15px; color: #3f506e; text-shadow: var(--an-shade); }

.bill {
  padding: 26px 26px 28px;
  border-radius: 16px 16px 6px 6px;
  transform: rotate(1.2deg);
  mask: radial-gradient(circle 6px at 8px 100%, transparent 5.5px, #000 6px) bottom left / 16px 12px repeat-x, linear-gradient(#000, #000) top / 100% calc(100% - 6px) no-repeat;
}
.bill h3 { font-size: 19px; font-weight: 700; padding-bottom: 12px; border-bottom: 1px dashed var(--an-line); }
.bill-saved { margin-top: 6px; font-size: 46px; color: #1b9385; }
.bill-none { margin-top: 16px; color: var(--an-ink-soft); }
.bill-row { display: flex; align-items: center; gap: 16px; margin-top: 18px; }
.bill-row p { display: grid; gap: 2px; }
.bill-row strong { font-size: 27px; color: var(--an-ink); }
.bill-ring { height: 68px; width: 68px; flex: none; transform: rotate(-90deg); }
.bill-ring circle { fill: none; stroke-width: 8; stroke-linecap: round; }
.bill-ring circle:first-child { stroke: rgb(124 106 230 / 16%); }
.bill-ring circle:last-child { stroke: #25ac99; stroke-dasharray: calc(var(--rate, 0) * 1) 100; transition: stroke-dasharray 900ms var(--an-ease); }
.bill-note { margin-top: 16px; border-top: 1px dashed var(--an-line); padding-top: 12px; font-size: 13px; color: var(--an-ink-soft); }

.ribbon { display: grid; gap: 12px; }
.ribbon-bars { display: grid; grid-template-columns: repeat(12, minmax(0, 1fr)); height: 146px; align-items: end; gap: 10px; }
.ribbon-bars button { display: grid; height: 100%; grid-template-rows: minmax(0, 1fr) auto; justify-items: center; gap: 8px; }
.ribbon-column { position: relative; display: flex; height: 100%; width: 100%; align-items: flex-end; justify-content: center; }
.ribbon-column i {
  display: block; width: 100%; height: calc(var(--h) * 86%); border-radius: 10px 10px 4px 4px;
  background-image: linear-gradient(180deg, rgb(146 132 242 / 78%), rgb(70 194 176 / 72%));
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 62%);
  transform-origin: bottom; animation: bar-grow 760ms calc(var(--i) * 45ms + 240ms) var(--an-ease) both;
  transition: filter 200ms, transform 200ms;
}
.ribbon-bars button[aria-pressed='true'] i {
  background-image: linear-gradient(180deg, #7462df, #24ab98);
  box-shadow: 0 10px 22px -8px rgb(92 80 184 / 52%);
}
.ribbon-spark {
  position: absolute; bottom: calc(var(--h) * 86% + 8px); height: 10px; width: 10px; border-radius: 50%;
  background-image: radial-gradient(circle, #ffffff, #6f5de0 58%, transparent);
  box-shadow: 0 0 14px rgb(116 98 224 / 75%);
  animation: spark-bob 2.2s ease-in-out infinite alternate;
}
@keyframes bar-grow { from { opacity: 0; transform: scaleY(0); } }
@keyframes spark-bob { from { transform: translateY(0); } to { transform: translateY(-5px); } }
.ribbon-label { font-size: 13px; font-weight: 600; color: #475878; text-shadow: var(--an-shade); }
.ribbon-read { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; min-height: 30px; font-size: 15px; color: var(--an-ink); text-shadow: var(--an-shade); }
@media (max-width: 1023px) { .compute-top { grid-template-columns: minmax(0, 1fr); gap: 24px; } .bill { transform: none; } }
@media (max-width: 767px) { .ribbon-bars { gap: 4px; height: 120px; } .ribbon-label { font-size: 11px; } }
</style>

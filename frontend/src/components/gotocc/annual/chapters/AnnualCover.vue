<template>
  <section class="an-chapter">
    <div class="cover">
      <p class="cover-ghost an-figure" aria-hidden="true">{{ report.year }}</p>
      <div class="cover-copy">
        <p class="cover-eyebrow an-rise">{{ t('annualReport.cover.eyebrow', { site: report.site_name }) }}</p>
        <h1 class="cover-title">
          <span class="cover-year an-figure an-rise" :style="{ '--i': 1 }">{{ report.year }}</span>
          <span v-if="locale === 'zh'" class="cover-name an-serif an-rise" :style="{ '--i': 2 }"><span v-for="(ch, ci) in Array.from(t('annualReport.cover.name'))" :key="ci">{{ ch }}</span></span>
          <span v-else class="cover-name an-serif an-rise" data-latin :style="{ '--i': 2 }">{{ t('annualReport.cover.name') }}</span>
        </h1>
        <p class="cover-meet an-serif an-rise" :style="{ '--i': 3 }">{{ t('annualReport.cover.firstMeet', { date: fullDate(report.user.joined_at) }) }}</p>
        <p class="cover-lead an-rise" :style="{ '--i': 4 }">{{ t('annualReport.cover.lead', { name: report.user.display_name }) }}</p>
        <div class="cover-actions an-rise" :style="{ '--i': 5 }">
          <AnnualKeycap class="cover-enter" data-tint="violet" data-lit @click="enter">
            <b>{{ t('annualReport.cover.openBtn', { year: report.year }) }}</b>
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6" /></svg>
          </AnnualKeycap>
        </div>
        <p v-if="report.is_partial_year" class="cover-asof an-rise" :style="{ '--i': 6 }">
          {{ t('annualReport.cover.asOf', { date: dotted(report.period_end) }) }}
          <button type="button" :disabled="annual.refreshing.value" @click="annual.refresh()">{{ annual.refreshing.value ? t('annualReport.cover.refreshing') : t('annualReport.cover.refresh') }}</button>
        </p>
        <div v-if="annual.years.value.length > 1" class="cover-years an-rise" :style="{ '--i': 7 }" role="group" :aria-label="t('annualReport.cover.years')">
          <button v-for="year in annual.years.value" :key="year" type="button" :aria-pressed="year === report.year" @click="annual.selectYear(year)">{{ year }}</button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import AnnualKeycap from '../AnnualKeycap.vue'
import { useAnnual } from '../context'
import { dotted, toDate } from '../format'

const { t, locale } = useI18n()
const annual = useAnnual()
const report = computed(() => annual.report.value!)

function fullDate(iso: string): string {
  const d = toDate(iso)
  if (locale.value === 'zh') return `${d.getFullYear()} 年 ${d.getMonth() + 1} 月 ${d.getDate()} 日`
  return new Intl.DateTimeFormat('en-US', { year: 'numeric', month: 'long', day: 'numeric' }).format(d)
}

function enter() {
  window.setTimeout(() => annual.next(), 140)
}
</script>

<style scoped>
.cover { position: relative; display: grid; min-height: 100%; align-items: center; padding: 12px clamp(24px, 7.5vw, 120px) 28px; overflow: hidden; }
.cover-ghost {
  position: absolute; left: 26%; top: 4%; font-size: clamp(210px, 44vw, 680px); color: rgb(255 255 255 / 38%); white-space: nowrap; pointer-events: none;
  transform: translate3d(calc(var(--px, 0) * -14px), calc(var(--py, 0) * -9px), 0) rotate(-6deg);
}
.cover-copy { position: relative; display: grid; gap: 20px; justify-items: start; transform: translate3d(calc(var(--px, 0) * 6px), calc(var(--py, 0) * 4px), 0); }
.cover-eyebrow {
  display: inline-flex; align-items: center; gap: 10px; font-size: 13.5px; font-weight: 600; letter-spacing: .16em; text-transform: uppercase; color: #5648b8;
}
.cover-eyebrow::before { content: ''; height: 1.5px; width: 26px; background-image: linear-gradient(90deg, #7c6ae6, #2bb5a2); }
.cover-title { display: flex; align-items: flex-end; gap: clamp(14px, 2vw, 28px); }
.cover-year {
  padding: .04em .04em .06em 0; font-size: clamp(102px, 16.5vw, 240px); letter-spacing: -.045em;
  background-image: linear-gradient(148deg, #6b58d8 4%, #5e79dc 48%, #26a896 96%);
  background-clip: text; -webkit-background-clip: text; color: transparent;
}
.cover-name {
  display: inline-flex; flex-direction: column; align-items: center; gap: .18em;
  padding: 0 0 .34em clamp(12px, 1.4vw, 20px); border-left: 1.5px solid rgb(124 106 230 / 32%);
  font-size: clamp(20px, 2.4vw, 34px); font-weight: 700; line-height: 1.05; color: #363e66;
}
.cover-name[data-latin] { flex-direction: row; border-left: 0; padding-left: 0; letter-spacing: .04em; }
.cover-meet { font-size: clamp(18px, 1.9vw, 25px); font-weight: 600; color: #1f2b46; text-shadow: var(--an-shade); }
.cover-lead { font-size: clamp(15px, 1.3vw, 17px); color: #475878; text-shadow: var(--an-shade); }
.cover-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 18px; margin-top: 6px; }
.cover-enter { --k-wall: 10px; --k-in: 5px; --k-round: 16px; }
.cover-enter :deep(.an-key-face) { min-height: 58px; padding: 8px 30px; font-size: 17px; letter-spacing: .04em; }
.cover-enter svg { height: 20px; width: 20px; }
.cover-asof { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; font-size: 13px; color: #52627f; text-shadow: var(--an-shade); }
.cover-asof button { text-decoration: underline; text-underline-offset: 3px; color: #4e41b0; }
.cover-years { display: flex; flex-wrap: wrap; gap: 8px; }
.cover-years button { min-height: 36px; border: 1px solid rgb(124 106 230 / 28%); border-radius: 999px; padding: 0 15px; font-size: 14px; font-weight: 600; background-color: rgb(255 255 255 / 70%); }
.cover-years button[aria-pressed='true'] { color: #ffffff; border-color: transparent; background-image: linear-gradient(120deg, #7c6ae6, #32b5a4); }
@media (max-width: 767px) {
  .cover { align-content: center; padding: 14px 20px 24px; }
  .cover-ghost { left: -6%; top: 10%; font-size: 230px; }
  .cover-copy { gap: 16px; }
  .cover-enter :deep(.an-key-face) { min-height: 52px; padding: 8px 24px; font-size: 16px; }
}
</style>

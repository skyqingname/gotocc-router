<template>
  <section class="an-chapter">
    <!-- 揭晓前的进度条加载仪式：加载满 100% 后优雅弹出今年获得的年度成就 -->
    <Transition name="an-page" mode="out-in">
      <div v-if="!revealed" key="ritual" class="an-wrap ritual">
        <div class="an-paper ritual-card">
          <span class="ritual-orb" aria-hidden="true"></span>
          <p class="ritual-step an-serif" aria-live="polite">{{ stepLabel }}</p>
          <div class="ritual-bar" role="progressbar" :aria-valuenow="progress" aria-valuemin="0" aria-valuemax="100">
            <i :style="{ width: `${progress}%` }"></i>
          </div>
          <p class="ritual-pct an-figure">{{ progress }}%</p>
        </div>
      </div>

      <!-- 进度条加载满后优雅弹出：年度称号翻转卡 + 清晰直观的年度峰值成就墙 -->
      <div v-else key="revealed" class="an-wrap persona">
        <div class="card-col an-rise">
          <div class="card-frame" data-an-keepsake>
            <div class="card-3d" :data-flipped="flipped || undefined">
              <article class="an-paper face front" :aria-hidden="flipped">
                <div class="face-art">
                  <img :src="artUrl(report.year, 'poster-horizon')" alt="" />
                  <div class="face-art-veil"></div>
                  <span class="face-year an-figure">{{ report.year }}</span>
                  <span class="face-badge">{{ t('annualReport.persona.unlockedPill', { unlocked: unlockedList.length, total: TOTAL_ACHIEVEMENTS }) }}</span>
                </div>
                <div class="face-body">
                  <h2 class="an-serif">{{ t(`annualReport.personas.${persona.code}.title`) }}</h2>
                  <p class="face-line">{{ t(`annualReport.personas.${persona.code}.line`) }}</p>
                  <dl class="bars">
                    <div v-for="metric in METRICS" :key="metric" :data-primary="metric === persona.primary_metric || undefined">
                      <dt>{{ t(`annualReport.metrics.${metric}`) }}</dt>
                      <dd><span class="bar"><i :style="{ width: `${data.percentiles[metric]}%` }"></i></span><b>{{ percent(data.percentiles[metric]) }}</b></dd>
                    </div>
                  </dl>
                  <p class="an-label bars-note">{{ t('annualReport.persona.percentileNote') }}</p>
                </div>
              </article>

              <article class="an-paper face back" :aria-hidden="!flipped">
                <div class="back-note">
                  <p class="back-salute an-serif">{{ t('annualReport.persona.back.salute', { name: report.user.display_name }) }}</p>
                  <p>{{ t('annualReport.persona.back.first', { date: monthDay(data.totals.first_request_date), model: data.totals.first_request_model }) }}</p>
                  <p>{{ t('annualReport.persona.back.peak', { date: monthDay(data.peak_day.date), requests: full(data.peak_day.requests) }) }}</p>
                  <p>{{ t('annualReport.persona.back.closing', { days: data.totals.active_days }) }}</p>
                  <p class="back-thanks">{{ t('annualReport.persona.back.thanks') }}</p>
                </div>
                <div class="back-foot">
                  <p class="back-sign an-serif">{{ t('annualReport.persona.back.sign', { site: report.site_name, year: report.year }) }}</p>
                  <AnnualGiftBox v-if="hasGift" />
                </div>
              </article>
            </div>
          </div>
          <button type="button" class="card-turn" :data-pulse="!flipped || undefined" @click="flip">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 12a8 8 0 0 1 14-5.3L20 9M20 4v5h-5M20 12a8 8 0 0 1-14 5.3L4 15M4 20v-5h5" /></svg>
            <span>{{ flipped ? t('annualReport.persona.toFront') : t('annualReport.persona.toBack') }}</span>
            <i v-if="!flipped" class="turn-dot" aria-hidden="true"></i>
          </button>
        </div>

        <div class="persona-side">
          <div class="persona-head an-rise" :style="{ '--i': 1 }">
            <p class="persona-kicker">{{ t('annualReport.persona.kicker', { year: report.year }) }}</p>
            <h2 class="an-title">{{ t(`annualReport.personas.${persona.code}.title`) }}</h2>
            <p class="an-lead">{{ t('annualReport.persona.beat', { metric: t(`annualReport.metrics.${persona.primary_metric}`), pct: percent(data.percentiles[persona.primary_metric]) }) }}</p>
          </div>

          <section class="an-paper ach-box an-rise" :style="{ '--i': 2 }">
            <div class="ach-head">
              <div>
                <h3 class="an-serif">{{ t('annualReport.persona.achTitle', { unlocked: unlockedList.length, total: TOTAL_ACHIEVEMENTS }) }}</h3>
                <p class="an-label">{{ t('annualReport.persona.achLead') }}</p>
              </div>
              <button type="button" class="ach-all" @click="galleryOpen = true">{{ t('annualReport.persona.viewAll', { total: TOTAL_ACHIEVEMENTS }) }}</button>
            </div>
            <ul v-if="shownBadges.length" class="ach-grid">
              <li v-for="(item, idx) in shownBadges" :key="item.id" class="ach-item an-rise" :data-tone="item.tone" :style="{ '--i': idx + 3 }">
                <span class="ach-dot" aria-hidden="true"></span>
                <div class="ach-copy">
                  <div class="ach-row">
                    <strong>{{ t(`annualReport.achievements.${item.id}.title`) }}</strong>
                    <em>{{ t(`annualReport.achievements.${item.id}.tag`) }}</em>
                  </div>
                  <span>{{ t(`annualReport.achievements.${item.id}.summary`, item.params) }}</span>
                </div>
              </li>
            </ul>
            <p v-else class="an-label ach-empty">{{ t('annualReport.persona.achEmpty') }}</p>
          </section>
        </div>
      </div>
    </Transition>

    <!-- 全部 10 项成就图鉴弹窗 -->
    <Teleport to="#an-modals">
      <Transition name="an-modal">
        <div v-if="galleryOpen" class="an-modal" @click.self="galleryOpen = false">
          <div class="an-paper gallery" role="dialog" aria-modal="true" :aria-label="t('annualReport.persona.galleryTitle', { total: TOTAL_ACHIEVEMENTS })">
            <button type="button" class="an-close" :aria-label="t('annualReport.common.close')" @click="galleryOpen = false"><Icon name="x" size="md" /></button>
            <h3 class="an-serif">{{ t('annualReport.persona.galleryTitle', { total: TOTAL_ACHIEVEMENTS }) }}</h3>
            <p class="an-label mt-1">{{ t('annualReport.persona.gallerySub', { unlocked: unlockedList.length, total: TOTAL_ACHIEVEMENTS }) }}</p>
            <ul class="gallery-grid">
              <li v-for="item in allBadges" :key="item.id" :data-unlocked="item.unlocked || undefined" :data-tone="item.tone">
                <div class="gallery-top">
                  <div class="gallery-title">
                    <strong>{{ t(`annualReport.achievements.${item.id}.title`) }}</strong>
                    <em>{{ t(`annualReport.achievements.${item.id}.tag`) }}</em>
                  </div>
                  <span class="gallery-state">{{ item.unlocked ? t('annualReport.persona.unlocked') : t('annualReport.persona.locked') }}</span>
                </div>
                <p>{{ item.unlocked ? t(`annualReport.achievements.${item.id}.summary`, item.params) : t(`annualReport.achievements.${item.id}.rule`, item.params) }}</p>
              </li>
            </ul>
          </div>
        </div>
      </Transition>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AnnualMetric } from '@/api/annualReport'
import Icon from '@/components/icons/Icon.vue'
import AnnualGiftBox from '../AnnualGiftBox.vue'
import { evaluateAchievements, TOTAL_ACHIEVEMENTS } from '../achievements'
import { useAnnual } from '../context'
import { artUrl } from '../editions'
import { full, monthDay, percent } from '../format'

const { t } = useI18n()
const annual = useAnnual()
const report = computed(() => annual.report.value!)
const data = computed(() => annual.data.value)
const persona = computed(() => data.value.persona)
const METRICS: AnnualMetric[] = ['days', 'requests', 'tokens', 'models']

const allBadges = computed(() => evaluateAchievements(report.value))
const unlockedList = computed(() => allBadges.value.filter(item => item.unlocked))
const shownBadges = computed(() => unlockedList.value.slice(0, 6))

const flipped = ref(false)
const galleryOpen = ref(false)
const hasGift = computed(() => report.value.easter_egg.enabled && (report.value.easter_egg.eligible || report.value.easter_egg.claimed))

// 弹出前的进度条加载仪式
const progress = ref(0)
const revealed = ref(false)
const stepLabel = computed(() => {
  if (progress.value < 38) return t('annualReport.persona.loading.step1', { year: report.value.year })
  if (progress.value < 76) return t('annualReport.persona.loading.step2')
  return t('annualReport.persona.loading.step3')
})

let frame = 0
let doneTimer = 0
onMounted(() => {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    progress.value = 100
    revealed.value = true
    return
  }
  const duration = 1700
  const start = performance.now()
  const tick = (now: number) => {
    const ratio = Math.min(1, (now - start) / duration)
    const eased = 1 - (1 - ratio) ** 2.6
    progress.value = Math.round(eased * 100)
    if (ratio < 1) {
      frame = requestAnimationFrame(tick)
    } else {
      doneTimer = window.setTimeout(() => {
        revealed.value = true
        annual.audio.playSuccessFanfare()
      }, 220)
    }
  }
  frame = requestAnimationFrame(tick)
})
onBeforeUnmount(() => {
  cancelAnimationFrame(frame)
  window.clearTimeout(doneTimer)
})

function flip() {
  flipped.value = !flipped.value
  annual.audio.playPaperFlip()
}
</script>

<style scoped>
/* 加载进度条仪式 */
.ritual { place-items: center; align-content: center !important; }
.ritual-card { display: grid; width: min(460px, 100%); justify-items: center; gap: 18px; padding: 38px 36px; text-align: center; animation: an-emerge 360ms var(--an-ease) both; }
.ritual-orb {
  height: 52px; width: 52px; border-radius: 50%;
  background-image: linear-gradient(135deg, #8b7af0, #38c5b1);
  box-shadow: 0 0 32px rgb(124 106 230 / 42%);
  animation: ritual-pulse 1.1s ease-in-out infinite alternate;
}
@keyframes ritual-pulse { from { transform: scale(.9); opacity: .78; } to { transform: scale(1.08); opacity: 1; } }
.ritual-step { font-size: 19px; font-weight: 700; color: var(--an-ink); }
.ritual-bar { height: 10px; width: 100%; overflow: hidden; border-radius: 999px; background-color: rgb(124 106 230 / 15%); }
.ritual-bar i { display: block; height: 100%; border-radius: 999px; background-image: linear-gradient(90deg, #7c6ae6, #32b8a5); box-shadow: 0 0 14px rgb(50 184 165 / 55%); transition: width 60ms linear; }
.ritual-pct { font-size: 26px; background-image: linear-gradient(125deg, #6452cf, #219f8e); background-clip: text; -webkit-background-clip: text; color: transparent; }

/* 成就揭晓主体 */
.persona { grid-template-columns: minmax(290px, 366px) minmax(0, 1fr); align-items: center; gap: 40px; }
.card-col { display: grid; justify-items: center; gap: 12px; }
.card-frame { width: 100%; perspective: 1400px; }
.card-3d { position: relative; display: grid; transform-style: preserve-3d; transition: transform 820ms var(--an-ease); }
.card-3d[data-flipped] { transform: rotateY(180deg); }
.face { grid-area: 1 / 1; backface-visibility: hidden; -webkit-backface-visibility: hidden; overflow: hidden; }
.front { padding: 14px; }
.face-art { position: relative; aspect-ratio: 1.48; overflow: hidden; border-radius: 12px; }
.face-art img { height: 100%; width: 100%; object-fit: cover; object-position: 50% 42%; }
.face-art-veil { position: absolute; inset: 0; background-image: linear-gradient(180deg, rgb(66 56 138 / 12%), transparent 46%, rgb(34 44 82 / 46%)); }
.face-year { position: absolute; left: 14px; bottom: 10px; font-size: 22px; color: #ffffff; text-shadow: 0 2px 12px rgb(24 30 66 / 65%); }
.face-badge { position: absolute; right: 12px; top: 12px; border-radius: 999px; padding: 3px 10px; font-size: 12px; font-weight: 600; color: #2b3556; background-color: rgb(252 254 255 / 88%); backdrop-filter: blur(8px); }
.face-body { display: grid; gap: 10px; padding: 16px 10px 8px; }
.face-body h2 { font-size: 26px; font-weight: 700; color: var(--an-ink); }
.face-line { font-size: 14px; color: var(--an-ink-soft); }
.bars { display: grid; gap: 8px; margin-top: 6px; border-top: 1px dashed var(--an-line); padding-top: 12px; }
.bars div { display: grid; grid-template-columns: 74px minmax(0, 1fr); align-items: center; gap: 10px; font-size: 13px; }
.bars dt { color: var(--an-ink-soft); }
.bars div[data-primary] dt { font-weight: 700; color: #5a49c4; }
.bars dd { display: grid; grid-template-columns: minmax(0, 1fr) 46px; align-items: center; gap: 8px; }
.bars b { text-align: right; font-weight: 700; }
.bar { height: 8px; overflow: hidden; border-radius: 999px; background-color: rgb(124 106 230 / 14%); }
.bar i { display: block; height: 100%; border-radius: 999px; background-image: linear-gradient(90deg, #48c9b4, #7c6ae6); }
.bars div[data-primary] .bar i { background-image: linear-gradient(90deg, #24a896, #5e4ec6); }
.bars-note { margin-top: 2px; font-size: 12px; }

.back { display: flex; flex-direction: column; justify-content: space-between; gap: 18px; padding: 26px; transform: rotateY(180deg); }
.back-note { display: grid; gap: 12px; font-family: "Kaiti SC", "STKaiti", "KaiTi", Georgia, serif; font-size: 16.5px; line-height: 1.9; color: #2b3858; background-image: repeating-linear-gradient(180deg, transparent 0 30px, rgb(124 106 230 / 12%) 30px 31px); }
.back-salute { font-weight: 700; }
.back-foot { display: grid; gap: 12px; }
.back-sign { text-align: right; font-size: 14px; color: var(--an-ink-soft); }
.back-thanks { font-weight: 700; color: #493ca8; }
.card-turn {
  position: relative;
  display: inline-flex;
  min-height: 42px;
  align-items: center;
  gap: 8px;
  border-radius: 999px;
  padding: 0 20px;
  font-size: 14px;
  font-weight: 600;
  color: #4a3eb0;
  background-color: rgb(252 254 255 / 84%);
  border: 1px solid rgb(124 106 230 / 26%);
  transition: transform 200ms var(--an-ease), background-color 200ms, box-shadow 200ms, filter 200ms;
}
.card-turn:hover { background-color: #ffffff; }
.card-turn svg { height: 15px; width: 15px; }
/* 翻转前持续脉冲光环 + 扫光提醒点击查看背面寄语与小礼物 */
.card-turn[data-pulse] {
  color: #ffffff;
  border-color: rgb(255 255 255 / 44%);
  background-image: linear-gradient(120deg, #7c6ae6 0%, #32b5a4 100%);
  box-shadow: 0 10px 26px -10px rgb(86 76 196 / 62%);
  animation: turn-bob 2.2s ease-in-out infinite;
  overflow: visible;
}
.card-turn[data-pulse]:hover { filter: brightness(1.06); transform: translateY(-2px); }
.card-turn[data-pulse]::before {
  content: '';
  position: absolute;
  inset: -3px;
  border-radius: 999px;
  border: 2px solid rgb(124 106 230 / 62%);
  animation: turn-ring 1.9s cubic-bezier(.16, 1, .3, 1) infinite;
  pointer-events: none;
}
.card-turn[data-pulse]::after {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: 999px;
  background-image: linear-gradient(110deg, transparent 22%, rgb(255 255 255 / 48%) 50%, transparent 78%);
  background-size: 220% 100%;
  animation: turn-shimmer 2.4s ease-in-out infinite;
  pointer-events: none;
}
.turn-dot {
  height: 8px;
  width: 8px;
  border-radius: 50%;
  background-color: #ffffff;
  box-shadow: 0 0 10px #ffffff, 0 0 18px #7ef3df;
  animation: turn-blink 1.2s ease-in-out infinite alternate;
}
@keyframes turn-bob {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-3px); }
}
@keyframes turn-ring {
  0% { transform: scale(.98); opacity: .88; }
  100% { transform: scale(1.16, 1.46); opacity: 0; }
}
@keyframes turn-shimmer {
  0%, 35% { background-position: 140% 0; }
  85%, 100% { background-position: -80% 0; }
}
@keyframes turn-blink {
  from { transform: scale(.8); opacity: .7; }
  to { transform: scale(1.22); opacity: 1; }
}

.persona-side { display: grid; gap: 18px; }
.persona-head { display: grid; gap: 8px; }
.persona-kicker { font-size: 15px; font-weight: 600; color: #5446ba; }

.ach-box { display: grid; gap: 16px; padding: 22px 24px; }
.ach-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; }
.ach-head h3 { font-size: 19px; font-weight: 700; color: var(--an-ink); }
.ach-all { border: 1px solid rgb(124 106 230 / 28%); border-radius: 999px; padding: 5px 14px; font-size: 13px; font-weight: 600; color: #5242b8; background-color: rgb(242 239 255 / 86%); transition: background-color 160ms; }
.ach-all:hover { background-color: rgb(220 247 241 / 92%); color: #167c70; border-color: rgb(38 168 150 / 36%); }
.ach-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 11px; }
.ach-item { display: flex; align-items: flex-start; gap: 10px; border-radius: 12px; padding: 12px 14px; border: 1px solid rgb(124 106 230 / 16%); background-color: rgb(246 248 255 / 78%); }
.ach-item[data-tone='mint'] { border-color: rgb(38 168 150 / 22%); background-color: rgb(236 250 247 / 80%); }
.ach-dot { margin-top: 6px; height: 9px; width: 9px; flex: none; border-radius: 50%; background-color: #7c6ae6; box-shadow: 0 0 10px rgb(124 106 230 / 50%); }
.ach-item[data-tone='mint'] .ach-dot { background-color: #24a896; box-shadow: 0 0 10px rgb(36 168 150 / 50%); }
.ach-copy { display: grid; gap: 3px; min-width: 0; flex: 1; }
.ach-row { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.ach-row strong { font-size: 14.5px; font-weight: 700; color: var(--an-ink); }
.ach-row em { font-style: normal; border-radius: 999px; padding: 1px 8px; font-size: 11px; font-weight: 600; color: #5242b8; background-color: rgb(124 106 230 / 11%); white-space: nowrap; }
.ach-item[data-tone='mint'] .ach-row em { color: #167c70; background-color: rgb(36 168 150 / 12%); }
.ach-copy span { font-size: 12.5px; color: var(--an-ink-soft); line-height: 1.48; }
.ach-empty { padding: 8px 0; }

/* 全部 10 项成就弹窗 */
.gallery { width: min(760px, 100%); max-height: 84dvh; overflow: auto; padding: 28px 30px; }
.gallery h3 { font-size: 23px; font-weight: 700; padding-right: 40px; }
.gallery-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; margin-top: 18px; }
.gallery-grid li { display: grid; gap: 6px; border-radius: 12px; padding: 14px 16px; border: 1px solid rgb(124 106 230 / 14%); background-color: rgb(242 246 250 / 68%); opacity: .66; }
.gallery-grid li[data-unlocked] { opacity: 1; background-color: rgb(244 242 255 / 88%); border-color: rgb(124 106 230 / 32%); }
.gallery-grid li[data-unlocked][data-tone='mint'] { background-color: rgb(232 250 246 / 90%); border-color: rgb(36 168 150 / 34%); }
.gallery-top { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.gallery-title { display: flex; align-items: center; gap: 7px; flex-wrap: wrap; }
.gallery-title strong { font-size: 14.5px; color: var(--an-ink); }
.gallery-title em { font-style: normal; border-radius: 999px; padding: 1px 7px; font-size: 11px; font-weight: 600; color: var(--an-ink-soft); background-color: rgb(124 106 230 / 10%); }
.gallery-state { flex: none; border-radius: 999px; padding: 1px 9px; font-size: 11.5px; font-weight: 600; color: var(--an-ink-soft); background-color: rgb(118 128 164 / 14%); }
.gallery-grid li[data-unlocked] .gallery-state { color: #167c70; background-color: rgb(206 246 236 / 95%); }
.gallery-grid p { font-size: 12.5px; color: var(--an-ink-soft); line-height: 1.5; }

@media (max-width: 1023px) { .persona { grid-template-columns: minmax(0, 1fr); gap: 26px; } .card-frame { max-width: 390px; } }
@media (max-width: 639px) { .ach-grid, .gallery-grid { grid-template-columns: minmax(0, 1fr); } .gallery { padding: 22px 18px; } }
</style>

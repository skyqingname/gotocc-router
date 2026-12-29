<template>
  <section class="an-chapter">
    <div class="an-wrap studio">
      <div class="easel an-rise">
        <button type="button" class="easel-sheet" data-an-keepsake :aria-label="t('annualReport.poster.enlarge')" :aria-busy="drawing" @click="enlarged = true">
          <canvas ref="canvasRef" :width="POSTER_WIDTH" :height="POSTER_HEIGHT"></canvas>
        </button>
      </div>

      <div class="studio-copy">
        <h2 class="an-title an-rise" :style="{ '--i': 1 }">{{ t('annualReport.poster.title') }}</h2>
        <p class="an-lead an-rise" :style="{ '--i': 2 }">{{ t('annualReport.poster.lead') }}</p>
        <div class="an-paper studio-panel an-rise" :style="{ '--i': 3 }">
          <fieldset>
            <legend class="an-serif">{{ t('annualReport.poster.style') }}</legend>
            <div class="styles">
              <button v-for="item in STYLES" :key="item" type="button" :aria-pressed="style === item" :data-style="item" @click="choose(item)">
                <i aria-hidden="true"></i>
                <span>{{ t(`annualReport.poster.styles.${item}`) }}</span>
              </button>
            </div>
          </fieldset>
          <fieldset>
            <legend class="an-serif">{{ t('annualReport.poster.show') }}</legend>
            <div class="toggles">
              <button v-for="item in choices" :key="item" type="button" role="switch" :aria-checked="shown[item]" @click="toggle(item)">
                <Icon v-if="shown[item]" name="check" size="xs" :stroke-width="3" />
                {{ t(`annualReport.poster.fields.${item}`) }}
              </button>
            </div>
          </fieldset>
          <label v-if="report.invite_code" class="invite">
            <input v-model="withInvite" type="checkbox" @change="annual.audio.playDialTick()" />
            <span><b>{{ t('annualReport.poster.invite') }}</b><span class="an-label">{{ t('annualReport.poster.inviteHint') }}</span></span>
          </label>
        </div>
        <div class="studio-actions an-rise" :style="{ '--i': 4 }">
          <AnnualKeycap data-tint="violet" :disabled="drawing" @click="download"><Icon name="download" size="sm" /><b>{{ t('annualReport.poster.download') }}</b></AnnualKeycap>
          <AnnualKeycap v-if="canShare" data-tint="mint" :disabled="drawing" @click="share"><Icon name="upload" size="sm" /><b>{{ t('annualReport.poster.share') }}</b></AnnualKeycap>
          <button type="button" class="studio-replay" @click="annual.goTo('cover')">{{ t('annualReport.poster.replay') }}</button>
        </div>
        <p v-if="failure" role="alert" class="studio-failure">{{ failure }}</p>
      </div>
    </div>

    <Teleport to="#an-modals">
      <Transition name="an-modal">
        <div v-if="enlarged" class="an-modal" @click="enlarged = false">
          <div ref="viewerRef" class="viewer" role="dialog" aria-modal="true" tabindex="-1" :aria-label="t('annualReport.poster.enlarge')" @click.stop>
            <img :src="preview" alt="" />
            <button type="button" class="an-close viewer-close" :aria-label="t('annualReport.common.close')" @click="enlarged = false"><Icon name="x" size="md" /></button>
          </div>
        </div>
      </Transition>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { saveAs } from 'file-saver'
import QRCode from 'qrcode'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useDialogFocus } from '@/composables/useDialogFocus'
import { withCreditUnit } from '@/utils/credits'
import AnnualKeycap from '../AnnualKeycap.vue'
import { evaluateAchievements, TOTAL_ACHIEVEMENTS } from '../achievements'
import { useAnnual } from '../context'
import { compact, full, percent } from '../format'
import { POSTER_HEIGHT, POSTER_WIDTH, renderPoster, type PosterStat, type PosterStyle } from '../poster'

const { t, locale } = useI18n()
const annual = useAnnual()
const report = computed(() => annual.report.value!)
const data = computed(() => annual.data.value)
const unlockedCount = computed(() => evaluateAchievements(report.value).filter(item => item.unlocked).length)

const STYLES: PosterStyle[] = ['gallery', 'ticket', 'exlibris']
const style = ref<PosterStyle>('gallery')
const withInvite = ref(false)

type ToggleKey = 'name' | PosterStat
const shown = reactive<Record<ToggleKey, boolean>>({
  name: true, tokens: true, requests: true, days: true, saved: false, model: true, night: false,
})
const choices = computed<ToggleKey[]>(() => {
  const list: ToggleKey[] = ['name', 'tokens', 'requests', 'days']
  if (data.value.top_models.length) list.push('model')
  if (data.value.totals.cache_saved_usd > 0) list.push('saved')
  if (data.value.latest_night) list.push('night')
  return list
})

const qrUrl = computed(() => {
  const origin = window.location.origin
  if (withInvite.value && report.value.invite_code) return `${origin}/register?aff=${encodeURIComponent(report.value.invite_code)}`
  return `${origin}/annual-report/${report.value.year}`
})

const canvasRef = ref<HTMLCanvasElement | null>(null)
const drawing = ref(true)
const failure = ref('')
const enlarged = ref(false)
const preview = ref('')
const viewerRef = ref<HTMLElement | null>(null)
useDialogFocus(() => enlarged.value, viewerRef, () => { enlarged.value = false })

const canShare = typeof navigator !== 'undefined' && typeof navigator.share === 'function' && typeof navigator.canShare === 'function'

function choose(next: PosterStyle) {
  style.value = next
  annual.audio.playDialTick()
}
function toggle(key: ToggleKey) {
  shown[key] = !shown[key]
  annual.audio.playDialTick()
}

function buildStats(): Array<{ key: PosterStat; label: string; value: string }> {
  const { totals, top_models, latest_night } = data.value
  const map: Record<PosterStat, string> = {
    tokens: compact(totals.tokens),
    requests: full(totals.requests),
    days: t('annualReport.poster.daysValue', { n: totals.active_days }),
    saved: withCreditUnit(totals.cache_saved_usd.toFixed(2)),
    model: top_models[0]?.name ?? '',
    night: latest_night?.time ?? '',
  }
  return (['tokens', 'requests', 'days', 'model', 'saved', 'night'] as PosterStat[])
    .filter(key => shown[key] && map[key])
    .map(key => ({ key, label: t(`annualReport.poster.fields.${key}`), value: map[key] }))
}

let ticket = 0
async function paint() {
  const canvas = canvasRef.value
  if (!canvas) return
  const current = ++ticket
  drawing.value = true
  failure.value = ''
  try {
    const qr = document.createElement('canvas')
    await QRCode.toCanvas(qr, qrUrl.value, { width: 220, margin: 1, color: { dark: '#243050', light: '#ffffff' } })
    const persona = data.value.persona
    await renderPoster(canvas, {
      report: report.value,
      data: data.value,
      style: style.value,
      showName: shown.name,
      stats: buildStats(),
      personaTitle: t(`annualReport.personas.${persona.code}.title`),
      personaLine: t(`annualReport.personas.${persona.code}.line`),
      rankLine: t('annualReport.persona.beat', { metric: t(`annualReport.metrics.${persona.primary_metric}`), pct: percent(data.value.percentiles[persona.primary_metric]) }),
      achievementLine: t('annualReport.persona.unlockedPill', { unlocked: unlockedCount.value, total: TOTAL_ACHIEVEMENTS }),
      yearTitle: t('annualReport.cover.name'),
      ticketSubtitle: t('annualReport.poster.ticketSub', { year: report.value.year }),
      journeyLabel: t('annualReport.poster.journeyLabel'),
      rhythmLabel: t('annualReport.poster.rhythm'),
      qrCaption: t('annualReport.poster.qrCaption', { year: report.value.year }),
      qrFooter: `${report.value.site_name} · ${report.value.year}`,
      qr,
    })
    if (current === ticket) preview.value = canvas.toDataURL('image/png')
  } catch {
    if (current === ticket) failure.value = t('annualReport.poster.failed')
  } finally {
    if (current === ticket) drawing.value = false
  }
}

function toBlob(): Promise<Blob> {
  return new Promise((resolve, reject) => canvasRef.value!.toBlob(blob => (blob ? resolve(blob) : reject(new Error('empty'))), 'image/png'))
}
async function download() {
  try { saveAs(await toBlob(), `${report.value.site_name}-${report.value.year}-${style.value}.png`) }
  catch { failure.value = t('annualReport.poster.failed') }
}
async function share() {
  try {
    const file = new File([await toBlob()], `${report.value.site_name}-${report.value.year}.png`, { type: 'image/png' })
    if (navigator.canShare({ files: [file] })) await navigator.share({ files: [file], title: t('annualReport.poster.shareTitle', { year: report.value.year }) })
    else await download()
  } catch (cause) {
    if ((cause as { name?: string }).name !== 'AbortError') failure.value = t('annualReport.poster.failed')
  }
}

watch([style, withInvite, locale, () => ({ ...shown })], () => { void paint() })
onMounted(() => { void paint() })
</script>

<style scoped>
.studio { grid-template-columns: minmax(250px, 340px) minmax(0, 1fr); align-items: center; gap: 48px; }
.easel { position: relative; display: grid; justify-items: center; }
.easel-sheet {
  position: relative; width: 100%; max-height: min(68dvh, 590px); aspect-ratio: 9 / 16; overflow: hidden; border-radius: 20px;
  border: 1px solid rgb(255 255 255 / 72%);
  box-shadow: 0 28px 60px -24px rgb(64 74 140 / 42%), 0 0 0 1px rgb(124 106 230 / 16%);
  transition: transform 420ms var(--an-ease);
}
.easel-sheet:hover { transform: translateY(-4px) scale(1.01); }
.easel-sheet canvas { height: 100%; width: 100%; display: block; }
.easel-secret {
  position: absolute; right: -12px; bottom: 16px; display: grid; height: 42px; width: 42px; place-items: center; border-radius: 50%;
  color: #ffffff; background-image: linear-gradient(135deg, #8b7af0, #34bfa8);
  box-shadow: 0 0 22px rgb(124 106 230 / 60%); animation: star-pulse 2.2s ease-in-out infinite alternate;
}
.easel-secret svg { height: 20px; width: 20px; }
@keyframes star-pulse { from { transform: scale(.94); } to { transform: scale(1.08); } }

.studio-copy { display: grid; gap: 16px; }
.studio-panel { display: grid; gap: 20px; padding: 24px 26px; }
fieldset { display: grid; gap: 10px; }
legend { font-size: 16px; font-weight: 700; color: var(--an-ink); }
.styles { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
.styles button { display: grid; gap: 8px; border: 1.5px solid rgb(124 106 230 / 16%); border-radius: 13px; padding: 7px 7px 9px; font-size: 13.5px; font-weight: 600; color: var(--an-ink); background-color: rgb(246 249 253 / 78%); transition: border-color 180ms, background-color 180ms, transform 180ms; }
.styles button:hover { transform: translateY(-1px); border-color: rgb(124 106 230 / 42%); }
.styles button[aria-pressed='true'] { border-color: #6f5de0; background-color: rgb(238 235 255 / 92%); color: #483aa8; }
.styles i { display: block; height: 44px; border-radius: 8px; }
.styles button[data-style='gallery'] i { background-image: linear-gradient(160deg, #b8aaf6, #94dce0 55%, #eef9f8); }
.styles button[data-style='ticket'] i { background-image: linear-gradient(180deg, #7c6ae6 0 28%, #f8fbff 28% 100%); box-shadow: inset 0 0 0 1px rgb(124 106 230 / 22%); }
.styles button[data-style='exlibris'] i { background-image: linear-gradient(170deg, #27255c, #3d5b8e 60%, #38a89d); }

.toggles { display: flex; flex-wrap: wrap; gap: 8px; }
.toggles button { display: inline-flex; min-height: 36px; align-items: center; gap: 6px; border: 1px solid rgb(124 106 230 / 24%); border-radius: 999px; padding: 0 14px; font-size: 13.5px; color: var(--an-ink-soft); background-color: rgb(255 255 255 / 72%); transition: background-color 160ms, color 160ms, border-color 160ms; }
.toggles button[aria-checked='true'] { border-color: transparent; font-weight: 600; color: #ffffff; background-image: linear-gradient(120deg, #7c6ae6, #32b5a4); }

.invite { display: flex; align-items: flex-start; gap: 10px; border-top: 1px dashed var(--an-line); padding-top: 16px; cursor: pointer; }
.invite input { margin-top: 3px; height: 18px; width: 18px; accent-color: #6b59d8; }
.invite span { display: grid; gap: 2px; }
.studio-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 14px 18px; }
.studio-replay { min-height: 44px; padding: 0 8px; font-size: 14px; color: var(--an-fg-soft); text-decoration: underline; text-underline-offset: 4px; }
.studio-failure { font-size: 14px; color: #c0394d; }

.viewer { position: relative; max-height: 92dvh; }
.viewer img { max-height: 90dvh; max-width: 90vw; border-radius: 16px; box-shadow: 0 36px 80px rgb(20 26 60 / 60%); }
.viewer-close { background-color: rgb(255 255 255 / 90%); }
@media (max-width: 1023px) { .studio { grid-template-columns: minmax(0, 1fr); gap: 26px; } .easel-sheet { max-width: 310px; } }
@media (max-width: 639px) { .studio-panel { padding: 20px; } .styles { gap: 8px; } }
</style>

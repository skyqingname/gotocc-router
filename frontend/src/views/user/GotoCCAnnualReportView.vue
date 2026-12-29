<template>
  <div v-if="!isCustomer" class="an" :data-tone="tone" @touchstart.passive="onTouchStart" @touchend.passive="onTouchEnd">
    <DepthStage :year="stageYear" :scene="scene" :sky="sky" :tone="tone" :starry="starry" />

    <template v-if="report">
      <AnnualHeader :year="report.year" :site-name="report.site_name" has-letter @letter="modal = 'letter'" />
      <main class="min-h-0" :inert="modal !== null || undefined">
        <Transition name="an-page" mode="out-in">
          <component :is="CHAPTERS[chapter]" :key="`${report.year}-${chapter}`" />
        </Transition>
      </main>
      <AnnualFooter :chapters="chapters" :index="index" @go="go" />
      <p class="sr-only" aria-live="polite">{{ t(`annualReport.chapters.${chapter}`) }}</p>
    </template>

    <template v-else>
      <AnnualHeader :year="stageYear" :site-name="appStore.siteName" :has-letter="false" />
      <main class="grid place-items-center p-6">
        <div v-if="failure" class="an-paper opening" role="alert">
          <span class="opening-orb" aria-hidden="true"></span>
          <p class="an-serif">{{ failure }}</p>
          <AnnualKeycap data-tint="violet" @click="open"><b>{{ t('annualReport.common.retry') }}</b></AnnualKeycap>
        </div>
        <div v-else class="opening" role="status">
          <span class="opening-orb opening-orb-pulse" aria-hidden="true"></span>
          <p class="an-serif">{{ t('annualReport.common.loading') }}</p>
        </div>
      </main>
    </template>

    <div id="an-modals"></div>
    <Transition name="an-modal"><AnnualLetter v-if="modal === 'letter'" @close="closeModal" /></Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, provide, ref, shallowRef, watch, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { getAnnualReport, refreshAnnualReport, type AnnualReport } from '@/api/annualReport'
import AnnualFooter from '@/components/gotocc/annual/AnnualFooter.vue'
import AnnualHeader from '@/components/gotocc/annual/AnnualHeader.vue'
import AnnualKeycap from '@/components/gotocc/annual/AnnualKeycap.vue'
import AnnualLetter from '@/components/gotocc/annual/AnnualLetter.vue'
import DepthStage from '@/components/gotocc/annual/DepthStage.vue'
import AnnualCompute from '@/components/gotocc/annual/chapters/AnnualCompute.vue'
import AnnualCover from '@/components/gotocc/annual/chapters/AnnualCover.vue'
import AnnualJourney from '@/components/gotocc/annual/chapters/AnnualJourney.vue'
import AnnualModels from '@/components/gotocc/annual/chapters/AnnualModels.vue'
import AnnualPersona from '@/components/gotocc/annual/chapters/AnnualPersona.vue'
import AnnualPosterStudio from '@/components/gotocc/annual/chapters/AnnualPosterStudio.vue'
import AnnualQuiz from '@/components/gotocc/annual/chapters/AnnualQuiz.vue'
import AnnualSundial from '@/components/gotocc/annual/chapters/AnnualSundial.vue'
import AnnualWelcome from '@/components/gotocc/annual/chapters/AnnualWelcome.vue'
import { createAnnualAudio } from '@/components/gotocc/annual/annualAudio'
import { annualContextKey, type ChapterId } from '@/components/gotocc/annual/context'
import { artUrl, bgmUrl } from '@/components/gotocc/annual/editions'
import { DAY_SKIES, SCENES, daypart } from '@/components/gotocc/annual/scenes'
import { loadAnnualReportMeta, markAnnualReportViewed } from '@/composables/useAnnualReportMeta'
import { useResellerCustomer } from '@/composables/useResellerCustomer'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractI18nErrorMessage } from '@/utils/apiError'
import '@/components/gotocc/annual/annual.css'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const auth = useAuthStore()
const { isCustomer } = useResellerCustomer()

const CHAPTERS: Record<ChapterId, Component> = {
  cover: AnnualCover, welcome: AnnualWelcome, quiz: AnnualQuiz, compute: AnnualCompute, sundial: AnnualSundial,
  journey: AnnualJourney, models: AnnualModels, persona: AnnualPersona, poster: AnnualPosterStudio,
}

const report = ref<AnnualReport | null>(null)
const failure = ref('')
const years = shallowRef<number[]>([])
const refreshing = ref(false)
const skyHour = ref(9)
const modal = ref<'letter' | null>(null)
const audio = createAnnualAudio()
const data = computed(() => report.value!.data!)

const chapters = computed<ChapterId[]>(() => {
  if (!report.value) return ['cover']
  if (report.value.state === 'empty') return ['cover', 'welcome']
  const { quiz, top_models } = data.value
  const list: Array<[ChapterId, boolean]> = [
    ['cover', true],
    ['quiz', quiz.options.length === 3],
    ['compute', true],
    ['sundial', true],
    ['journey', true],
    ['models', top_models.length > 0],
    ['persona', true],
    ['poster', true],
  ]
  return list.filter(([, present]) => present).map(([id]) => id)
})

const chapter = ref<ChapterId>('cover')
const index = computed(() => chapters.value.indexOf(chapter.value))
const scene = computed(() => SCENES[chapter.value])
const hourSky = computed(() => DAY_SKIES[daypart(skyHour.value)])
const sky = computed(() => (chapter.value === 'sundial' ? hourSky.value.sky : scene.value.sky))
const tone = computed(() => (chapter.value === 'sundial' ? hourSky.value.tone : scene.value.tone))
const starry = computed(() => (chapter.value === 'sundial' ? daypart(skyHour.value) === 'midnight' : scene.value.stars))
const stageYear = computed(() => report.value?.year ?? (Number(route.params.year) || new Date().getFullYear()))

function closeModal() {
  modal.value = null
  if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
}

let turnToken = 0

function go(target: number) {
  const next = chapters.value[target]
  if (!next || next === chapter.value) return
  const token = ++turnToken
  const picture = new Image()
  picture.src = artUrl(report.value!.year, SCENES[next].art)
  void picture.decode().catch(() => undefined).then(() => {
    if (token !== turnToken || next === chapter.value) return
    chapter.value = next
  })
}

const next = () => go(index.value + 1)

function onKey(event: KeyboardEvent) {
  if (event.defaultPrevented || !report.value || modal.value || document.body.classList.contains('modal-open') || event.metaKey || event.ctrlKey || event.altKey) return
  if ((event.target as HTMLElement).closest('input, textarea, select')) return
  const target = {
    ArrowRight: index.value + 1, PageDown: index.value + 1, ArrowLeft: index.value - 1, PageUp: index.value - 1, Home: 0, End: chapters.value.length - 1,
  }[event.key]
  if (target !== undefined) {
    event.preventDefault()
    go(target)
  } else if (event.key === 'Enter' && chapter.value === 'cover' && event.target === document.body) {
    audio.playKeycapClick()
    next()
  }
}

let touch: { x: number; y: number } | null = null
function onTouchStart(event: TouchEvent) {
  const blocked = event.touches.length > 1 || modal.value || (event.target as HTMLElement).closest('[data-an-drag], input, .an-modal')
  touch = blocked ? null : { x: event.touches[0]!.clientX, y: event.touches[0]!.clientY }
}
function onTouchEnd(event: TouchEvent) {
  if (!touch || !report.value) return
  const dx = event.changedTouches[0]!.clientX - touch.x
  const dy = event.changedTouches[0]!.clientY - touch.y
  touch = null
  if (Math.abs(dx) > 56 && Math.abs(dx) > Math.abs(dy) * 1.7) go(index.value + (dx < 0 ? 1 : -1))
}

function accept(value: AnnualReport) {
  report.value = value
  audio.setBgmSrc(bgmUrl(value.year))
  audio.tryAutoStart()
  if (value.data) {
    skyHour.value = value.data.hourly.reduce((best, item) => (item.requests > best.requests ? item : best)).hour
  }
}

let revision = 0
async function open() {
  const current = ++revision
  failure.value = ''
  report.value = null
  chapter.value = 'cover'
  if (isCustomer.value) { await router.replace('/credits'); return }
  try {
    let year = Number(route.params.year)
    if (auth.user) {
      const meta = await loadAnnualReportMeta(auth.user.id)
      if (current !== revision) return
      if (!meta.available) { await router.replace('/dashboard'); return }
      years.value = meta.available_years ?? (meta.active_year ? [meta.active_year] : [])
      if (!year && meta.active_year) {
        await router.replace({ name: 'AnnualReport', params: { year: String(meta.active_year) } })
        return
      }
      year ||= meta.active_year ?? new Date().getFullYear()
    }
    const value = await getAnnualReport(year)
    if (current !== revision) return
    accept(value)
    markAnnualReportViewed(value.year)
  } catch (cause) {
    if (current !== revision) return
    failure.value = extractI18nErrorMessage(cause, t, 'annualReport.errors', t('annualReport.common.failed'))
  }
}

async function refresh() {
  if (!report.value || refreshing.value) return
  refreshing.value = true
  try {
    accept(await refreshAnnualReport(report.value.year))
    appStore.showSuccess(t('annualReport.cover.refreshed'))
  } catch (cause) {
    appStore.showError(extractI18nErrorMessage(cause, t, 'annualReport.errors', t('annualReport.common.failed')))
  } finally {
    refreshing.value = false
  }
}

function selectYear(year: number) {
  if (year !== report.value?.year) void router.push({ name: 'AnnualReport', params: { year: String(year) } })
}

watch(index, current => {
  const upcoming = chapters.value[current + 1]
  if (upcoming && report.value) {
    const picture = new Image()
    picture.src = artUrl(report.value.year, SCENES[upcoming].art)
  }
})
watch(() => route.params.year, () => { void open() })
watch(isCustomer, blocked => { if (blocked) void router.replace('/credits') })

provide(annualContextKey, {
  report, data, years, refreshing, skyHour, audio, next,
  goTo: target => go(chapters.value.indexOf(target)),
  selectYear, refresh,
})

onMounted(() => {
  window.addEventListener('keydown', onKey)
  if (!isCustomer.value) {
    audio.setBgmSrc(bgmUrl(stageYear.value))
    audio.tryAutoStart()
  }
  void open()
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  audio.dispose()
})
</script>

<style scoped>
.opening { display: grid; justify-items: center; gap: 18px; padding: 34px 44px; text-align: center; font-size: 17px; }
.opening-orb {
  height: 44px; width: 44px; border-radius: 50%;
  background-image: linear-gradient(135deg, #8b7af0, #38c2ad);
  box-shadow: 0 0 28px rgb(124 106 230 / 40%);
}
.opening-orb-pulse { animation: orb-breathe 1.6s ease-in-out infinite alternate; }
@keyframes orb-breathe { from { transform: scale(.86); opacity: .7; } to { transform: scale(1.08); opacity: 1; } }
</style>

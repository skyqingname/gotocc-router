<template>
  <AppLayout appearance="user">
    <div class="start-page" data-test="getting-started">
      <section class="card start-hero">
        <div class="min-w-0">
          <h2 :key="progress.allDone.value ? 'done' : 'todo'" class="start-title gc-reveal">
            {{ progress.allDone.value ? t('consoleGuide.start.doneTitle') : t('consoleGuide.start.title') }}
          </h2>
          <p class="start-lead">{{ progress.allDone.value ? t('consoleGuide.start.doneLead') : t('consoleGuide.start.lead') }}</p>
        </div>
        <div class="start-progress" :aria-label="t('consoleGuide.start.progress', { done: progress.doneCount.value, total: progress.steps.value.length })" :data-tip="t('consoleTips.start.progress', { done: progress.doneCount.value, total: progress.steps.value.length })">
          <span v-if="progress.loaded.value" :key="progress.doneCount.value" class="start-progress-text gc-num gc-reveal">
            {{ t('consoleGuide.start.progress', { done: progress.doneCount.value, total: progress.steps.value.length }) }}
          </span>
          <span v-else class="gc-skeleton inline-block h-4 w-16"></span>
          <span class="start-progress-track"><i :style="{ width: `${(progress.doneCount.value / progress.steps.value.length) * 100}%` }"></i></span>
        </div>
      </section>

      <div v-if="loadFailed" class="card start-failed" data-test="onboarding-load-failed">
        <span>{{ t('consoleGuide.start.loadFailed') }}</span>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="load">{{ t('consoleGuide.start.retry') }}</button>
      </div>
      <div v-else-if="!progress.loaded.value" class="flex flex-col gap-3">
        <div v-for="index in 4" :key="index" class="gc-skeleton h-[74px] w-full"></div>
      </div>
      <OnboardingSteps v-else :steps="progress.steps.value" :has-key="progress.hasKey.value" @go="go" />

      <section class="card start-agent" data-test="codex-agent-downloads">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="start-agent-title">{{ t('consoleGuide.start.agent.title') }}</h3>
          <a class="start-extra-link" :href="releases" target="_blank" rel="noopener noreferrer">
            {{ t('consoleGuide.start.agent.mirror') }} ↗
          </a>
        </div>
        <p class="start-lead">{{ t('consoleGuide.start.agent.recommendation') }}</p>
        <div class="mt-4 grid gap-4 sm:grid-cols-2">
          <div class="space-y-2">
            <h4 class="text-sm font-semibold">macOS</h4>
            <div class="flex flex-wrap gap-2">
              <a v-for="(name, arch) in macBuilds" :key="arch" class="btn btn-secondary btn-sm"
                :href="`${releases}/download/Codex-mac-${arch}.dmg`" rel="noreferrer">{{ name }}</a>
            </div>
          </div>
          <div class="space-y-2">
            <h4 class="text-sm font-semibold">Windows</h4>
            <div class="flex flex-wrap gap-2">
              <button v-for="arch in windowsBuilds" :key="arch" type="button" class="btn btn-secondary btn-sm"
                :disabled="!!downloading" @click="downloadWindows(arch)">
                {{ arch === 'x64' ? 'x64' : 'ARM64' }}{{ downloading === arch ? '…' : '' }}
              </button>
            </div>
          </div>
        </div>
        <p v-if="downloadFailed" role="alert" class="start-lead">{{ t('consoleGuide.start.agent.failed') }}</p>
      </section>

      <section v-if="progress.allDone.value" class="card start-done" data-test="onboarding-done">
        <CelebrationBurst />
        <div class="min-w-0">
          <h3 class="start-done-title">{{ t('consoleGuide.start.celebrateTitle') }}</h3>
          <p class="start-lead">{{ t('consoleGuide.start.celebrateLead') }}</p>
          <div class="mt-3 flex flex-wrap gap-2">
            <RouterLink to="/dashboard" class="btn btn-primary btn-sm">{{ t('consoleGuide.start.toDashboard') }}</RouterLink>
            <RouterLink to="/model-plaza?embedded=1" class="btn btn-secondary btn-sm">{{ t('consoleGuide.start.toModels') }}</RouterLink>
          </div>
        </div>
      </section>

      <section class="start-extra">
        <button type="button" class="start-extra-link" data-test="onboarding-tour" @click="router.push({ path: '/keys', query: { tour: '1' } })">
          <Icon name="play" size="sm" />{{ t('consoleGuide.start.watchTour') }}
        </button>
        <span class="surface-muted">{{ t('consoleGuide.start.tourHint') }}</span>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import consoleGuide from '../../../../console-guide.json'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import CelebrationBurst from '@/components/gotocc/onboarding/CelebrationBurst.vue'
import OnboardingSteps from '@/components/gotocc/onboarding/OnboardingSteps.vue'
import { useOnboardingProgress, type OnboardingStepId } from '@/composables/useOnboardingProgress'

const { t } = useI18n()
const router = useRouter()
const progress = useOnboardingProgress()

const mirror = consoleGuide.onboarding.codex_mirror
const releases = `https://github.com/${mirror}/releases/latest`
const macBuilds = { arm64: 'Apple Silicon', x64: 'Intel' }
const windowsBuilds = ['x64', 'arm64'] as const
const downloading = ref('')
const downloadFailed = ref(false)

// Windows MSIX filenames include the build number. Resolve only on a download click.
async function downloadWindows(arch: typeof windowsBuilds[number]) {
  downloading.value = arch
  downloadFailed.value = false
  try {
    const response = await fetch(`https://api.github.com/repos/${mirror}/releases/latest`, { referrerPolicy: 'no-referrer' })
    if (!response.ok) throw new Error('Release unavailable')
    const { assets }: { assets: { name: string; browser_download_url: string }[] } = await response.json()
    const asset = assets.find(({ name }) => /^OpenAI\.Codex_[\d.]+_(x64|arm64)__2p2nqsd0c76g0\.msix$/i.test(name) && name.includes(`_${arch}__`))
    if (!asset) throw new Error('Installer unavailable')
    window.location.assign(asset.browser_download_url)
  } catch {
    downloadFailed.value = true
  } finally {
    downloading.value = ''
  }
}

function go(id: OnboardingStepId) {
  void router.push(progress.stepRoute(id))
}

// 进度来自统计接口；失败时就地提示并可重试。
const loadFailed = ref(false)
const loading = ref(false)
async function load() {
  loading.value = true
  loadFailed.value = false
  try {
    await progress.refresh()
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(() => { void load() })
</script>

<style scoped>
.start-page { display: flex; max-width: 52rem; flex-direction: column; gap: 14px; margin-inline: auto; width: 100%; }
.start-hero { display: flex; flex-wrap: wrap; align-items: flex-end; justify-content: space-between; gap: 16px 24px; padding: 22px 24px; overflow: hidden; }
.start-hero::before {
  content: ''; position: absolute; inset: 0; pointer-events: none; border-radius: inherit;
  background: radial-gradient(28rem 12rem at 0% 0%, rgb(99 102 241 / 14%), transparent 70%), radial-gradient(20rem 10rem at 100% 0%, rgb(139 92 246 / 12%), transparent 70%);
}
.start-title { position: relative; font-size: 22px; font-weight: 700; letter-spacing: -.01em; color: var(--surface-text); }
.start-lead { position: relative; margin-top: 4px; font-size: 13px; line-height: 1.7; color: var(--surface-muted); }
.start-progress { position: relative; display: flex; min-width: 12rem; flex-direction: column; align-items: flex-end; gap: 8px; }
.start-progress-text { font-size: 13px; font-weight: 600; color: var(--surface-text); }
.start-progress-track { display: block; height: 6px; width: 100%; overflow: hidden; border-radius: 9999px; background: var(--surface-soft); }
.start-progress-track > i {
  display: block; height: 100%; border-radius: inherit;
  background: linear-gradient(90deg, theme('colors.primary.500'), theme('colors.accent.500'));
  transition: width var(--motion-collapse) var(--motion-ease-fluid);
}
.start-failed { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; padding: 14px 16px; font-size: 13px; color: var(--surface-muted); }
.start-done { display: flex; align-items: center; gap: 18px; padding: 18px 22px; }
.start-done-title { font-size: 17px; font-weight: 700; color: var(--surface-text); }
.start-agent { padding: 18px 22px; font-size: 13px; }
.start-agent-title { font-size: 16px; font-weight: 700; color: var(--surface-text); }
.start-extra { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; padding-inline: 4px; font-size: 12px; }
.start-extra-link { display: inline-flex; align-items: center; gap: 6px; font-weight: 600; color: theme('colors.primary.600'); }
.dark .start-extra-link { color: theme('colors.primary.300'); }
.start-extra-link:hover { text-decoration: underline; }
@media (max-width: 640px) {
  .start-hero { padding: 18px; }
  .start-progress { width: 100%; align-items: flex-start; }
  .start-done { flex-direction: column; align-items: flex-start; }
}
</style>

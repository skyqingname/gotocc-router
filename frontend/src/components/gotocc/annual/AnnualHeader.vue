<template>
  <header class="an-header">
    <div class="bar">
      <img :src="appStore.siteLogo || '/logo.svg'" alt="" />
      <span class="bar-site">{{ siteName }}</span>
      <span class="bar-year an-serif">{{ year }}</span>
    </div>
    <div class="bar">
      <button v-if="hasLetter" type="button" :aria-label="t('annualReport.chrome.letter')" :title="t('annualReport.chrome.letter')" @click="emit('letter')"><Icon name="mail" size="md" /></button>
      <button
        type="button"
        class="bar-bgm"
        data-an-bgm
        :data-on="audio.playing.value || undefined"
        :aria-label="soundLabel"
        :title="soundLabel"
        :aria-pressed="audio.playing.value"
        @click="audio.toggleSound()"
      >
        <span class="bgm-disc" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
            <path d="M9 18V5l12-2v13" />
            <circle cx="6" cy="18" r="3" />
            <circle cx="18" cy="16" r="3" />
          </svg>
        </span>
        <span class="bgm-tag">BGM</span>
        <span class="bgm-wave" aria-hidden="true"><i></i><i></i><i></i></span>
        <span class="bgm-ctrl" aria-hidden="true">
          <svg v-if="audio.playing.value" viewBox="0 0 16 16" fill="currentColor"><rect x="3.5" y="3" width="3" height="10" rx="1" /><rect x="9.5" y="3" width="3" height="10" rx="1" /></svg>
          <svg v-else viewBox="0 0 16 16" fill="currentColor"><path d="M4.5 3.1c0-.6.66-.96 1.17-.64l7.6 4.9c.46.3.46.98 0 1.28l-7.6 4.9a.75.75 0 0 1-1.17-.64V3.1z" /></svg>
        </span>
      </button>
      <button type="button" class="bar-text" :aria-label="t('annualReport.chrome.language')" :title="t('annualReport.chrome.language')" @click="setLocale(locale === 'zh' ? 'en' : 'zh')">{{ locale === 'zh' ? 'EN' : '中' }}</button>
      <button v-if="canFullscreen" type="button" class="bar-wide" :aria-label="t('annualReport.chrome.fullscreen')" :title="t('annualReport.chrome.fullscreen')" :aria-pressed="isFullscreen" @click="toggle">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="isFullscreen ? 'M9 4v5H4M15 4v5h5M9 20v-5H4M15 20v-5h5' : 'M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5'" /></svg>
      </button>
      <RouterLink to="/dashboard" class="bar-exit"><Icon name="arrowLeft" size="sm" /><span>{{ t('annualReport.chrome.exit') }}</span></RouterLink>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useFullscreen } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import { setLocale } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { useAnnual } from './context'

defineProps<{ year: number; siteName: string; hasLetter: boolean }>()
const emit = defineEmits<{ letter: [] }>()
const { t, locale } = useI18n()
const { audio } = useAnnual()
const appStore = useAppStore()
const { isSupported: canFullscreen, isFullscreen, toggle } = useFullscreen()
const soundLabel = computed(() => t(audio.playing.value ? 'annualReport.chrome.mute' : 'annualReport.chrome.play'))
</script>

<style scoped>
.an-header { position: relative; z-index: 10; display: flex; justify-content: space-between; gap: 10px; padding: 14px 22px 6px; }
.bar { display: flex; min-width: 0; align-items: center; gap: 3px; border: 1px solid var(--an-chrome-line); border-radius: 14px; padding: 4px; background-color: var(--an-chrome); backdrop-filter: blur(16px) saturate(1.3); transition: background-color 700ms, border-color 700ms, color 700ms; }
.bar img { height: 26px; width: 26px; margin-left: 8px; border-radius: 7px; object-fit: contain; }
.bar-site { overflow: hidden; margin-left: 8px; font-weight: 700; text-overflow: ellipsis; white-space: nowrap; }
.bar-year { margin: 0 6px 0 8px; border-radius: 8px; padding: 1px 10px; font-weight: 700; color: #ffffff; background-image: linear-gradient(120deg, #7c6ae6, #32b5a4); }
.bar button, .bar-exit { display: inline-grid; height: 40px; min-width: 40px; place-items: center; border-radius: 10px; transition: background-color 160ms, border-color 200ms, box-shadow 200ms; }
.bar button:hover, .bar-exit:hover { background-color: rgb(124 106 230 / 16%); }
.bar button > svg { height: 20px; width: 20px; }
.bar-text { font-size: 14px; font-weight: 700; }
.bar-exit { grid-auto-flow: column; gap: 6px; padding: 0 12px; font-size: 14px; font-weight: 600; white-space: nowrap; }

/* 右上角全局 BGM 播放指示与暂停/继续按钮 */
.bar .bar-bgm {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 36px;
  margin: 0 3px;
  padding: 0 12px 0 9px;
  border-radius: 999px;
  border: 1px solid rgb(124 106 230 / 26%);
  background-color: rgb(124 106 230 / 10%);
  color: inherit;
}
.bar .bar-bgm[data-on] {
  border-color: rgb(50 181 164 / 45%);
  background-image: linear-gradient(120deg, rgb(124 106 230 / 20%), rgb(50 181 164 / 22%));
  box-shadow: 0 4px 14px -6px rgb(50 181 164 / 52%);
}
.bar .bar-bgm:hover { background-color: rgb(124 106 230 / 20%); }
.bgm-disc {
  display: inline-grid;
  height: 22px;
  width: 22px;
  place-items: center;
  border-radius: 50%;
  color: #ffffff;
  background-image: linear-gradient(135deg, #7c6ae6, #32b5a4);
  box-shadow: 0 0 10px rgb(124 106 230 / 38%);
}
.bgm-disc svg { height: 12px; width: 12px; }
.bar-bgm[data-on] .bgm-disc { animation: bgm-spin 7s linear infinite; }
@keyframes bgm-spin { to { transform: rotate(360deg); } }

.bgm-tag { font-size: 12px; font-weight: 700; letter-spacing: .04em; opacity: .9; }
.bgm-wave { display: inline-flex; height: 13px; align-items: flex-end; gap: 2px; }
.bgm-wave i { height: 100%; width: 2.5px; border-radius: 2px; background-color: currentcolor; opacity: .45; transform: scaleY(.32); transform-origin: 50% 100%; transition: opacity 200ms; }
.bgm-wave i:nth-child(2) { transform: scaleY(.58); }
.bgm-wave i:nth-child(3) { transform: scaleY(.4); }
.bar-bgm[data-on] .bgm-wave i { opacity: .95; background-image: linear-gradient(180deg, #32b5a4, #7c6ae6); animation: bgm-bar 720ms ease-in-out infinite alternate; }
.bar-bgm[data-on] .bgm-wave i:nth-child(2) { animation-duration: 520ms; }
.bar-bgm[data-on] .bgm-wave i:nth-child(3) { animation-duration: 840ms; }
@keyframes bgm-bar { from { transform: scaleY(.22); } to { transform: scaleY(1); } }

.bgm-ctrl { display: inline-grid; height: 18px; width: 18px; place-items: center; border-radius: 50%; background-color: rgb(124 106 230 / 16%); }
.bar-bgm[data-on] .bgm-ctrl { background-color: rgb(50 181 164 / 22%); }
.bgm-ctrl svg { height: 11px; width: 11px; }

@media (max-width: 767px) {
  .an-header { padding: 10px 12px 4px; }
  .bar-wide, .bar-exit span, .bar-site { display: none; }
  .bar-exit { padding: 0; }
  .bar .bar-bgm { padding: 0 9px 0 7px; gap: 5px; height: 34px; }
  .bgm-wave { display: none; }
}
@media (prefers-reduced-motion: reduce) {
  .bar-bgm[data-on] .bgm-disc, .bar-bgm[data-on] .bgm-wave i { animation: none; }
}
</style>

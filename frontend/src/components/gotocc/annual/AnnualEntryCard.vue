<template>
  <section v-if="visible && meta?.show_entry_banner && !dismissed" class="annual-entry" :aria-label="t('annualReport.entry.title', { year: activeYear })" data-test="annual-entry-card">
    <img :src="artUrl(activeYear, 'dawn-studio')" alt="" loading="lazy" />
    <div class="annual-entry-copy">
      <h2>{{ t('annualReport.entry.title', { year: activeYear }) }}</h2>
      <p>{{ t('annualReport.entry.lead') }}</p>
    </div>
    <RouterLink :to="`/annual-report/${activeYear}`" class="annual-entry-open">{{ meta.has_viewed_active ? t('annualReport.entry.again') : t('annualReport.entry.open') }}<Icon name="arrowRight" size="xs" /></RouterLink>
    <button type="button" class="annual-entry-close" :aria-label="t('annualReport.entry.dismiss')" :title="t('annualReport.entry.dismiss')" @click="dismiss"><Icon name="x" size="sm" /></button>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import { useAnnualReportMeta } from '@/composables/useAnnualReportMeta'
import { useAuthStore } from '@/stores/auth'
import { artUrl } from './editions'

const { t } = useI18n()
const auth = useAuthStore()
const { meta, visible, activeYear } = useAnnualReportMeta()

const storageKey = computed(() => `gotocc_annual_entry_${activeYear.value}_${auth.user?.id}`)
const closed = ref('')
const dismissed = computed(() => closed.value === storageKey.value || localStorage.getItem(storageKey.value) === '1')
function dismiss() {
  localStorage.setItem(storageKey.value, '1')
  closed.value = storageKey.value
}
</script>

<style scoped>
.annual-entry {
  --console-card-alpha: 1;
  position: relative; display: flex; min-height: 102px; align-items: center; gap: 20px; overflow: hidden; border-radius: var(--surface-radius-card); padding: 18px 56px 18px 24px;
  color: #1f2b46; background-color: #e6f4f5; box-shadow: 0 0 0 1px rgb(124 106 230 / 22%), 0 14px 30px -18px rgb(74 84 156 / 34%); isolation: isolate;
}
.annual-entry img { position: absolute; inset: 0; z-index: -2; height: 100%; width: 100%; object-fit: cover; object-position: 50% 48%; transition: transform 1400ms var(--motion-ease-fluid); }
.annual-entry:hover img { transform: scale(1.04); }
.annual-entry::before { content: ''; position: absolute; inset: 0; z-index: -1; background-image: linear-gradient(96deg, rgb(248 247 255 / 94%) 0%, rgb(236 248 250 / 88%) 42%, rgb(216 242 240 / 34%) 72%, transparent); }
.annual-entry-copy { min-width: 0; flex: 1; }
.annual-entry h2 { font-family: "Songti SC", "STSong", "Noto Serif SC", Georgia, serif; font-size: 20px; font-weight: 700; line-height: 1.35; color: #1f2b46; }
.annual-entry p { margin-top: 3px; font-size: 14px; color: #4c5d7a; }
.annual-entry-open { display: inline-flex; min-height: var(--control-height); flex: none; align-items: center; gap: 7px; border-radius: 999px; padding: 0 20px; font-size: 14px; font-weight: 600; color: #ffffff; background-image: linear-gradient(120deg, #7c6ae6, #32b5a4); box-shadow: 0 8px 18px -8px rgb(86 78 186 / 65%); transition: transform 180ms ease, filter 180ms ease; }
.annual-entry-open:hover { filter: brightness(1.06); transform: translateY(-1px); }
.annual-entry-open:active { transform: translateY(1px); }
.annual-entry-close { position: absolute; right: 12px; top: 12px; display: grid; height: 32px; width: 32px; place-items: center; border-radius: var(--surface-radius-control); color: #3d4d6b; background-color: rgb(255 255 255 / 72%); }
.annual-entry-close:hover { background-color: rgb(255 255 255 / 95%); }
@media (max-width: 639px) { .annual-entry { flex-wrap: wrap; gap: 12px; padding: 18px; } .annual-entry-copy { flex-basis: 100%; padding-right: 34px; } }
@media (prefers-reduced-motion: reduce) { .annual-entry img { transition: none; } }
</style>

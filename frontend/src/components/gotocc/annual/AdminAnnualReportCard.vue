<template>
  <section class="card workspace-shell" data-test="admin-annual-report">
    <header class="aar-head">
      <h2 class="text-lg font-semibold">{{ t('annualReport.admin.title') }}</h2>
      <p class="mt-1 text-sm surface-muted">{{ t('annualReport.admin.lead') }}</p>
    </header>

    <p v-if="error" role="alert" class="p-6 text-sm text-red-600">{{ error }}<button type="button" class="btn btn-secondary btn-sm ml-3" @click="load()">{{ t('common.retry') }}</button></p>
    <div v-else-if="!stats" class="flex justify-center py-12"><LoadingSpinner /></div>
    <form v-else class="aar-body p-6" @submit.prevent="save">
      <div class="space-y-5">
        <div>
          <span class="input-label">{{ t('annualReport.admin.activeYear') }}</span>
          <Select v-model="form.active_year" :options="yearOptions" :aria-label="t('annualReport.admin.activeYear')" @update:model-value="loadStats" />
        </div>
        <div v-for="item in switches" :key="item.key" class="aar-switch">
          <span class="min-w-0"><span class="text-sm font-medium">{{ item.label }}</span><span class="block text-xs surface-muted">{{ item.hint }}</span></span>
          <Toggle v-model="form[item.key]" :aria-label="item.label" />
        </div>
      </div>

      <div class="space-y-5">
        <div class="aar-fields">
          <label class="block">
            <span class="input-label">{{ t('annualReport.admin.reward', { unit: creditUnit() }) }}</span>
            <input v-model.number="form.easter_egg_reward_amount" type="number" step="any" min="0" max="1000" required class="input" data-test="annual-egg-reward" />
            <span class="mt-1 block text-xs surface-muted">{{ t('annualReport.admin.rewardHint') }}</span>
          </label>
          <label class="block">
            <span class="input-label">{{ t('annualReport.admin.maxClaims') }}</span>
            <input v-model.number="form.easter_egg_max_claims" type="number" step="1" min="0" required class="input" data-test="annual-egg-max" />
            <span class="mt-1 block text-xs surface-muted">{{ t('annualReport.admin.maxClaimsHint') }}</span>
          </label>
          <label class="block">
            <span class="input-label">{{ t('annualReport.admin.doubleChance') }}</span>
            <input v-model.number="form.easter_egg_double_chance" type="number" step="1" min="0" max="100" required class="input" data-test="annual-egg-double" />
            <span class="mt-1 block text-xs surface-muted">{{ t('annualReport.admin.doubleChanceHint') }}</span>
          </label>
        </div>
        <div>
          <p class="input-label">{{ t('annualReport.admin.stats.title', { year: stats.year }) }}</p>
          <div class="aar-tiles">
            <div v-for="tile in tiles" :key="tile.key" class="aar-tile" :data-tip="tile.tip">
              <span class="text-xs surface-muted">{{ tile.label }}</span>
              <strong class="gc-num text-2xl font-semibold">{{ tile.value }}</strong>
            </div>
          </div>
        </div>
        <div class="flex justify-end">
          <button type="submit" class="btn btn-primary" :disabled="saving">{{ saving ? t('annualReport.admin.saving') : t('annualReport.admin.save') }}</button>
        </div>
      </div>
    </form>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getAdminAnnualReportConfig, updateAdminAnnualReportConfig,
  type AdminAnnualReportView, type AnnualReportSettings, type AnnualReportStats,
} from '@/api/annualReport'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { exactCredit } from '@/utils/consoleTips'
import { creditUnit, withCreditUnit } from '@/utils/credits'
import { FIRST_EDITION } from './editions'

// 年度报告的开关、彩蛋额度与当年数据。换年份时先看那一年的数据，保存后才成为主推年份。
type SwitchKey = 'enabled' | 'show_entry_banner' | 'easter_egg_enabled' | 'easter_egg_require_usage'

const { t } = useI18n()
const appStore = useAppStore()
const error = ref('')
const saving = ref(false)
const stats = ref<AnnualReportStats | null>(null)
const form = reactive<AnnualReportSettings>({
  enabled: false, active_year: FIRST_EDITION, show_entry_banner: false, easter_egg_enabled: false,
  easter_egg_reward_amount: 0, easter_egg_max_claims: 0, easter_egg_double_chance: 0, easter_egg_require_usage: false,
})

const yearOptions = computed(() => {
  const last = Math.max(new Date().getFullYear(), form.active_year)
  return Array.from({ length: last - FIRST_EDITION + 1 }, (_, i) => ({ value: last - i, label: String(last - i) }))
})
const switches = computed<Array<{ key: SwitchKey; label: string; hint: string }>>(() => [
  { key: 'enabled', label: t('annualReport.admin.enabled'), hint: t('annualReport.admin.enabledHint') },
  { key: 'show_entry_banner', label: t('annualReport.admin.banner'), hint: t('annualReport.admin.bannerHint') },
  { key: 'easter_egg_enabled', label: t('annualReport.admin.egg'), hint: t('annualReport.admin.eggHint') },
  { key: 'easter_egg_require_usage', label: t('annualReport.admin.requireUsage'), hint: t('annualReport.admin.requireUsageHint') },
])
const tiles = computed(() => {
  const value = stats.value!
  return [
    { key: 'viewers', label: t('annualReport.admin.stats.viewers'), value: value.total_viewers.toLocaleString(), tip: t('annualReport.admin.stats.viewersTip') },
    { key: 'views', label: t('annualReport.admin.stats.views'), value: value.total_views.toLocaleString(), tip: t('annualReport.admin.stats.viewsTip') },
    { key: 'claims', label: t('annualReport.admin.stats.claims'), value: value.egg_claims.toLocaleString(), tip: t('annualReport.admin.stats.claimsTip', { n: value.egg_doubled_claims }) },
    { key: 'reward', label: t('annualReport.admin.stats.reward'), value: withCreditUnit(value.egg_total_reward.toFixed(2)), tip: exactCredit(value.egg_total_reward) },
    { key: 'remaining', label: t('annualReport.admin.stats.remaining'), value: value.remaining_claims < 0 ? t('annualReport.admin.stats.unlimited') : value.remaining_claims.toLocaleString(), tip: undefined },
  ]
})

function apply(next: AdminAnnualReportView) {
  Object.assign(form, next.settings)
  stats.value = next.stats
}
async function load() {
  error.value = ''
  try { apply(await getAdminAnnualReportConfig()) }
  catch (cause) { error.value = extractApiErrorMessage(cause, t('annualReport.admin.loadFailed')) }
}
async function loadStats() {
  const year = form.active_year
  try {
    const next = await getAdminAnnualReportConfig(year)
    if (year === form.active_year) stats.value = next.stats
  } catch (cause) {
    appStore.showError(extractApiErrorMessage(cause, t('annualReport.admin.loadFailed')))
  }
}
async function save() {
  saving.value = true
  try {
    apply(await updateAdminAnnualReportConfig({ ...form }))
    appStore.showSuccess(t('annualReport.admin.saved'))
  } catch (cause) {
    appStore.showError(extractApiErrorMessage(cause, t('annualReport.admin.saveFailed')))
  } finally {
    saving.value = false
  }
}
onMounted(load)
</script>

<style scoped>
.aar-head { padding: 16px 24px; border-bottom: 1px solid var(--surface-edge); }
.aar-body { display: grid; grid-template-columns: minmax(0, 20rem) minmax(0, 1fr); align-items: start; gap: 32px; }
.aar-switch { display: flex; align-items: center; justify-content: space-between; gap: 16px; }
.aar-fields { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; }
.aar-tiles { display: grid; grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr)); gap: 12px; }
.aar-tile { display: flex; min-width: 0; flex-direction: column; gap: 4px; border-radius: var(--surface-radius-card); padding: 14px 16px; background: var(--surface-soft); }
@media (max-width: 1023px) { .aar-body { grid-template-columns: minmax(0, 1fr); } }
@media (max-width: 639px) { .aar-fields { grid-template-columns: minmax(0, 1fr); } }
</style>

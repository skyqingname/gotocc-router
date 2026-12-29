<template>
  <AppLayout>
    <div class="admin-checkin">
      <div v-if="loading" class="flex justify-center py-12">
        <div class="h-8 w-8 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"></div>
      </div>
      <div v-else-if="loadError" class="card workspace-shell p-6">
        <p role="alert" class="text-sm text-red-600">{{ loadError }}</p>
        <button type="button" class="btn btn-secondary mt-4" @click="load">{{ t('common.retry') }}</button>
      </div>
      <template v-else-if="view">
        <AdminWelfarePanel />

        <!-- 规则：每日奖励和月累计里程碑，保存后只影响之后的签到 -->
        <form class="card workspace-shell" data-test="checkin-rules" @submit.prevent="save">
          <header class="admin-checkin-head">
            <h2 class="text-lg font-semibold">{{ t('checkin.admin.rules.title') }}</h2>
            <p class="mt-1 text-sm surface-muted">{{ t('checkin.admin.rules.lead') }}</p>
          </header>
          <div class="space-y-5 p-6">
            <label class="block max-w-xs">
              <span class="input-label">{{ t('checkin.admin.rules.dailyReward') }}</span>
              <input v-model.number="form.daily_reward" type="number" step="any" required class="input" data-test="checkin-daily-reward" />
            </label>
            <div>
              <p class="input-label">{{ t('checkin.admin.rules.milestones') }}</p>
              <p class="text-xs surface-muted">{{ t('checkin.admin.rules.milestonesLead') }}</p>
              <ul class="mt-3 space-y-2">
                <li v-for="(milestone, index) in form.milestones" :key="index" class="admin-checkin-row" data-test="checkin-milestone">
                  <span class="text-sm">{{ t('checkin.admin.rules.milestoneBefore') }}</span>
                  <input v-model.number="milestone.days" type="number" step="1" required class="input admin-checkin-days" :aria-label="t('checkin.admin.rules.days')" />
                  <span class="text-sm">{{ t('checkin.admin.rules.milestoneMiddle') }}</span>
                  <input v-model.number="milestone.reward" type="number" step="any" required class="input admin-checkin-reward" :aria-label="t('checkin.admin.rules.reward')" />
                  <button type="button" class="table-action row-secondary" @click="form.milestones.splice(index, 1)">{{ t('checkin.admin.rules.remove') }}</button>
                </li>
              </ul>
              <p v-if="!form.milestones.length" class="mt-2 text-sm surface-muted">{{ t('checkin.admin.rules.empty') }}</p>
              <button type="button" class="btn btn-secondary btn-sm mt-3" @click="form.milestones.push({ days: 1, reward: 0 })"><Icon name="plus" size="sm" />{{ t('checkin.admin.rules.add') }}</button>
            </div>
            <div class="flex justify-end">
              <button type="submit" class="btn btn-primary" :disabled="saving">{{ saving ? t('checkin.admin.rules.saving') : t('checkin.admin.rules.save') }}</button>
            </div>
          </div>
        </form>

        <!-- 统计：按每条签到记录里当时的金额汇总 -->
        <section class="card workspace-shell" data-test="checkin-stats">
          <header class="admin-checkin-head">
            <h2 class="text-lg font-semibold">{{ t('checkin.admin.stats.title') }}</h2>
            <p class="mt-1 text-sm surface-muted">{{ t('checkin.admin.stats.lead') }}</p>
          </header>
          <div class="admin-checkin-tiles p-6">
            <div v-for="tile in tiles" :key="tile.key" class="admin-checkin-tile" :data-tip="tile.tip">
              <span class="text-xs surface-muted">{{ tile.label }}</span>
              <strong class="gc-num text-2xl font-semibold">{{ tile.value }}</strong>
            </div>
          </div>
          <div class="px-6 pb-6">
            <p class="input-label">{{ t('checkin.admin.stats.tiers') }}</p>
            <div class="record-table-scroll">
              <table class="record-table w-full text-left text-sm">
                <thead><tr class="surface-muted">
                  <th class="px-4 py-2 font-medium">{{ t('checkin.admin.stats.tierDays') }}</th>
                  <th class="px-4 py-2 font-medium">{{ t('checkin.admin.stats.tierCount') }}</th>
                  <th class="px-4 py-2 font-medium">{{ t('checkin.admin.stats.tierReward') }}</th>
                </tr></thead>
                <tbody>
                  <tr v-for="tier in tiers" :key="tier.days">
                    <td class="px-4 py-3">{{ t('checkin.admin.stats.days', { n: tier.days }) }}</td>
                    <td class="px-4 py-3 gc-num">{{ tier.count.toLocaleString() }}</td>
                    <td class="px-4 py-3">
                      <span v-if="tier.reward === null" class="surface-muted">{{ t('checkin.admin.stats.removed') }}</span>
                      <span v-else class="gc-num" :data-tip="exactCredit(tier.reward)">{{ money(tier.reward) }}</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p v-if="!tiers.length" class="py-4 text-center text-sm surface-muted">{{ t('checkin.admin.stats.noTiers') }}</p>
          </div>
        </section>

        <!-- 彩蛋：控制台里的像素小家伙，全站每天共用一个次数上限，同一人每天最多领一次 -->
        <form class="card workspace-shell" data-test="easter-egg" @submit.prevent="saveEgg">
          <header class="admin-checkin-head">
            <h2 class="text-lg font-semibold">{{ t('checkin.admin.easterEgg.title') }}</h2>
            <p class="mt-1 text-sm surface-muted">{{ t('checkin.admin.easterEgg.lead') }}</p>
          </header>
          <div class="admin-checkin-egg p-6">
            <div class="space-y-5">
              <label class="block">
                <span class="input-label">{{ t('checkin.admin.easterEgg.dailyLimit') }}</span>
                <input v-model.number="eggForm.daily_limit" type="number" step="1" required class="input" data-test="easter-egg-limit" />
              </label>
              <label class="block">
                <span class="input-label">{{ t('checkin.admin.easterEgg.reward') }}</span>
                <input v-model.number="eggForm.reward" type="number" step="any" required class="input" data-test="easter-egg-reward" />
              </label>
              <button type="submit" class="btn btn-primary" :disabled="eggSaving">{{ eggSaving ? t('checkin.admin.easterEgg.saving') : t('checkin.admin.easterEgg.save') }}</button>
            </div>
            <div class="admin-checkin-egg-tiles">
              <div v-for="tile in eggTiles" :key="tile.key" class="admin-checkin-tile" :data-tip="tile.tip">
                <span class="text-xs surface-muted">{{ tile.label }}</span>
                <strong class="gc-num text-2xl font-semibold">{{ tile.value }}</strong>
              </div>
            </div>
          </div>
        </form>

        <AdminAnnualReportCard />
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import AdminAnnualReportCard from '@/components/gotocc/annual/AdminAnnualReportCard.vue'
import AdminWelfarePanel from '@/components/gotocc/welfare/AdminWelfarePanel.vue'
import {
  getAdminCheckin, getAdminEasterEgg, updateAdminCheckinRules, updateAdminEasterEgg,
  type AdminCheckinView, type AdminEasterEggView, type CheckinRules, type EasterEggRules,
} from '@/api/admin/checkin'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage, extractI18nErrorMessage } from '@/utils/apiError'
import { exactCredit } from '@/utils/consoleTips'
import { withCreditUnit } from '@/utils/credits'

// 福利中心：最上面是福利包（自己取数）；下面改每日奖励和月累计里程碑（存在系统设置里，只影响之后的签到），看全站签到发放统计；
// 下面一块是控制台彩蛋：每天全站最多被发现几次、每次送多少，以及今天和累计的发现情况。
// 校验在后端：天数 1–31 且不重复，彩蛋次数是不小于 0 的整数，金额都不小于 0。金额写法与用户管理里的余额一致。
const { t } = useI18n()
const appStore = useAppStore()
const loading = ref(true)
const saving = ref(false)
const eggSaving = ref(false)
const loadError = ref('')
const view = ref<AdminCheckinView>()
const form = reactive<CheckinRules>({ daily_reward: 0, milestones: [] })
const egg = ref<AdminEasterEggView>()
const eggForm = reactive<EasterEggRules>({ daily_limit: 0, reward: 0 })

const money = (value: number) => withCreditUnit(value.toFixed(2))

function apply(next: AdminCheckinView) {
  view.value = next
  form.daily_reward = next.rules.daily_reward
  form.milestones = next.rules.milestones.map(milestone => ({ ...milestone }))
}

const tiles = computed(() => {
  const stats = view.value!.stats
  return [
    { key: 'users', label: t('checkin.admin.stats.users'), value: stats.users.toLocaleString(), tip: t('checkin.admin.stats.usersTip') },
    { key: 'checkins', label: t('checkin.admin.stats.checkins'), value: stats.checkins.toLocaleString(), tip: t('checkin.admin.stats.checkinsTip') },
    { key: 'total', label: t('checkin.admin.stats.total'), value: money(stats.total_reward), tip: exactCredit(stats.total_reward) },
    { key: 'daily', label: t('checkin.admin.stats.daily'), value: money(stats.daily_reward), tip: exactCredit(stats.daily_reward) },
    { key: 'milestone', label: t('checkin.admin.stats.milestone'), value: money(stats.milestone_reward), tip: exactCredit(stats.milestone_reward) },
  ]
})

// 现行规则里的档和记录里出现过的档合在一起按天数排；规则里已删掉的档奖励一栏标出来。
const tiers = computed(() => {
  const { rules, stats } = view.value!
  const days = [...new Set([...rules.milestones.map(milestone => milestone.days), ...stats.milestones.map(stat => stat.days)])].sort((a, b) => a - b)
  return days.map(day => ({
    days: day,
    count: stats.milestones.find(stat => stat.days === day)?.count ?? 0,
    reward: rules.milestones.find(milestone => milestone.days === day)?.reward ?? null,
  }))
})

function applyEgg(next: AdminEasterEggView) {
  egg.value = next
  eggForm.daily_limit = next.rules.daily_limit
  eggForm.reward = next.rules.reward
}

const eggTiles = computed(() => {
  const { rules, stats } = egg.value!
  return [
    { key: 'today', label: t('checkin.admin.easterEgg.today'), value: `${stats.today_found.toLocaleString()} / ${rules.daily_limit.toLocaleString()}`, tip: t('checkin.admin.easterEgg.todayTip', { date: stats.today }) },
    { key: 'found', label: t('checkin.admin.easterEgg.totalFound'), value: stats.total_found.toLocaleString(), tip: t('checkin.admin.easterEgg.totalFoundTip') },
    { key: 'total', label: t('checkin.admin.easterEgg.totalReward'), value: money(stats.total_reward), tip: exactCredit(stats.total_reward) },
  ]
})

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [checkin, easterEgg] = await Promise.all([getAdminCheckin(), getAdminEasterEgg()])
    apply(checkin)
    applyEgg(easterEgg)
  }
  catch (error) { loadError.value = extractApiErrorMessage(error, t('checkin.admin.loadFailed')) }
  finally { loading.value = false }
}

async function saveEgg() {
  eggSaving.value = true
  try {
    applyEgg(await updateAdminEasterEgg({ daily_limit: eggForm.daily_limit, reward: eggForm.reward }))
    appStore.showSuccess(t('checkin.admin.easterEgg.saved'))
  } catch (error) {
    appStore.showError(extractI18nErrorMessage(error, t, 'checkin.admin.errors', t('checkin.admin.easterEgg.saveFailed')))
  } finally {
    eggSaving.value = false
  }
}

async function save() {
  saving.value = true
  try {
    apply(await updateAdminCheckinRules({ daily_reward: form.daily_reward, milestones: form.milestones }))
    appStore.showSuccess(t('checkin.admin.rules.saved'))
  } catch (error) {
    appStore.showError(extractI18nErrorMessage(error, t, 'checkin.admin.errors', t('checkin.admin.saveFailed')))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.admin-checkin { display: flex; flex-direction: column; gap: 16px; min-width: 0; }
.admin-checkin-head { padding: 16px 24px; border-bottom: 1px solid var(--surface-edge); }
.admin-checkin-row { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.admin-checkin-days { width: 6rem; }
.admin-checkin-reward { width: 9rem; }
.admin-checkin-tiles { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 12px; }
.admin-checkin-tile { display: flex; min-width: 0; flex-direction: column; gap: 4px; border-radius: var(--surface-radius-card); padding: 14px 16px; background: var(--surface-soft); }
.admin-checkin-egg { display: grid; grid-template-columns: minmax(0, 20rem) minmax(0, 1fr); align-items: start; gap: 24px; }
.admin-checkin-egg-tiles { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
@media (max-width: 1023px) {
  .admin-checkin-tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .admin-checkin-egg { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 639px) {
  .admin-checkin-egg-tiles { grid-template-columns: minmax(0, 1fr); }
}
</style>

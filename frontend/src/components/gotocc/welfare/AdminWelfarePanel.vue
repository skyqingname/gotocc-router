<template>
  <section class="card workspace-shell awp" data-test="admin-welfare">
    <header class="awp-head">
      <div>
        <h2 class="text-lg font-semibold">{{ t('welfare.admin.title') }}</h2>
        <p class="mt-1 text-sm surface-muted">{{ t('welfare.admin.lead') }}</p>
      </div>
      <button type="button" class="btn btn-primary" data-test="admin-welfare-create" :disabled="!view" @click="openCreate"><Icon name="plus" size="sm" />{{ t('welfare.admin.create') }}</button>
    </header>

    <p v-if="error" role="alert" class="p-6 text-sm text-red-600">{{ error }}<button type="button" class="btn btn-secondary btn-sm ml-3" @click="load">{{ t('common.retry') }}</button></p>
    <div v-else-if="!view" class="flex justify-center py-12"><LoadingSpinner /></div>
    <div v-else class="p-6">
      <div class="awp-tiles">
        <div v-for="tile in tiles" :key="tile.key" class="awp-tile">
          <span class="text-xs surface-muted">{{ tile.label }}</span>
          <strong class="text-2xl font-semibold">{{ tile.value }}</strong>
        </div>
      </div>

      <p v-if="!view.items.length" class="py-10 text-center text-sm surface-muted">{{ t('welfare.admin.empty') }}</p>
      <div v-else class="record-table-scroll mt-6 overflow-x-auto" :class="{ 'opacity-60': loading }">
        <table class="record-table w-full min-w-max text-left text-sm">
          <thead><tr class="surface-muted">
            <th v-for="column in COLUMNS" :key="column" class="px-4 py-2 font-medium">{{ t(`welfare.admin.columns.${column}`) }}</th>
          </tr></thead>
          <tbody>
            <tr v-for="item in view.items" :key="item.id" data-test="admin-welfare-row">
              <td class="px-4 py-3">
                <p class="max-w-[12rem] truncate font-medium" :title="item.title">{{ item.title }}</p>
                <p class="mt-0.5 text-xs surface-muted">{{ t('welfare.issue', { n: item.issue_no }) }}</p>
              </td>
              <td class="px-4 py-3 gc-num">{{ formatPackAmount(item.amount) }}</td>
              <td class="px-4 py-3">
                <span class="gc-num">{{ item.claimed_count }} / {{ item.total_count }}</span>
                <span class="awp-meter"><i :style="{ width: `${(item.claimed_count / item.total_count) * 100}%` }"></i></span>
              </td>
              <td class="px-4 py-3 gc-num">{{ item.double_chance ? t('welfare.admin.doubled', { chance: item.double_chance, n: item.doubled_count }) : t('welfare.admin.doubleOff') }}</td>
              <td class="px-4 py-3 gc-num">
                <p>{{ formatPackAmount(item.sent_amount) }}</p>
                <p class="mt-0.5 text-xs surface-muted">{{ t('welfare.admin.redeemedOf', { amount: formatPackAmount(item.redeemed_amount) }) }}</p>
              </td>
              <td class="px-4 py-3 gc-num">
                <p>{{ formatZonedShort(item.opens_at, view.timezone) }}</p>
                <p class="mt-0.5 surface-muted">{{ formatZonedShort(item.closes_at, view.timezone) }}</p>
              </td>
              <td class="px-4 py-3"><span class="badge" :class="STATUS_BADGES[item.status]">{{ t(`welfare.admin.status.${item.status}`) }}</span></td>
              <td class="px-4 py-3">
                <div class="flex gap-1">
                  <button type="button" class="table-action row-secondary" @click="claimsOf = item">{{ t('welfare.admin.claims') }}</button>
                  <button type="button" class="table-action row-secondary" @click="openEdit(item)">{{ t('welfare.admin.edit') }}</button>
                  <button v-if="item.claimed_count === 0" type="button" class="table-action row-secondary" @click="removing = item">{{ t('welfare.admin.remove') }}</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <Pagination v-if="view.total > PAGE_SIZE" class="mt-4" embedded :page="page" :total="view.total" :page-size="PAGE_SIZE" :show-page-size-selector="false" @update:page="turn" />
    </div>

    <BaseDialog :show="editing !== null" :title="editing?.id ? t('welfare.admin.form.editTitle', { n: editing.issueNo }) : t('welfare.admin.form.createTitle')" @close="editing = null">
      <form v-if="editing && view" id="welfare-pack-form" class="space-y-5" data-test="admin-welfare-form" @submit.prevent="save">
        <label class="block">
          <span class="input-label">{{ t('welfare.admin.form.title') }}</span>
          <input v-model="form.title" type="text" required class="input" data-test="welfare-title" />
        </label>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <label class="block">
            <span class="input-label">{{ t('welfare.admin.form.amount') }}</span>
            <input v-model.number="form.amount" type="number" step="any" required class="input" data-test="welfare-amount" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('welfare.admin.form.count') }}</span>
            <input v-model.number="form.total_count" type="number" step="1" required class="input" data-test="welfare-count" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('welfare.admin.form.chance') }}</span>
            <input v-model.number="form.double_chance" type="number" step="1" required class="input" data-test="welfare-chance" />
          </label>
        </div>
        <p class="awp-budget">{{ t('welfare.admin.form.budget', budget) }}<br /><span class="surface-muted">{{ t('welfare.admin.form.chanceHint') }}</span></p>
        <div>
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <span class="input-label">{{ t('welfare.admin.form.opensAt') }}</span>
              <DateTimePicker v-model="form.opens" type="datetime-local" class="input w-full" :aria-label="t('welfare.admin.form.opensAt')" />
            </div>
            <div>
              <span class="input-label">{{ t('welfare.admin.form.closesAt') }}</span>
              <DateTimePicker v-model="form.closes" type="datetime-local" class="input w-full" :aria-label="t('welfare.admin.form.closesAt')" />
            </div>
          </div>
          <p class="mt-2 text-xs surface-muted">{{ t('welfare.admin.form.timezone', { tz: view.timezone }) }}</p>
        </div>
        <div class="flex items-start justify-between gap-4">
          <div>
            <p class="text-sm font-medium">{{ t('welfare.admin.form.requireRecharge') }}</p>
            <p class="mt-1 text-xs surface-muted">{{ t('welfare.admin.form.requireRechargeHint') }}</p>
          </div>
          <Toggle v-model="form.require_recharge" :aria-label="t('welfare.admin.form.requireRecharge')" />
        </div>
        <p v-if="editing.claimed" class="text-xs surface-muted">{{ t('welfare.admin.form.claimedHint', { n: editing.claimed }) }}</p>
      </form>
      <template #footer>
        <button type="button" class="btn btn-secondary" @click="editing = null">{{ t('common.cancel') }}</button>
        <button type="submit" form="welfare-pack-form" class="btn btn-primary" data-test="welfare-save" :disabled="saving">{{ saving ? t('welfare.admin.form.saving') : t('welfare.admin.form.save') }}</button>
      </template>
    </BaseDialog>

    <ConfirmDialog
      :show="removing !== null"
      :title="t('welfare.admin.removeTitle', { n: removing?.issue_no })"
      :message="t('welfare.admin.removeMessage', { n: removing?.issue_no, title: removing?.title })"
      :confirm-text="t('welfare.admin.remove')"
      danger
      @confirm="remove"
      @cancel="removing = null"
    />
    <AdminWelfareClaims v-if="view" :pack="claimsOf" :timezone="view.timezone" @close="claimsOf = null" />
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import DateTimePicker from '@/components/common/DateTimePicker.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'
import { createWelfarePack, deleteWelfarePack, listWelfarePacks, updateWelfarePack, type AdminWelfareOverview, type AdminWelfarePack } from '@/api/admin/welfare'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage, extractI18nErrorMessage } from '@/utils/apiError'
import AdminWelfareClaims from './AdminWelfareClaims.vue'
import { formatPackAmount, formatZonedShort, fromZonedInput, toZonedInput } from './welfareFormat'
import defaults from '../../../../../welfare-pack.json'

// 福利包管理：每期的份数、金额、翻倍概率和开放时段。新一期默认沿用上一期的设置并接在它后面；
// 校验都在后端，时间按站点时区填写。
const PAGE_SIZE = 10
const DAY_MS = 24 * 3600 * 1000
const COLUMNS = ['pack', 'amount', 'progress', 'double', 'sent', 'period', 'status', 'actions'] as const
const STATUS_BADGES = { upcoming: 'badge-primary', open: 'badge-success', ended: 'badge-gray' }

const { t } = useI18n()
const app = useAppStore()
const view = shallowRef<AdminWelfareOverview | null>(null)
const page = ref(1)
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const editing = shallowRef<{ id: number; issueNo: number; claimed: number } | null>(null)
const removing = shallowRef<AdminWelfarePack | null>(null)
const claimsOf = shallowRef<AdminWelfarePack | null>(null)
const form = reactive({ title: '', amount: 0, total_count: 0, double_chance: 0, require_recharge: true, opens: '', closes: '' })

const tiles = computed(() => {
  const stats = view.value!.stats
  return [
    { key: 'total', label: t('welfare.admin.stats.total'), value: formatPackAmount(stats.total_amount) },
    { key: 'redeemed', label: t('welfare.admin.stats.redeemed'), value: formatPackAmount(stats.redeemed_amount) },
    { key: 'claimed', label: t('welfare.admin.stats.claimed'), value: stats.claimed_count.toLocaleString() },
    { key: 'users', label: t('welfare.admin.stats.users'), value: stats.user_count.toLocaleString() },
    { key: 'opened', label: t('welfare.admin.stats.opened'), value: stats.opened_count.toLocaleString() },
  ]
})
const budget = computed(() => {
  const base = form.amount * form.total_count
  return { expected: formatPackAmount(base * (1 + form.double_chance / 100)), max: formatPackAmount(form.double_chance > 0 ? base * 2 : base) }
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    view.value = await listWelfarePacks(page.value, PAGE_SIZE)
  } catch (err) {
    error.value = extractApiErrorMessage(err, t('welfare.admin.loadFailed'))
  } finally {
    loading.value = false
  }
}

function turn(next: number) {
  page.value = next
  void load()
}

function fill(source: Pick<AdminWelfarePack, 'title' | 'amount' | 'total_count' | 'double_chance' | 'require_recharge'>, opensAt: string, closesAt: string) {
  const { timezone } = view.value!
  Object.assign(form, {
    title: source.title, amount: source.amount, total_count: source.total_count, double_chance: source.double_chance, require_recharge: source.require_recharge,
    opens: toZonedInput(opensAt, timezone), closes: toZonedInput(closesAt, timezone),
  })
}

// 列表按期号从大到小，最近一期在第一页第一行。
async function openCreate() {
  const latest = (page.value === 1 ? view.value! : await listWelfarePacks(1, 1)).items[0]
  const start = Math.max(Date.parse(view.value!.server_time), latest ? Date.parse(latest.closes_at) : 0)
  fill(latest ?? { ...defaults.first_pack, title: t('welfare.title') }, new Date(start).toISOString(), new Date(start + defaults.window_days * DAY_MS).toISOString())
  editing.value = { id: 0, issueNo: 0, claimed: 0 }
}

function openEdit(item: AdminWelfarePack) {
  fill(item, item.opens_at, item.closes_at)
  editing.value = { id: item.id, issueNo: item.issue_no, claimed: item.claimed_count }
}

async function save() {
  const { opens, closes, ...fields } = form
  if (!opens || !closes || opens >= closes) {
    app.showError(t('welfare.admin.errors.WELFARE_TIME_INVALID'))
    return
  }
  saving.value = true
  try {
    const { id } = editing.value!
    const { timezone } = view.value!
    const input = { ...fields, opens_at: fromZonedInput(opens, timezone), closes_at: fromZonedInput(closes, timezone) }
    const saved = id ? await updateWelfarePack(id, input) : await createWelfarePack(input)
    app.showSuccess(t(id ? 'welfare.admin.form.updated' : 'welfare.admin.form.created', { n: saved.issue_no }))
    editing.value = null
    if (!id) page.value = 1
    await load()
  } catch (err) {
    app.showError(extractI18nErrorMessage(err, t, 'welfare.admin.errors', t('welfare.admin.form.failed')))
  } finally {
    saving.value = false
  }
}

async function remove() {
  const item = removing.value!
  removing.value = null
  try {
    await deleteWelfarePack(item.id)
    app.showSuccess(t('welfare.admin.removed', { n: item.issue_no }))
  } catch (err) {
    app.showError(extractI18nErrorMessage(err, t, 'welfare.admin.errors', t('welfare.admin.form.failed')))
  }
  await load()
}

onMounted(load)
</script>

<style scoped>
.awp-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; border-bottom: 1px solid var(--surface-edge); padding: 16px 24px; }
.awp-tiles { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 12px; }
.awp-tile { display: flex; min-width: 0; flex-direction: column; gap: 4px; border-radius: var(--surface-radius-card); padding: 14px 16px; background: var(--surface-soft); }
.awp-meter { display: block; height: 4px; width: 88px; margin-top: 6px; overflow: hidden; border-radius: 9999px; background: var(--surface-edge); }
.awp-meter > i { display: block; height: 100%; border-radius: inherit; --console-mark: #f97316; background: var(--console-mark); }
.awp-budget { border-radius: var(--surface-radius-item); padding: 10px 14px; font-size: 13px; line-height: 1.7; background: var(--surface-soft); }
@media (max-width: 1023px) { .awp-tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>

<template>
  <div class="space-y-4">
    <!-- Filter row matching reference layout -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="filter-bar w-full">
        <div class="filter-field filter-field--search relative">
          <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 surface-muted" />
          <input
            v-model="keyword"
            type="text"
            class="input w-full pl-9"
            :placeholder="t('invoiceCenter.orders.searchPlaceholder')"
            @keydown.enter="handleSearch"
          />
        </div>
        <div class="filter-field">
          <Select :searchable="false" v-model="scope" :options="scopeOptions" @change="handleSearch" />
        </div>
        <button type="button" class="btn btn-secondary" :disabled="loading" :title="t('common.refresh')" @click="fetchOrders">
          <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
        </button>
      </div>
      <p class="text-xs surface-muted">{{ t('invoiceCenter.orders.partialHint') }}</p>
    </div>

    <!-- Main unified table card -->
    <div class="card overflow-hidden">
      <!-- Selection & apply header bar -->
      <div class="flex flex-wrap items-center justify-between gap-4 border-b border-[var(--surface-edge)] px-5 py-4">
        <div class="flex items-start gap-3">
          <input
            type="checkbox"
            class="mt-0.5 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 disabled:opacity-40 dark:border-dark-600"
            :checked="allPageSelectableChecked"
            :indeterminate="somePageSelectableChecked && !allPageSelectableChecked"
            :disabled="selectableOnPage.length === 0 || (atSelectionLimit && !somePageSelectableChecked)"
            @change="toggleSelectAllOnPage"
          />
          <div>
            <div class="flex items-center gap-2 text-sm font-medium text-gray-900 dark:text-white">
              <span>{{ t('invoiceCenter.orders.selectedCount', { count: selectedList.length }) }}</span>
              <span v-if="maxOrders && atSelectionLimit" class="text-xs surface-muted" role="status">{{ t('invoiceCenter.orders.selectionLimit', { count: maxOrders }) }}</span>
              <button
                v-if="selectedList.length > 0"
                type="button"
                class="text-xs font-normal text-primary-600 hover:text-primary-700 dark:text-primary-400"
                @click="clearSelection"
              >
                {{ t('invoiceCenter.orders.clearSelection') }}
              </button>
            </div>
            <div class="mt-0.5 text-xs surface-muted">
              {{ t('invoiceCenter.orders.minAmountTip', { amount: selectedList.length ? formatInvoiceMoney(minAmount, selectedCurrency) : minAmount.toFixed(2) }) }}
            </div>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-4">
          <div class="text-right">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.orders.selectedTotal') }}</div>
            <div class="text-xl font-bold tabular-nums text-gray-900 dark:text-white">
              {{ selectedList.length ? formatInvoiceMoney(selectedTotal, selectedCurrency) : '0.00' }}
            </div>
            <div
              v-if="selectedList.length > 0 && selectedTotal < minAmount"
              class="text-[11px] text-amber-600 dark:text-amber-400"
            >
              {{ t('invoiceCenter.orders.belowMinWarning', { diff: formatInvoiceMoney(roundMoney(minAmount - selectedTotal), selectedCurrency) }) }}
            </div>
          </div>
          <button
            v-support-readonly
            type="button"
            class="btn btn-primary px-5"
            :disabled="!canOpenApply"
            @click="applyDialogOpen = true"
          >
            {{ t('invoiceCenter.orders.applyButton') }}
          </button>
        </div>
      </div>

      <!-- Orders table -->
      <div v-if="loading && orders.length === 0" class="divide-y divide-[var(--surface-edge)]">
        <div v-for="i in 3" :key="i" class="space-y-2 px-5 py-4">
          <Skeleton :width="'38%'" :height="15" />
          <Skeleton :width="'55%'" :height="12" />
        </div>
      </div>

      <div v-else-if="orders.length === 0" class="p-8">
        <EmptyState
          :title="scope === 'invoiceable' ? t('invoiceCenter.orders.emptyInvoiceableTitle') : t('invoiceCenter.orders.emptyAllTitle')"
          :description="scope === 'invoiceable' ? t('invoiceCenter.orders.emptyInvoiceableDesc') : t('invoiceCenter.orders.emptyAllDesc')"
        >
          <template v-if="scope === 'invoiceable'" #action>
            <button type="button" class="btn btn-secondary btn-sm" @click="switchToAllOrders">
              {{ t('invoiceCenter.orders.switchToAll') }}
            </button>
          </template>
        </EmptyState>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="record-table min-w-full text-sm">
          <thead>
            <tr class="text-left text-xs font-medium surface-muted">
              <th class="w-11 px-4 py-3" />
              <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.orders.cols.orderInfo') }}</th>
              <th class="whitespace-nowrap px-4 py-3 text-right">{{ t('invoiceCenter.orders.cols.principal') }}</th>
              <th class="whitespace-nowrap px-4 py-3 text-right">{{ t('invoiceCenter.orders.cols.invoiced') }}</th>
              <th class="whitespace-nowrap px-4 py-3 text-right">{{ t('invoiceCenter.orders.cols.pending') }}</th>
              <th class="whitespace-nowrap px-4 py-3 text-right">{{ t('invoiceCenter.orders.cols.remaining') }}</th>
              <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.orders.cols.status') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="row in orders"
              :key="row.order_key"
              :aria-selected="selectedMap.has(row.order_key)"
            >
              <td class="px-4 py-4 align-middle">
                <input
                  type="checkbox"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 disabled:cursor-not-allowed disabled:opacity-35 dark:border-dark-600"
                  :checked="selectedMap.has(row.order_key)"
                  :disabled="!isRowSelectable(row)"
                  :title="rowDisabledTip(row)"
                  @change="toggleRow(row)"
                />
              </td>
              <td class="px-4 py-3.5 align-middle">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-mono text-sm font-medium text-gray-900 dark:text-white">{{ row.order_no }}</span>
                  <span class="inline-flex items-center rounded bg-gray-100 px-1.5 py-0.5 text-[11px] text-gray-600 dark:bg-dark-700 dark:text-dark-300">
                    {{ sourceLabel(row) }}
                  </span>
                  <span
                    v-if="row.order_type === 'subscription'"
                    class="inline-flex items-center rounded bg-indigo-50 px-1.5 py-0.5 text-[11px] text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300"
                  >
                    {{ row.plan_name || t('invoiceCenter.orders.source.subscription') }}
                  </span>
                </div>
                <div class="mt-0.5 flex flex-wrap items-center gap-x-2.5 gap-y-0.5 text-xs surface-muted">
                  <span>{{ formatInvoiceDateTime(row.created_at) }}</span>
                  <span v-if="row.bonus_amount > 0">
                    {{ t('invoiceCenter.orders.meta.bonusExcluded', { amount: withCreditUnit(row.bonus_amount.toFixed(2)) }) }}
                  </span>
                  <span v-if="row.fee_rate > 0">
                    {{ t('invoiceCenter.orders.meta.paidWithFee', { amount: formatInvoiceMoney(row.pay_amount, row.currency), rate: row.fee_rate }) }}
                  </span>
                  <span v-if="row.refund_amount > 0" class="text-amber-600 dark:text-amber-400">
                    {{ t('invoiceCenter.orders.meta.refunded', { amount: withCreditUnit(row.refund_amount.toFixed(2)) }) }}
                  </span>
                </div>
              </td>
              <td class="whitespace-nowrap px-4 py-3.5 text-right align-middle tabular-nums">
                <div class="text-gray-900 dark:text-white">
                  {{ formatInvoiceMoney(row.principal_amount, row.currency) }}
                </div>
                <div v-if="row.principal_amount === 0 && row.pay_amount > 0" class="text-[11px] surface-muted">
                  {{ t('invoiceCenter.orders.meta.payAmount', { amount: formatInvoiceMoney(row.pay_amount, row.currency) }) }}
                </div>
                <div v-else-if="row.principal_amount === 0 && row.credited_amount > 0" class="text-[11px] surface-muted">
                  {{ t('invoiceCenter.orders.meta.credited', { amount: withCreditUnit(row.credited_amount.toFixed(2)) }) }}
                </div>
              </td>
              <td class="whitespace-nowrap px-4 py-3.5 text-right align-middle tabular-nums surface-muted">
                {{ formatInvoiceMoney(row.invoiced_amount, row.currency) }}
              </td>
              <td class="whitespace-nowrap px-4 py-3.5 text-right align-middle tabular-nums surface-muted">
                {{ formatInvoiceMoney(row.pending_amount, row.currency) }}
              </td>
              <td
                class="whitespace-nowrap px-4 py-3.5 text-right align-middle font-semibold tabular-nums"
                :class="row.remaining_amount > 0 ? 'text-gray-900 dark:text-white' : 'surface-muted'"
              >
                {{ formatInvoiceMoney(row.remaining_amount, row.currency) }}
              </td>
              <td class="whitespace-nowrap px-4 py-3.5 align-middle">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="inline-flex items-center gap-1.5 text-xs font-medium" :class="rowStatusTextClass(row)">
                    <span class="h-1.5 w-1.5 rounded-full" :class="rowStatusDotClass(row)" />
                    <span>{{ rowStatusLabel(row) }}</span>
                  </span>
                  <button
                    v-if="row.order_kind === 'payment' && row.order_status === 'PENDING' && row.payment_order_id"
                    v-support-readonly
                    type="button"
                    class="table-action table-action-warning"
                    @click="cancelOrderTarget = row"
                  >
                    <Icon name="x" size="sm" />
                    <span>{{ t('payment.orders.cancel') }}</span>
                  </button>
                  <button
                    v-if="canRequestRefund(row)"
                    v-support-readonly
                    type="button"
                    class="table-action"
                    @click="openRefundDialog(row)"
                  >
                    <Icon name="dollar" size="sm" />
                    <span>{{ t('payment.orders.requestRefund') }}</span>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <Pagination
        v-if="pagination.total > 0"
        embedded
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        @update:page="handlePageChange"
        @update:pageSize="handlePageSizeChange"
      />
    </div>

    <!-- Apply Invoice Dialog -->
    <InvoiceApplyDialog
      :show="applyDialogOpen"
      :orders="selectedList"
      :titles="titles"
      :min-amount="minAmount"
      :max-orders="maxOrders"
      :default-email="defaultEmail"
      @close="applyDialogOpen = false"
      @submitted="handleInvoiceSubmitted"
    />

    <!-- Cancel Pending Payment Order Dialog -->
    <BaseDialog :show="!!cancelOrderTarget" :title="t('payment.orders.cancel')" width="narrow" @close="cancelOrderTarget = null">
      <p class="text-sm surface-muted">{{ t('payment.confirmCancel') }}</p>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="orderActionLoading" @click="cancelOrderTarget = null">{{ t('common.cancel') }}</button>
          <button v-support-readonly type="button" class="btn btn-danger" :disabled="orderActionLoading" @click="confirmCancelOrder">
            {{ orderActionLoading ? t('common.processing') : t('payment.orders.cancel') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Request Refund Dialog -->
    <BaseDialog :show="!!refundOrderTarget" :title="t('payment.orders.requestRefund')" @close="refundOrderTarget = null">
      <div v-if="refundOrderTarget" class="space-y-4">
        <div class="rounded-xl surface-inset p-4">
          <div class="flex justify-between text-sm">
            <span class="surface-muted">{{ t('payment.orders.orderNo') }}</span>
            <span class="font-mono text-gray-900 dark:text-white">{{ refundOrderTarget.order_no }}</span>
          </div>
          <div class="mt-2 flex justify-between text-sm">
            <span class="surface-muted">{{ t('payment.orders.amount') }}</span>
            <span class="text-gray-900 dark:text-white">{{ withCreditUnit(refundOrderTarget.credited_amount.toFixed(2)) }}</span>
          </div>
        </div>
        <div>
          <label class="input-label">{{ t('payment.refundReason') }}</label>
          <textarea v-model="refundReason" rows="3" class="input mt-1 w-full" :placeholder="t('payment.refundReasonPlaceholder')" />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="orderActionLoading" @click="refundOrderTarget = null">{{ t('common.cancel') }}</button>
          <button v-support-readonly type="button" class="btn btn-primary" :disabled="orderActionLoading || !refundReason.trim()" @click="confirmRefundOrder">
            {{ orderActionLoading ? t('common.processing') : t('payment.orders.requestRefund') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import Skeleton from '@/components/common/Skeleton.vue'
import Icon from '@/components/icons/Icon.vue'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import { invoiceAPI, type InvoiceOrderItem, type InvoiceOrderScope, type InvoiceRequest, type InvoiceTitle } from '@/api/invoices'
import { paymentAPI } from '@/api/payment'
import { useAppStore } from '@/stores'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { withCreditUnit } from '@/utils/credits'
import InvoiceApplyDialog from './InvoiceApplyDialog.vue'
import { formatInvoiceDateTime, formatInvoiceMoney, roundMoney } from './invoiceFormat'

const props = defineProps<{
  minAmount: number
  maxOrders: number
  titles: InvoiceTitle[]
  defaultEmail?: string
  refreshTick: number
}>()

const emit = defineEmits<{
  submitted: [request: InvoiceRequest, savedNewTitle: boolean]
}>()

const { t } = useI18n()
const appStore = useAppStore()
const loading = ref(false)
const keyword = ref('')
const scope = ref<InvoiceOrderScope>('invoiceable')
const orders = ref<InvoiceOrderItem[]>([])
const pagination = reactive({ page: 1, page_size: 20, total: 0 })
const selectedMap = ref<Map<string, InvoiceOrderItem>>(new Map())
const applyDialogOpen = ref(false)

const refundEligibleProviders = ref<Set<string>>(new Set())
const cancelOrderTarget = ref<InvoiceOrderItem | null>(null)
const refundOrderTarget = ref<InvoiceOrderItem | null>(null)
const refundReason = ref('')
const orderActionLoading = ref(false)

const scopeOptions = computed(() => [
  { value: 'invoiceable', label: t('invoiceCenter.orders.scope.invoiceable') },
  { value: 'all', label: t('invoiceCenter.orders.scope.all') },
  { value: 'invoiced', label: t('invoiceCenter.orders.scope.invoiced') },
  { value: 'pending', label: t('invoiceCenter.orders.scope.pending') },
  { value: 'completed', label: t('invoiceCenter.orders.scope.completed') },
  { value: 'refunded', label: t('invoiceCenter.orders.scope.refunded') },
  { value: 'failed', label: t('invoiceCenter.orders.scope.failed') },
])

const selectedList = computed(() => [...selectedMap.value.values()])
const selectedCurrency = computed(() => selectedList.value[0]?.currency || orders.value[0]?.currency || 'CNY')
const selectedTotal = computed(() =>
  roundMoney(selectedList.value.reduce((sum, item) => sum + Number(item.remaining_amount || 0), 0)),
)
const atSelectionLimit = computed(() => selectedList.value.length >= props.maxOrders)
const canOpenApply = computed(() => selectedList.value.length > 0 && selectedList.value.length <= props.maxOrders && selectedTotal.value >= roundMoney(props.minAmount))

const selectableOnPage = computed(() =>
  orders.value.filter(row => row.invoiceable && (selectedList.value.length === 0 || row.currency === selectedCurrency.value)),
)

const allPageSelectableChecked = computed(() =>
  selectableOnPage.value.length > 0 && selectableOnPage.value.every(row => selectedMap.value.has(row.order_key)),
)

const somePageSelectableChecked = computed(() =>
  selectableOnPage.value.some(row => selectedMap.value.has(row.order_key)),
)

function isRowSelectable(row: InvoiceOrderItem): boolean {
  if (!row.invoiceable) return false
  if (selectedMap.value.has(row.order_key)) return true
  if (atSelectionLimit.value) return false
  if (selectedList.value.length > 0 && row.currency !== selectedCurrency.value) return false
  return true
}

function rowDisabledTip(row: InvoiceOrderItem): string | undefined {
  if (!row.invoiceable) return rowStatusLabel(row)
  if (props.maxOrders && atSelectionLimit.value && !selectedMap.value.has(row.order_key)) return t('invoiceCenter.orders.selectionLimit', { count: props.maxOrders })
  if (selectedList.value.length > 0 && row.currency !== selectedCurrency.value) {
    return t('invoiceCenter.orders.currencyMismatch')
  }
  return undefined
}

function toggleRow(row: InvoiceOrderItem) {
  if (!isRowSelectable(row)) return
  const next = new Map(selectedMap.value)
  if (next.has(row.order_key)) {
    next.delete(row.order_key)
  } else {
    next.set(row.order_key, row)
  }
  selectedMap.value = next
}

function toggleSelectAllOnPage() {
  const next = new Map(selectedMap.value)
  if (allPageSelectableChecked.value || atSelectionLimit.value) {
    for (const row of selectableOnPage.value) {
      next.delete(row.order_key)
    }
  } else {
    const targetCurrency = selectedList.value[0]?.currency || selectableOnPage.value[0]?.currency
    for (const row of selectableOnPage.value) {
      if (next.size >= props.maxOrders) break
      if (!targetCurrency || row.currency === targetCurrency) {
        next.set(row.order_key, row)
      }
    }
  }
  selectedMap.value = next
}

function clearSelection() {
  selectedMap.value = new Map()
}

function sourceLabel(row: InvoiceOrderItem): string {
  if (row.order_kind === 'shop') return t('invoiceCenter.orders.source.shop')
  if (row.order_source === 'redeem') return t('invoiceCenter.orders.source.redeem')
  if (row.payment_type) {
    const key = `payment.methods.${row.payment_type}`
    const label = t(key)
    if (label !== key) return label
  }
  return t('invoiceCenter.orders.source.payment')
}

function rowStatusLabel(row: InvoiceOrderItem): string {
  if (row.invoice_status === 'not_invoiceable' && row.ineligible_reason) {
    return t(`invoiceCenter.orders.ineligible.${row.ineligible_reason}`)
  }
  return t(`invoiceCenter.orders.status.${row.invoice_status}`)
}

function rowStatusTextClass(row: InvoiceOrderItem): string {
  switch (row.invoice_status) {
    case 'invoiceable': return 'text-emerald-600 dark:text-emerald-400'
    case 'partial_invoiced': return 'text-primary-600 dark:text-primary-400'
    case 'pending_review': return 'text-amber-600 dark:text-amber-400'
    case 'invoiced': return 'surface-muted'
    default:
      if (row.ineligible_reason === 'unpaid' || row.ineligible_reason === 'refunding' || row.ineligible_reason === 'manual_shop') {
        return 'text-amber-600 dark:text-amber-400'
      }
      return 'surface-muted'
  }
}

function rowStatusDotClass(row: InvoiceOrderItem): string {
  switch (row.invoice_status) {
    case 'invoiceable': return 'bg-emerald-500'
    case 'partial_invoiced': return 'bg-primary-500'
    case 'pending_review': return 'bg-amber-500'
    case 'invoiced': return 'bg-gray-400'
    default:
      if (row.ineligible_reason === 'unpaid' || row.ineligible_reason === 'refunding' || row.ineligible_reason === 'manual_shop') {
        return 'bg-amber-500'
      }
      return 'bg-gray-400'
  }
}

function canRequestRefund(row: InvoiceOrderItem): boolean {
  if (row.order_kind !== 'payment' || !row.payment_order_id) return false
  if (row.order_source === 'redeem' || row.order_type !== 'balance') return false
  if (row.order_status !== 'COMPLETED') return false
  if (!row.provider_instance_id) return false
  return refundEligibleProviders.value.has(row.provider_instance_id)
}

async function fetchOrders() {
  loading.value = true
  try {
    const res = await invoiceAPI.listOrders({
      page: pagination.page,
      page_size: pagination.page_size,
      scope: scope.value,
      keyword: keyword.value.trim() || undefined,
    })
    orders.value = res.items || []
    pagination.total = res.total || 0

    // Refresh any selected entries present on this page so remaining amounts stay accurate.
    if (selectedMap.value.size > 0) {
      const next = new Map(selectedMap.value)
      for (const row of orders.value) {
        if (!next.has(row.order_key)) continue
        if (row.invoiceable) next.set(row.order_key, row)
        else next.delete(row.order_key)
      }
      selectedMap.value = next
    }
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  pagination.page = 1
  void fetchOrders()
}

function switchToAllOrders() {
  scope.value = 'all'
  pagination.page = 1
  void fetchOrders()
}

function handlePageChange(page: number) {
  pagination.page = page
  void fetchOrders()
}

function handlePageSizeChange(size: number) {
  pagination.page_size = size
  pagination.page = 1
  void fetchOrders()
}

async function handleInvoiceSubmitted(request: InvoiceRequest, savedNewTitle: boolean) {
  applyDialogOpen.value = false
  selectedMap.value = new Map()
  await fetchOrders()
  emit('submitted', request, savedNewTitle)
}

async function confirmCancelOrder() {
  if (!cancelOrderTarget.value?.payment_order_id || orderActionLoading.value) return
  orderActionLoading.value = true
  try {
    await paymentAPI.cancelOrder(cancelOrderTarget.value.payment_order_id)
    appStore.showSuccess(t('common.success'))
    cancelOrderTarget.value = null
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    orderActionLoading.value = false
  }
}

function openRefundDialog(row: InvoiceOrderItem) {
  refundOrderTarget.value = row
  refundReason.value = ''
}

async function confirmRefundOrder() {
  if (!refundOrderTarget.value?.payment_order_id || !refundReason.value.trim() || orderActionLoading.value) return
  orderActionLoading.value = true
  try {
    await paymentAPI.requestRefund(refundOrderTarget.value.payment_order_id, { reason: refundReason.value.trim() })
    appStore.showSuccess(t('common.success'))
    refundOrderTarget.value = null
    refundReason.value = ''
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    orderActionLoading.value = false
  }
}

async function loadRefundEligibility() {
  try {
    const res = await paymentAPI.getRefundEligibleProviders()
    refundEligibleProviders.value = new Set(res.data.provider_instance_ids || [])
  } catch {
    // Default to hiding refund buttons if payment provider lookup is unavailable.
  }
}

watch(() => props.refreshTick, () => { void fetchOrders() })
onMounted(() => {
  void fetchOrders()
  void loadRefundEligibility()
})
</script>

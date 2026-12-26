<template>
  <div class="space-y-4">
    <!-- Filter bar -->
    <div class="filter-bar w-full">
      <div class="filter-field filter-field--search relative">
        <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 surface-muted" />
        <input
          v-model="keyword"
          type="text"
          class="input w-full pl-9"
          :placeholder="t('invoiceCenter.records.searchPlaceholder')"
          @keydown.enter="handleSearch"
        />
      </div>
      <div class="filter-field">
        <Select :searchable="false" v-model="statusFilter" :options="statusOptions" @change="handleSearch" />
      </div>
      <button type="button" class="btn btn-secondary" :disabled="loading" :title="t('common.refresh')" @click="fetchRecords">
        <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
      </button>
    </div>

    <!-- Records card -->
    <div class="card overflow-hidden">
      <div v-if="loading && records.length === 0" class="divide-y divide-[var(--surface-edge)]">
        <div v-for="i in 3" :key="i" class="space-y-2 px-5 py-4">
          <Skeleton :width="'35%'" :height="15" />
          <Skeleton :width="'60%'" :height="12" />
        </div>
      </div>

      <div v-else-if="records.length === 0" class="p-8">
        <EmptyState
          :title="t('invoiceCenter.records.emptyTitle')"
          :description="t('invoiceCenter.records.emptyDesc')"
        />
      </div>

      <div v-else class="overflow-x-auto">
        <table class="record-table min-w-full text-sm">
          <thead>
            <tr class="text-left text-xs font-medium surface-muted">
              <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.records.cols.requestInfo') }}</th>
              <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.records.cols.titleInfo') }}</th>
              <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.records.cols.orders') }}</th>
              <th class="whitespace-nowrap px-4 py-3 text-right">{{ t('invoiceCenter.records.cols.amount') }}</th>
              <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.records.cols.status') }}</th>
              <th class="whitespace-nowrap px-4 py-3 text-right">{{ t('invoiceCenter.records.cols.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in records" :key="row.id">
              <td class="whitespace-nowrap px-4 py-3.5 align-top">
                <div class="font-mono text-sm font-medium text-gray-900 dark:text-white">{{ row.request_no }}</div>
                <div class="mt-0.5 text-xs surface-muted">{{ formatInvoiceDateTime(row.created_at) }}</div>
                <div v-if="row.invoice_no" class="mt-1 font-mono text-xs text-emerald-700 dark:text-emerald-400">
                  {{ t('invoiceCenter.records.invoiceNo') }}: {{ row.invoice_no }}
                </div>
              </td>
              <td class="max-w-xs px-4 py-3.5 align-top">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span
                    class="inline-flex items-center rounded px-1.5 py-0.5 text-[11px] font-medium"
                    :class="row.title_type === 'enterprise'
                      ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
                      : 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-dark-200'"
                  >
                    {{ t(row.title_type === 'enterprise' ? 'invoiceCenter.apply.typeEnterprise' : 'invoiceCenter.apply.typePersonal') }}
                  </span>
                  <span class="truncate font-medium text-gray-900 dark:text-white" :title="row.title_name">{{ row.title_name }}</span>
                </div>
                <div v-if="row.tax_id" class="mt-0.5 font-mono text-xs surface-muted">{{ row.tax_id }}</div>
                <div class="mt-0.5 truncate text-xs surface-muted" :title="row.recipient_email">{{ row.recipient_email }}</div>
              </td>
              <td class="whitespace-nowrap px-4 py-3.5 align-top">
                <div v-if="row.items && row.items.length > 0" class="space-y-0.5">
                  <div class="font-mono text-xs text-gray-800 dark:text-dark-100">{{ row.items[0]?.order_no }}</div>
                  <div v-if="row.items.length > 1" class="text-xs text-primary-600 dark:text-primary-400">
                    {{ t('invoiceCenter.records.moreOrders', { count: row.items.length - 1 }) }}
                  </div>
                </div>
                <span v-else class="text-xs surface-muted">—</span>
              </td>
              <td class="whitespace-nowrap px-4 py-3.5 text-right align-top font-semibold tabular-nums text-gray-900 dark:text-white">
                {{ formatInvoiceMoney(row.total_amount, row.currency) }}
              </td>
              <td class="whitespace-nowrap px-4 py-3.5 align-top">
                <div class="inline-flex items-center gap-1.5 text-xs font-medium" :class="statusTextClass(row.status)">
                  <span class="h-1.5 w-1.5 rounded-full" :class="statusDotClass(row.status)" />
                  <span>{{ t(`invoiceCenter.records.status.${row.status}`) }}</span>
                </div>
                <div v-if="row.status === 'rejected' && row.reject_reason" class="mt-1 max-w-[180px] truncate text-xs text-red-600 dark:text-red-400" :title="row.reject_reason">
                  {{ row.reject_reason }}
                </div>
                <div v-if="row.status === 'issued' && row.email_sent_at" class="mt-1 text-[11px] surface-muted">
                  {{ t('invoiceCenter.records.emailSent') }}
                </div>
              </td>
              <td class="whitespace-nowrap px-4 py-3.5 text-right align-top">
                <div class="flex flex-wrap items-center justify-end gap-1.5">
                  <button
                    v-if="row.status === 'issued' && row.has_file"
                    type="button"
                    class="table-action text-primary-600 dark:text-primary-400"
                    :disabled="downloadingId === row.id"
                    @click="handleDownload(row)"
                  >
                    <Icon name="download" size="sm" />
                    <span>{{ t('invoiceCenter.records.downloadFile') }}</span>
                  </button>
                  <a
                    v-if="row.status === 'issued' && row.download_url && !row.has_file"
                    :href="row.download_url"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="table-action text-primary-600 dark:text-primary-400"
                  >
                    <Icon name="externalLink" size="sm" />
                    <span>{{ t('invoiceCenter.records.openLink') }}</span>
                  </a>
                  <button
                    v-if="row.status === 'pending'"
                    v-support-readonly
                    type="button"
                    class="table-action table-action-warning"
                    @click="cancelTarget = row"
                  >
                    <Icon name="x" size="sm" />
                    <span>{{ t('invoiceCenter.records.cancel') }}</span>
                  </button>
                  <button type="button" class="table-action" @click="detailTarget = row">
                    <span>{{ t('invoiceCenter.records.detail') }}</span>
                  </button>
                  <ActionMenu v-if="row.status === 'issued' && row.has_file && row.download_url"
                    :items="[{ key: 'link', label: t('invoiceCenter.records.openLink'), icon: 'externalLink' }]"
                    @select="openInvoiceLink(row)" />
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

    <!-- Cancel Confirm Dialog -->
    <BaseDialog :show="!!cancelTarget" :title="t('invoiceCenter.records.cancelConfirmTitle')" width="narrow" @close="cancelTarget = null">
      <p class="text-sm surface-muted">
        {{ t('invoiceCenter.records.cancelConfirmText', { no: cancelTarget?.request_no || '' }) }}
      </p>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="cancelling" @click="cancelTarget = null">{{ t('common.cancel') }}</button>
          <button v-support-readonly type="button" class="btn btn-danger" :disabled="cancelling" @click="confirmCancel">
            {{ cancelling ? t('common.processing') : t('invoiceCenter.records.cancel') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Record Detail Dialog -->
    <BaseDialog :show="!!detailTarget" :title="t('invoiceCenter.records.detailTitle')" width="wide" @close="detailTarget = null">
      <div v-if="detailTarget" class="space-y-4 text-sm">
        <div class="grid grid-cols-1 gap-3.5 rounded-xl surface-inset p-4 sm:grid-cols-2">
          <div>
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.cols.requestInfo') }}</div>
            <div class="mt-0.5 font-mono font-medium text-gray-900 dark:text-white">{{ detailTarget.request_no }}</div>
            <div class="text-xs surface-muted">{{ formatInvoiceDateTime(detailTarget.created_at) }}</div>
          </div>
          <div>
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.cols.amount') }}</div>
            <div class="mt-0.5 text-lg font-bold tabular-nums text-gray-900 dark:text-white">
              {{ formatInvoiceMoney(detailTarget.total_amount, detailTarget.currency) }}
            </div>
            <div class="inline-flex items-center gap-1.5 text-xs font-medium" :class="statusTextClass(detailTarget.status)">
              <span class="h-1.5 w-1.5 rounded-full" :class="statusDotClass(detailTarget.status)" />
              <span>{{ t(`invoiceCenter.records.status.${detailTarget.status}`) }}</span>
            </div>
          </div>
          <div>
            <div class="text-xs surface-muted">{{ t('invoiceCenter.apply.titleName') }}</div>
            <div class="mt-0.5 font-medium text-gray-900 dark:text-white">{{ detailTarget.title_name }}</div>
          </div>
          <div v-if="detailTarget.tax_id">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.apply.taxId') }}</div>
            <div class="mt-0.5 font-mono text-gray-900 dark:text-white">{{ detailTarget.tax_id }}</div>
          </div>
          <div>
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.recipientEmail') }}</div>
            <div class="mt-0.5 break-all text-gray-900 dark:text-white">{{ detailTarget.recipient_email }}</div>
          </div>
          <div v-if="detailTarget.invoice_no">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.invoiceNo') }}</div>
            <div class="mt-0.5 font-mono font-medium text-emerald-700 dark:text-emerald-400">{{ detailTarget.invoice_no }}</div>
          </div>
          <div v-if="detailTarget.reviewed_at">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.reviewedAt') }}</div>
            <div class="mt-0.5 text-gray-900 dark:text-white">{{ formatInvoiceDateTime(detailTarget.reviewed_at) }}</div>
          </div>
          <div v-if="detailTarget.user_remark" class="sm:col-span-2">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.userRemark') }}</div>
            <div class="mt-0.5 text-gray-800 dark:text-dark-100">{{ detailTarget.user_remark }}</div>
          </div>
          <div v-if="detailTarget.admin_remark" class="sm:col-span-2">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.adminRemark') }}</div>
            <div class="mt-0.5 text-gray-800 dark:text-dark-100">{{ detailTarget.admin_remark }}</div>
          </div>
          <div v-if="detailTarget.reject_reason" class="sm:col-span-2">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.rejectReason') }}</div>
            <div class="mt-0.5 text-red-600 dark:text-red-400">{{ detailTarget.reject_reason }}</div>
          </div>
        </div>

        <div class="space-y-2">
          <div class="text-xs font-medium surface-muted">{{ t('invoiceCenter.records.orderList') }}</div>
          <div class="divide-y divide-[var(--surface-edge)] rounded-xl border border-[var(--surface-edge)]">
            <div v-for="item in detailTarget.items" :key="item.id" class="flex items-center justify-between gap-3 px-3.5 py-2.5 text-xs">
              <div class="min-w-0">
                <span class="font-mono font-medium text-gray-900 dark:text-white">{{ item.order_no }}</span>
                <span class="ml-2 rounded bg-gray-100 px-1.5 py-0.5 text-[11px] text-gray-600 dark:bg-dark-700 dark:text-dark-300">
                  {{ t(item.order_kind === 'shop' ? 'invoiceCenter.orders.source.shop' : 'invoiceCenter.orders.source.payment') }}
                </span>
              </div>
              <span class="font-mono font-semibold tabular-nums text-gray-900 dark:text-white">
                {{ formatInvoiceMoney(item.amount, item.currency) }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex flex-wrap items-center justify-end gap-2.5">
          <button
            v-if="detailTarget?.status === 'issued' && detailTarget.has_file"
            type="button"
            class="btn btn-primary"
            :disabled="downloadingId === detailTarget.id"
            @click="handleDownload(detailTarget)"
          >
            <Icon name="download" size="sm" />
            <span>{{ t('invoiceCenter.records.downloadFile') }}</span>
          </button>
          <a
            v-if="detailTarget?.status === 'issued' && detailTarget.download_url"
            :href="detailTarget.download_url"
            target="_blank"
            rel="noopener noreferrer"
            class="btn btn-secondary"
          >
            <Icon name="externalLink" size="sm" />
            <span>{{ t('invoiceCenter.records.openLink') }}</span>
          </a>
          <button type="button" class="btn btn-secondary" @click="detailTarget = null">{{ t('common.close') }}</button>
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
import ActionMenu from '@/components/common/ActionMenu.vue'
import Icon from '@/components/icons/Icon.vue'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import { invoiceAPI, type InvoiceRequest, type InvoiceRequestStatus } from '@/api/invoices'
import { useAppStore } from '@/stores'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatInvoiceDateTime, formatInvoiceMoney } from './invoiceFormat'

const props = defineProps<{
  refreshTick: number
}>()

const emit = defineEmits<{
  cancelled: []
}>()

const { t } = useI18n()
const appStore = useAppStore()
const loading = ref(false)
const keyword = ref('')
const statusFilter = ref<InvoiceRequestStatus | ''>('')
const records = ref<InvoiceRequest[]>([])
const pagination = reactive({ page: 1, page_size: 20, total: 0 })
const cancelTarget = ref<InvoiceRequest | null>(null)
const detailTarget = ref<InvoiceRequest | null>(null)
const cancelling = ref(false)
const downloadingId = ref<number | null>(null)

const statusOptions = computed(() => [
  { value: '', label: t('invoiceCenter.records.status.all') },
  { value: 'pending', label: t('invoiceCenter.records.status.pending') },
  { value: 'issued', label: t('invoiceCenter.records.status.issued') },
  { value: 'rejected', label: t('invoiceCenter.records.status.rejected') },
  { value: 'cancelled', label: t('invoiceCenter.records.status.cancelled') },
])

function statusTextClass(status: InvoiceRequestStatus): string {
  switch (status) {
    case 'issued': return 'text-emerald-600 dark:text-emerald-400'
    case 'pending': return 'text-amber-600 dark:text-amber-400'
    case 'rejected': return 'text-red-600 dark:text-red-400'
    default: return 'surface-muted'
  }
}

function statusDotClass(status: InvoiceRequestStatus): string {
  switch (status) {
    case 'issued': return 'bg-emerald-500'
    case 'pending': return 'bg-amber-500'
    case 'rejected': return 'bg-red-500'
    default: return 'bg-gray-400'
  }
}

async function fetchRecords() {
  loading.value = true
  try {
    const res = await invoiceAPI.listRequests({
      page: pagination.page,
      page_size: pagination.page_size,
      status: statusFilter.value || undefined,
      keyword: keyword.value.trim() || undefined,
    })
    records.value = res.items || []
    pagination.total = res.total || 0
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  pagination.page = 1
  void fetchRecords()
}

function handlePageChange(page: number) {
  pagination.page = page
  void fetchRecords()
}

function handlePageSizeChange(size: number) {
  pagination.page_size = size
  pagination.page = 1
  void fetchRecords()
}

async function confirmCancel() {
  if (!cancelTarget.value || cancelling.value) return
  cancelling.value = true
  try {
    await invoiceAPI.cancelRequest(cancelTarget.value.id)
    appStore.showSuccess(t('invoiceCenter.records.cancelled'))
    cancelTarget.value = null
    await fetchRecords()
    emit('cancelled')
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    cancelling.value = false
  }
}

function openInvoiceLink(row: InvoiceRequest) {
  if (row.download_url) window.open(row.download_url, '_blank', 'noopener,noreferrer')
}

async function handleDownload(row: InvoiceRequest) {
  downloadingId.value = row.id
  try {
    await invoiceAPI.downloadUserFile(row.id, row.file_name || `${row.request_no}.pdf`)
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    downloadingId.value = null
  }
}

watch(() => props.refreshTick, () => { void fetchRecords() })
onMounted(() => { void fetchRecords() })
</script>

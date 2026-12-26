<template>
  <BaseDialog :show="show" :title="t('invoiceCenter.apply.title')" width="wide" @close="emit('close')">
    <form id="invoice-apply-form" class="space-y-5" @submit.prevent="handleSubmit">
      <!-- Saved Title Selector -->
      <div class="space-y-2">
        <div class="flex items-center justify-between gap-2">
          <label class="input-label mb-0">{{ t('invoiceCenter.apply.selectTitleLabel') }}</label>
          <span class="inline-flex items-center rounded-[var(--surface-radius-tag)] bg-primary-50 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">
            {{ t('invoiceCenter.apply.invoiceTypeBadge') }}
          </span>
        </div>

        <div v-if="titles.length > 0" class="flex flex-wrap gap-2">
          <button
            v-for="item in titles"
            :key="item.id"
            type="button"
            class="flex items-center gap-1.5 rounded-xl border px-3 py-1.5 text-left text-xs transition-colors"
            :class="selectedTitleId === item.id
              ? 'border-primary-500 bg-primary-50 font-medium text-primary-700 dark:border-primary-400 dark:bg-primary-900/25 dark:text-primary-300'
              : 'border-[var(--surface-edge)] text-gray-700 hover:surface-hover dark:text-dark-200'"
            @click="applySavedTitle(item)"
          >
            <span>{{ item.title_name }}</span>
            <span v-if="item.is_default" class="rounded bg-emerald-100 px-1 text-[10px] text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300">
              {{ t('invoiceCenter.titles.defaultBadge') }}
            </span>
          </button>
          <button
            type="button"
            class="rounded-xl border px-3 py-1.5 text-xs transition-colors"
            :class="selectedTitleId === null
              ? 'border-primary-500 bg-primary-50 font-medium text-primary-700 dark:border-primary-400 dark:bg-primary-900/25 dark:text-primary-300'
              : 'border-dashed border-[var(--surface-edge)] surface-muted hover:surface-hover'"
            @click="switchToCustomTitle"
          >
            + {{ t('invoiceCenter.apply.customTitleOption') }}
          </button>
        </div>
      </div>

      <!-- Title Fields -->
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div class="sm:col-span-2">
          <label class="input-label">{{ t('invoiceCenter.apply.titleType') }}</label>
          <div class="mt-1.5 grid grid-cols-2 gap-2.5 sm:max-w-xs">
            <button
              type="button"
              class="rounded-xl border px-3.5 py-2 text-sm font-medium transition-colors"
              :class="form.title_type === 'enterprise'
                ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/25 dark:text-primary-300'
                : 'border-[var(--surface-edge)] text-gray-600 hover:surface-hover dark:text-dark-300'"
              @click="onTitleTypeChange('enterprise')"
            >
              {{ t('invoiceCenter.apply.typeEnterprise') }}
            </button>
            <button
              type="button"
              class="rounded-xl border px-3.5 py-2 text-sm font-medium transition-colors"
              :class="form.title_type === 'personal'
                ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/25 dark:text-primary-300'
                : 'border-[var(--surface-edge)] text-gray-600 hover:surface-hover dark:text-dark-300'"
              @click="onTitleTypeChange('personal')"
            >
              {{ t('invoiceCenter.apply.typePersonal') }}
            </button>
          </div>
        </div>

        <div>
          <label class="input-label">{{ t('invoiceCenter.apply.titleName') }} <span class="text-red-500">*</span></label>
          <input
            v-model="form.title_name"
            type="text"
            maxlength="200"
            required
            class="input mt-1 w-full"
            :placeholder="form.title_type === 'enterprise' ? t('invoiceCenter.apply.titleNamePlaceholderEnterprise') : t('invoiceCenter.apply.titleNamePlaceholderPersonal')"
            @input="detachSavedTitleIfEdited"
          />
        </div>

        <div v-if="form.title_type === 'enterprise'">
          <label class="input-label">{{ t('invoiceCenter.apply.taxId') }} <span class="text-red-500">*</span></label>
          <input
            v-model="form.tax_id"
            type="text"
            maxlength="64"
            required
            class="input mt-1 w-full font-mono uppercase"
            :placeholder="t('invoiceCenter.apply.taxIdPlaceholder')"
            @input="detachSavedTitleIfEdited"
          />
        </div>

        <div :class="form.title_type === 'personal' ? '' : 'sm:col-span-2'">
          <label class="input-label">{{ t('invoiceCenter.apply.recipientEmail') }} <span class="text-red-500">*</span></label>
          <input
            v-model="form.recipient_email"
            type="email"
            maxlength="255"
            required
            class="input mt-1 w-full"
            :placeholder="t('invoiceCenter.apply.recipientEmailPlaceholder')"
          />
        </div>

        <div v-if="selectedTitleId === null" class="sm:col-span-2">
          <label class="flex cursor-pointer items-center gap-2 text-sm text-gray-700 dark:text-dark-200">
            <input v-model="form.save_title" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600" />
            <span>{{ t('invoiceCenter.apply.saveTitle') }}</span>
          </label>
        </div>

        <div class="sm:col-span-2">
          <label class="input-label">{{ t('invoiceCenter.apply.remark') }}</label>
          <input
            v-model="form.user_remark"
            type="text"
            maxlength="500"
            class="input mt-1 w-full"
            :placeholder="t('invoiceCenter.apply.remarkPlaceholder')"
          />
        </div>
      </div>

      <!-- Selected Orders & Split Amounts -->
      <div class="space-y-2.5">
        <div class="flex items-center justify-between">
          <label class="input-label mb-0">{{ t('invoiceCenter.apply.ordersHeading') }}</label>
          <span class="text-xs surface-muted">{{ t('invoiceCenter.orders.selectedCount', { count: lineItems.length }) }}</span>
        </div>

        <div class="max-h-56 divide-y divide-[var(--surface-edge)] overflow-y-auto rounded-xl border border-[var(--surface-edge)]">
          <div
            v-for="row in lineItems"
            :key="row.order.order_key"
            class="flex flex-wrap items-center justify-between gap-3 px-3.5 py-2.5 text-sm"
          >
            <div class="min-w-0 flex-1">
              <div class="truncate font-mono text-xs font-medium text-gray-900 dark:text-white">{{ row.order.order_no }}</div>
              <div class="mt-0.5 text-xs surface-muted">
                {{ formatInvoiceDateTime(row.order.created_at) }} · {{ t('invoiceCenter.apply.orderRemaining', { amount: formatInvoiceMoney(row.order.remaining_amount, row.order.currency) }) }}
              </div>
            </div>
            <div class="flex items-center gap-2">
              <div class="relative w-32">
                <span class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-xs surface-muted">{{ currencySign }}</span>
                <input
                  v-model.number="row.amount"
                  type="number"
                  step="0.01"
                  min="0.01"
                  :max="row.order.remaining_amount"
                  class="input w-full py-1.5 pl-6 pr-2 text-right font-mono text-sm tabular-nums"
                  :class="isLineInvalid(row) ? 'border-red-400 focus:border-red-500 focus:ring-red-500/20' : ''"
                  @wheel.prevent
                />
              </div>
              <button
                v-if="roundMoney(row.amount) !== roundMoney(row.order.remaining_amount)"
                type="button"
                class="text-xs font-medium text-primary-600 hover:text-primary-700 dark:text-primary-400"
                @click="row.amount = row.order.remaining_amount"
              >
                {{ t('invoiceCenter.apply.fillFull') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Summary -->
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl surface-inset px-4 py-3">
        <div>
          <div class="text-xs surface-muted">{{ t('invoiceCenter.apply.totalAmount') }}</div>
          <div class="text-xs" :class="belowMin ? 'text-amber-600 dark:text-amber-400' : 'surface-muted'">
            {{ t('invoiceCenter.apply.minRequired', { amount: formatInvoiceMoney(minAmount, currency) }) }}
          </div>
        </div>
        <div class="text-xl font-bold tabular-nums text-gray-900 dark:text-white">
          {{ formatInvoiceMoney(totalAmount, currency) }}
        </div>
      </div>
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" :disabled="submitting" @click="emit('close')">
          {{ t('common.cancel') }}
        </button>
        <button
          v-support-readonly
          type="submit"
          form="invoice-apply-form"
          class="btn btn-primary"
          :disabled="submitting || !canSubmit"
        >
          {{ submitting ? t('invoiceCenter.apply.submitting') : t('invoiceCenter.apply.submit') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { currencySymbol } from '@/components/payment/currency'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import { invoiceAPI, type InvoiceOrderItem, type InvoiceRequest, type InvoiceTitle, type InvoiceTitleType } from '@/api/invoices'
import { useAppStore } from '@/stores'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatInvoiceDateTime, formatInvoiceMoney, roundMoney } from './invoiceFormat'

const props = defineProps<{
  show: boolean
  orders: InvoiceOrderItem[]
  titles: InvoiceTitle[]
  minAmount: number
  maxOrders: number
  defaultEmail?: string
}>()

const emit = defineEmits<{
  close: []
  submitted: [request: InvoiceRequest, savedNewTitle: boolean]
}>()

const { t } = useI18n()
const appStore = useAppStore()
const submitting = ref(false)
const selectedTitleId = ref<number | null>(null)

interface LineRow {
  order: InvoiceOrderItem
  amount: number
}
const lineItems = ref<LineRow[]>([])

const form = reactive<{
  title_type: InvoiceTitleType
  title_name: string
  tax_id: string
  recipient_email: string
  user_remark: string
  save_title: boolean
}>({
  title_type: 'enterprise',
  title_name: '',
  tax_id: '',
  recipient_email: '',
  user_remark: '',
  save_title: true,
})

const currency = computed(() => lineItems.value[0]?.order.currency || 'CNY')
const currencySign = computed(() => currencySymbol(currency.value))

watch(
  () => props.show,
  (open) => {
    if (!open) return
    lineItems.value = props.orders.map(order => ({
      order,
      amount: roundMoney(order.remaining_amount),
    }))
    form.user_remark = ''
    const defaultTitle = props.titles.find(item => item.is_default) || props.titles[0] || null
    if (defaultTitle) {
      applySavedTitle(defaultTitle)
    } else {
      switchToCustomTitle()
    }
  },
)

function applySavedTitle(item: InvoiceTitle) {
  selectedTitleId.value = item.id
  form.title_type = item.title_type
  form.title_name = item.title_name
  form.tax_id = item.tax_id
  form.recipient_email = item.email || props.defaultEmail || ''
  form.save_title = false
}

function switchToCustomTitle() {
  selectedTitleId.value = null
  form.title_type = 'enterprise'
  form.title_name = ''
  form.tax_id = ''
  form.recipient_email = props.defaultEmail || ''
  form.save_title = true
}

function onTitleTypeChange(next: InvoiceTitleType) {
  form.title_type = next
  detachSavedTitleIfEdited()
}

function detachSavedTitleIfEdited() {
  if (selectedTitleId.value === null) return
  const matched = props.titles.find(item => item.id === selectedTitleId.value)
  if (!matched) {
    selectedTitleId.value = null
    return
  }
  if (
    matched.title_type !== form.title_type
    || matched.title_name !== form.title_name.trim()
    || matched.tax_id !== (form.title_type === 'enterprise' ? form.tax_id.trim().toUpperCase() : '')
  ) {
    selectedTitleId.value = null
  }
}

function isLineInvalid(row: LineRow): boolean {
  const val = roundMoney(Number(row.amount))
  return !Number.isFinite(val) || val <= 0 || val > roundMoney(row.order.remaining_amount)
}

const totalAmount = computed(() =>
  roundMoney(lineItems.value.reduce((sum, row) => sum + (Number.isFinite(Number(row.amount)) ? Math.max(0, Number(row.amount)) : 0), 0)),
)

const belowMin = computed(() => totalAmount.value < roundMoney(props.minAmount))

const canSubmit = computed(() => {
  if (lineItems.value.length === 0 || lineItems.value.length > props.maxOrders) return false
  if (lineItems.value.some(isLineInvalid)) return false
  if (belowMin.value) return false
  if (!form.title_name.trim()) return false
  if (form.title_type === 'enterprise' && !form.tax_id.trim()) return false
  if (!form.recipient_email.trim()) return false
  return true
})

async function handleSubmit() {
  if (!canSubmit.value || submitting.value) return
  submitting.value = true
  try {
    const savedNew = selectedTitleId.value === null && form.save_title
    const created = await invoiceAPI.createRequest({
      title_id: selectedTitleId.value,
      title_type: form.title_type,
      title_name: form.title_name.trim(),
      tax_id: form.title_type === 'enterprise' ? form.tax_id.trim().toUpperCase() : '',
      recipient_email: form.recipient_email.trim(),
      user_remark: form.user_remark.trim(),
      save_title: savedNew,
      items: lineItems.value.map(row => ({
        order_kind: row.order.order_kind,
        payment_order_id: row.order.payment_order_id,
        shop_trade_no: row.order.shop_trade_no,
        amount: roundMoney(Number(row.amount)),
      })),
    })
    appStore.showSuccess(t('invoiceCenter.apply.submitted'))
    emit('submitted', created, savedNew)
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    submitting.value = false
  }
}
</script>

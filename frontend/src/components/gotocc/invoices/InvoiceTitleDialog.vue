<template>
  <BaseDialog
    :show="show"
    :title="editing ? t('invoiceCenter.titles.editTitle') : t('invoiceCenter.titles.createTitle')"
    width="normal"
    @close="emit('close')"
  >
    <form id="invoice-title-form" class="space-y-4" @submit.prevent="handleSubmit">
      <div class="flex items-center justify-between rounded-xl surface-inset px-3.5 py-2.5 text-xs">
        <span class="font-medium text-gray-700 dark:text-dark-200">{{ t('invoiceCenter.apply.invoiceTypeBadge') }}</span>
        <span class="surface-muted">{{ t('invoiceCenter.noticeTypeNote') }}</span>
      </div>

      <div>
        <label class="input-label">{{ t('invoiceCenter.apply.titleType') }}</label>
        <div class="mt-1.5 grid grid-cols-2 gap-2.5">
          <button
            type="button"
            class="rounded-xl border px-3.5 py-2 text-sm font-medium transition-colors"
            :class="form.title_type === 'enterprise'
              ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/25 dark:text-primary-300'
              : 'border-[var(--surface-edge)] text-gray-600 hover:surface-hover dark:text-dark-300'"
            @click="form.title_type = 'enterprise'"
          >
            {{ t('invoiceCenter.apply.typeEnterprise') }}
          </button>
          <button
            type="button"
            class="rounded-xl border px-3.5 py-2 text-sm font-medium transition-colors"
            :class="form.title_type === 'personal'
              ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/25 dark:text-primary-300'
              : 'border-[var(--surface-edge)] text-gray-600 hover:surface-hover dark:text-dark-300'"
            @click="form.title_type = 'personal'"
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
        />
      </div>

      <div>
        <label class="input-label">{{ t('invoiceCenter.apply.recipientEmail') }}</label>
        <input
          v-model="form.email"
          type="email"
          maxlength="255"
          class="input mt-1 w-full"
          :placeholder="t('invoiceCenter.apply.recipientEmailPlaceholder')"
        />
      </div>

      <label class="flex cursor-pointer items-center gap-2.5 text-sm text-gray-700 dark:text-dark-200">
        <input v-model="form.is_default" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600" />
        <span>{{ t('invoiceCenter.titles.setAsDefault') }}</span>
      </label>
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" :disabled="saving" @click="emit('close')">
          {{ t('common.cancel') }}
        </button>
        <button v-support-readonly type="submit" form="invoice-title-form" class="btn btn-primary" :disabled="saving || !canSubmit">
          {{ saving ? t('common.processing') : t('common.save') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import { invoiceAPI, type InvoiceTitle, type InvoiceTitleType } from '@/api/invoices'
import { useAppStore } from '@/stores'
import { extractI18nErrorMessage } from '@/utils/apiError'

const props = defineProps<{
  show: boolean
  editing: InvoiceTitle | null
  defaultEmail?: string
}>()

const emit = defineEmits<{
  close: []
  saved: [title: InvoiceTitle]
}>()

const { t } = useI18n()
const appStore = useAppStore()
const saving = ref(false)

const form = reactive<{
  title_type: InvoiceTitleType
  title_name: string
  tax_id: string
  email: string
  is_default: boolean
}>({
  title_type: 'enterprise',
  title_name: '',
  tax_id: '',
  email: '',
  is_default: false,
})

watch(
  () => [props.show, props.editing] as const,
  ([open, target]) => {
    if (!open) return
    if (target) {
      form.title_type = target.title_type
      form.title_name = target.title_name
      form.tax_id = target.tax_id
      form.email = target.email
      form.is_default = target.is_default
    } else {
      form.title_type = 'enterprise'
      form.title_name = ''
      form.tax_id = ''
      form.email = props.defaultEmail || ''
      form.is_default = false
    }
  },
  { immediate: true },
)

const canSubmit = computed(() => {
  if (!form.title_name.trim()) return false
  if (form.title_type === 'enterprise' && !form.tax_id.trim()) return false
  return true
})

async function handleSubmit() {
  if (!canSubmit.value || saving.value) return
  saving.value = true
  try {
    const payload = {
      title_type: form.title_type,
      title_name: form.title_name.trim(),
      tax_id: form.title_type === 'enterprise' ? form.tax_id.trim().toUpperCase() : '',
      email: form.email.trim(),
      is_default: form.is_default,
    }
    const result = props.editing
      ? await invoiceAPI.updateTitle(props.editing.id, payload)
      : await invoiceAPI.createTitle(payload)
    appStore.showSuccess(t(props.editing ? 'invoiceCenter.titles.updated' : 'invoiceCenter.titles.created'))
    emit('saved', result)
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    saving.value = false
  }
}
</script>

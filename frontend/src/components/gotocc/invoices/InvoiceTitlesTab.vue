<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('invoiceCenter.titles.heading') }}</h3>
        <p class="mt-0.5 text-xs surface-muted">
          {{ t('invoiceCenter.titles.countTip', { count: titles.length, max: maxTitles }) }}
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" :title="t('common.refresh')" @click="emit('refresh')">
          <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
        </button>
        <button
          v-support-readonly
          type="button"
          class="btn btn-primary btn-sm"
          :disabled="titles.length >= maxTitles"
          @click="openCreate"
        >
          <Icon name="plus" size="sm" />
          <span>{{ t('invoiceCenter.titles.addButton') }}</span>
        </button>
      </div>
    </div>

    <div v-if="loading && titles.length === 0" class="grid grid-cols-1 gap-4 md:grid-cols-2">
      <div v-for="i in 2" :key="i" class="card space-y-2.5 p-5">
        <Skeleton :width="'45%'" :height="18" />
        <Skeleton :width="'65%'" :height="14" />
        <Skeleton :width="'55%'" :height="14" />
      </div>
    </div>

    <div v-else-if="titles.length === 0" class="card p-6">
      <EmptyState
        :title="t('invoiceCenter.titles.emptyTitle')"
        :description="t('invoiceCenter.titles.emptyDesc')"
      >
        <template #action>
          <button v-support-readonly type="button" class="btn btn-primary btn-sm" @click="openCreate">
            <Icon name="plus" size="sm" />
            <span>{{ t('invoiceCenter.titles.addButton') }}</span>
          </button>
        </template>
      </EmptyState>
    </div>

    <div v-else class="grid grid-cols-1 gap-4 md:grid-cols-2">
      <div
        v-for="item in titles"
        :key="item.id"
        class="card flex flex-col justify-between gap-4 p-5 transition-colors"
        :class="item.is_default ? 'ring-1 ring-primary-500/40 dark:ring-primary-400/40' : ''"
      >
        <div class="space-y-2">
          <div class="flex flex-wrap items-center gap-2">
            <span
              class="inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium"
              :class="item.title_type === 'enterprise'
                ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
                : 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-dark-200'"
            >
              {{ t(item.title_type === 'enterprise' ? 'invoiceCenter.apply.typeEnterprise' : 'invoiceCenter.apply.typePersonal') }}
            </span>
            <span
              v-if="item.is_default"
              class="inline-flex items-center rounded-md bg-emerald-50 px-2 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
            >
              {{ t('invoiceCenter.titles.defaultBadge') }}
            </span>
            <span class="ml-auto text-xs surface-muted">{{ t('invoiceCenter.apply.invoiceTypeBadge') }}</span>
          </div>

          <h4 class="break-words text-base font-semibold text-gray-900 dark:text-white">{{ item.title_name }}</h4>

          <div class="space-y-1 text-xs">
            <div class="flex items-center gap-2">
              <span class="shrink-0 surface-muted">{{ t('invoiceCenter.apply.taxId') }}:</span>
              <span v-if="item.tax_id" class="break-all font-mono text-gray-800 dark:text-dark-100">{{ item.tax_id }}</span>
              <span v-else class="surface-muted">{{ t('invoiceCenter.titles.taxIdEmpty') }}</span>
            </div>
            <div class="flex items-center gap-2">
              <span class="shrink-0 surface-muted">{{ t('invoiceCenter.apply.recipientEmail') }}:</span>
              <span v-if="item.email" class="break-all text-gray-800 dark:text-dark-100">{{ item.email }}</span>
              <span v-else class="surface-muted">{{ t('invoiceCenter.titles.emailEmpty') }}</span>
            </div>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-end gap-2 border-t border-[var(--surface-edge)] pt-3">
          <button
            v-if="!item.is_default"
            v-support-readonly
            type="button"
            class="table-action"
            :disabled="busyId === item.id"
            @click="handleSetDefault(item)"
          >
            <Icon name="check" size="sm" />
            <span>{{ t('invoiceCenter.titles.setDefault') }}</span>
          </button>
          <button v-support-readonly type="button" class="table-action" :disabled="busyId === item.id" @click="openEdit(item)">
            <Icon name="edit" size="sm" />
            <span>{{ t('common.edit') }}</span>
          </button>
          <button v-support-readonly type="button" class="table-action table-action-danger" :disabled="busyId === item.id" @click="deleteTarget = item">
            <Icon name="trash" size="sm" />
            <span>{{ t('common.delete') }}</span>
          </button>
        </div>
      </div>
    </div>

    <InvoiceTitleDialog
      :show="dialogOpen"
      :editing="editingTarget"
      :default-email="defaultEmail"
      @close="dialogOpen = false"
      @saved="handleSaved"
    />

    <BaseDialog :show="!!deleteTarget" :title="t('invoiceCenter.titles.deleteConfirmTitle')" width="narrow" @close="deleteTarget = null">
      <p class="text-sm surface-muted">
        {{ t('invoiceCenter.titles.deleteConfirmText', { name: deleteTarget?.title_name || '' }) }}
      </p>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="deleting" @click="deleteTarget = null">{{ t('common.cancel') }}</button>
          <button v-support-readonly type="button" class="btn btn-danger" :disabled="deleting" @click="confirmDelete">
            {{ deleting ? t('common.processing') : t('common.delete') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Skeleton from '@/components/common/Skeleton.vue'
import Icon from '@/components/icons/Icon.vue'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import { invoiceAPI, type InvoiceTitle } from '@/api/invoices'
import { useAppStore } from '@/stores'
import { extractI18nErrorMessage } from '@/utils/apiError'
import InvoiceTitleDialog from './InvoiceTitleDialog.vue'

defineProps<{
  titles: InvoiceTitle[]
  loading: boolean
  maxTitles: number
  defaultEmail?: string
}>()

const emit = defineEmits<{
  refresh: []
}>()

const { t } = useI18n()
const appStore = useAppStore()
const dialogOpen = ref(false)
const editingTarget = ref<InvoiceTitle | null>(null)
const deleteTarget = ref<InvoiceTitle | null>(null)
const deleting = ref(false)
const busyId = ref<number | null>(null)

function openCreate() {
  editingTarget.value = null
  dialogOpen.value = true
}

function openEdit(item: InvoiceTitle) {
  editingTarget.value = item
  dialogOpen.value = true
}

function handleSaved() {
  dialogOpen.value = false
  emit('refresh')
}

async function handleSetDefault(item: InvoiceTitle) {
  busyId.value = item.id
  try {
    await invoiceAPI.setDefaultTitle(item.id)
    appStore.showSuccess(t('invoiceCenter.titles.defaultUpdated'))
    emit('refresh')
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    busyId.value = null
  }
}

async function confirmDelete() {
  if (!deleteTarget.value || deleting.value) return
  deleting.value = true
  try {
    await invoiceAPI.deleteTitle(deleteTarget.value.id)
    appStore.showSuccess(t('invoiceCenter.titles.deleted'))
    deleteTarget.value = null
    emit('refresh')
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    deleting.value = false
  }
}
</script>

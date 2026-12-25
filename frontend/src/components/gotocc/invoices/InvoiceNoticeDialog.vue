<template>
  <BaseDialog :show="show" :title="t('invoiceCenter.noticeTitle')" width="normal" @close="emit('close')">
    <div class="space-y-4">
      <div class="flex flex-wrap items-center gap-2 rounded-xl surface-inset px-4 py-3 text-xs">
        <span class="inline-flex items-center rounded-full bg-primary-50 px-2.5 py-0.5 font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">
          {{ t('invoiceCenter.apply.invoiceTypeBadge') }}
        </span>
        <span class="surface-muted">{{ t('invoiceCenter.noticeMinAmount', { amount: formatInvoiceMoney(minAmount) }) }}</span>
      </div>
      <div class="space-y-2.5 text-sm leading-relaxed text-gray-700 dark:text-dark-200">
        <p v-for="(line, index) in noticeLines" :key="index" class="break-words">{{ line }}</p>
      </div>
    </div>
    <template #footer>
      <div class="flex justify-end">
        <button type="button" class="btn btn-primary" @click="emit('close')">{{ t('common.close') }}</button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { formatInvoiceMoney } from './invoiceFormat'

const props = defineProps<{
  show: boolean
  notice: string
  minAmount: number
}>()

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()

const noticeLines = computed(() =>
  (props.notice || '')
    .split('\n')
    .map(line => line.trim())
    .filter(Boolean),
)
</script>

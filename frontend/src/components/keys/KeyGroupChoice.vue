<template>
  <div class="kg" data-test="key-group-choice">
    <div class="kg-card">
      <template v-if="group">
        <div class="min-w-0 flex-1">
          <p class="kg-top">
            <strong>{{ group.name }}</strong>
            <span v-if="recommendedId === group.id" class="kg-tag">{{ t('keyCreate.recommended') }}</span>
          </p>
          <p class="kg-why">
            <span v-if="status" class="kg-status" :data-status="status">{{ t(`keyCreate.status.${status}`) }}</span>
            <span v-if="recommendedId === group.id && popular">{{ t('keyCreate.popular') }}</span>
            <span>{{ t('keyCreate.rate', { rate }) }}</span>
          </p>
        </div>
      </template>
      <p v-else class="kg-why flex-1">{{ t('keys.selectGroup') }}</p>
      <button v-if="count > 1" type="button" class="kg-change" :aria-expanded="open" data-test="key-group-change" @click="open = !open">
        {{ t(open ? 'keyCreate.collapse' : 'keyCreate.change', { n: count - 1 }) }}<Icon :name="open ? 'chevronUp' : 'chevronDown'" size="xs" />
      </button>
    </div>
    <div v-if="open || !group" class="kg-select"><slot /></div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { GroupHealth } from '@/api/serviceStatus'
import type { Group } from '@/types'

// 分组默认替用户选好，只说清名字、状态和倍率；想自己挑的人展开「换一个」，完整的选择器在插槽里。
const props = defineProps<{ group: Group | null; recommendedId: number | null; status: GroupHealth | null; popular: boolean; rate: number; count: number }>()
const { t } = useI18n()
const open = ref(false)
watch(() => props.group?.id, () => { open.value = false })
</script>

<style scoped>
.kg-card { display: flex; align-items: center; gap: 12px; border-radius: var(--surface-radius-card); padding: 12px 14px; background: var(--surface-soft); box-shadow: inset 0 0 0 1px var(--surface-edge); }
.kg-top { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px; font-size: 14px; color: var(--surface-text); }
.kg-top strong { font-weight: 650; }
.kg-tag { border-radius: var(--surface-radius-tag); padding: 1px 7px; font-size: 11px; font-weight: 650; color: #ffffff; --console-tag: rgb(var(--console-accent-600)); background: var(--console-tag); }
.kg-why { display: flex; flex-wrap: wrap; gap: 2px 12px; margin-top: 4px; font-size: 12px; color: var(--surface-muted); }
.kg-status { display: inline-flex; align-items: center; gap: 5px; }
.kg-status::before { --console-dot: #10b981; content: ''; height: 7px; width: 7px; border-radius: 9999px; background: var(--console-dot); }
.kg-status[data-status='degraded']::before { --console-dot: #f59e0b; }
.kg-status[data-status='outage']::before { --console-dot: #dc2626; }
.kg-change { display: inline-flex; flex: none; align-items: center; gap: 4px; font-size: 13px; font-weight: 600; color: theme('colors.primary.600'); }
.dark .kg-change { color: theme('colors.primary.300'); }
.kg-select { margin-top: 10px; }
</style>

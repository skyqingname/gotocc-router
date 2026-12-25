<template>
  <li class="kr" :data-status="apiKey.status" data-test="key-row">
    <div class="kr-identity">
      <input v-if="selecting" type="checkbox" class="kr-check" :checked="selected" :aria-label="t('keys.bulkEdit.selectKey', { name: apiKey.name })" @change="emit('toggle-select')" />
      <button type="button" class="kr-main" :data-tip="t('keyList.openDetail')" data-test="key-open" @click="emit('open')">
        <span class="kr-icon" :class="platform ? platformBadgeLightClass(platform) : 'kr-icon-plain'" aria-hidden="true">
          <PlatformIcon v-if="platform" :platform="platform" size="lg" /><Icon v-else name="key" size="md" />
        </span>
        <span class="kr-text">
          <span class="kr-name">{{ apiKey.name }}<span v-if="apiKey.status !== 'active'" class="badge" :class="STATUS_BADGES[apiKey.status] ?? 'badge-gray'">{{ t('keys.status.' + apiKey.status) }}</span></span>
          <span class="kr-sub"><code>{{ masked }}</code><span class="kr-group">{{ groupText }}</span></span>
        </span>
      </button>
    </div>
    <span class="kr-times gc-num">
      <time :datetime="apiKey.created_at" :data-tip="formatDateTime(apiKey.created_at)">
        <span class="kr-caption">{{ t('keys.created') }}</span>{{ formatDateTimeToMinute(apiKey.created_at) }}
      </time>
      <time v-if="apiKey.last_used_at" :datetime="apiKey.last_used_at" :data-tip="formatDateTime(apiKey.last_used_at)">
        <span class="kr-relative">{{ lastUsed }}</span><span class="kr-caption">{{ t('keyList.lastUsed', { time: lastUsed }) }}</span>
      </time>
      <span v-else>{{ t('keyConsole.detail.neverUsed') }}</span>
    </span>
    <span class="kr-usage gc-num">
      <span class="kr-caption">{{ t('keyConsole.stats.today') }}</span>
      <span v-if="usageLoading" class="gc-skeleton inline-block h-4 w-14"></span>
      <strong v-else>{{ withCreditUnit(today.toFixed(today === 0 || today >= .01 ? 2 : 4)) }}</strong>
    </span>
    <span class="kr-actions">
      <button type="button" class="btn btn-secondary btn-sm" data-test="key-copy" @click="emit('copy')"><Icon name="copy" size="sm" />{{ t('keyList.copy') }}</button>
      <button v-if="connectable" type="button" class="btn btn-primary btn-sm" data-test="key-connect" @click="emit('connect')"><Icon name="bolt" size="sm" />{{ t('keyList.connect') }}</button>
    </span>
  </li>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import type { ApiKey } from '@/types'
import { withCreditUnit } from '@/utils/credits'
import { formatDateTime, formatDateTimeToMinute, formatRelativeTime } from '@/utils/format'
import { maskApiKey } from '@/utils/maskApiKey'
import { platformBadgeLightClass } from '@/utils/platformColors'

// 一把密钥一行：是什么、今天花了多少、复制、接入。点左边打开详情，其余操作都在详情里。
const props = defineProps<{ apiKey: ApiKey; today: number; usageLoading: boolean; connectable: boolean; selecting: boolean; selected: boolean }>()
const emit = defineEmits<{ open: []; copy: []; connect: []; 'toggle-select': [] }>()
const { t } = useI18n()

const STATUS_BADGES: Record<string, string> = { quota_exhausted: 'badge-warning', expired: 'badge-danger' }
const platform = computed(() => props.apiKey.group_binding_mode === 'single' || !props.apiKey.group_binding_mode ? props.apiKey.group?.platform : undefined)
const masked = computed(() => maskApiKey(props.apiKey.key))
const groupText = computed(() => {
  const key = props.apiKey
  if (key.group_binding_mode === 'all') return t('keys.aggregateAll')
  if (key.group_binding_mode === 'custom') return t('keys.aggregateCustomCount', { count: key.aggregate_group_ids?.length || 0 })
  return key.routing_mode === 'auto' ? t('keys.routingMode.auto') : key.group?.name ?? t('keys.noGroup')
})
const lastUsed = computed(() => formatRelativeTime(props.apiKey.last_used_at))
</script>

<style scoped>
.kr { display: grid; grid-template-columns: var(--key-columns); align-items: center; gap: var(--key-column-gap); padding: 14px var(--key-inset); transition: background-color var(--motion-hover) var(--motion-ease); }
.kr:hover { background: var(--row-hover); }
.kr + .kr { border-top: 1px solid var(--surface-edge); }
.kr-identity { display: flex; align-items: center; min-width: 0; gap: 12px; }
.kr-check { height: 16px; width: 16px; flex: none; accent-color: rgb(var(--console-accent-500)); }
.kr-main { display: flex; min-width: 0; flex: 1; align-items: center; gap: 13px; text-align: left; }
.kr-icon { display: grid; height: 40px; width: 40px; flex: none; place-items: center; border-radius: var(--surface-radius-control); }
.kr-icon-plain { color: var(--surface-muted); background: var(--surface-soft); }
.kr:not([data-status='active']) .kr-icon { filter: grayscale(1); opacity: .6; }
.kr-text { display: flex; min-width: 0; flex-direction: column; gap: 3px; }
.kr-name { display: flex; min-width: 0; align-items: center; gap: 8px; font-size: 15px; font-weight: 650; color: var(--surface-text); overflow-wrap: anywhere; }
.kr-sub { display: flex; min-width: 0; flex-wrap: wrap; align-items: center; gap: 2px 10px; font-size: 12px; color: var(--surface-muted); }
.kr-group { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.kr-times { display: contents; font-size: 13px; color: var(--surface-muted); }
.kr-times time { display: inline-flex; flex-wrap: wrap; column-gap: 4px; }
.kr-caption { display: none; }
.kr-usage { text-align: right; overflow-wrap: anywhere; color: var(--surface-text); }
.kr-usage strong { font-size: 14px; font-weight: 650; }
.kr-actions { display: flex; justify-content: flex-end; gap: 8px; }
.kr-actions .btn { white-space: nowrap; }
@container keys (max-width: 55rem) {
  .kr-identity, .kr-main { gap: 9px; }
  .kr-name { flex-wrap: wrap; gap: 4px; }
  .kr-actions .btn { padding-inline: 8px; gap: 5px; }
}
@container keys (max-width: 47rem) {
  .kr { grid-template-columns: minmax(0, 1fr) auto 11.75rem; gap: 8px 16px; }
  .kr-times { display: flex; flex-wrap: wrap; grid-column: 1 / -1; gap: 4px 14px; font-size: 12px; }
  .kr-relative { display: none; }
  .kr-caption { display: inline; }
  .kr-usage { grid-area: 1 / 2; display: flex; flex-direction: column; gap: 2px; font-size: 12px; color: var(--surface-muted); }
  .kr-usage strong { color: var(--surface-text); }
  .kr-actions { grid-area: 1 / 3; }
}
@container keys (max-width: 40rem) {
  .kr { grid-template-columns: minmax(0, 1fr) auto; gap: 10px 12px; }
  .kr-actions { grid-area: auto / 1 / auto / -1; }
  .kr-actions .btn { flex: 1; }
}
</style>

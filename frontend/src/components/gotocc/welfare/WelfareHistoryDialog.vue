<template>
  <BaseDialog :show="show" :title="t('welfare.history.title')" width="wide" close-on-click-outside @close="emit('close')">
    <div class="wh wf-theme" data-test="welfare-history">
      <p v-if="error" class="wh-empty">{{ error }}<button type="button" class="btn btn-secondary btn-sm ml-3" @click="load">{{ t('checkin.retry') }}</button></p>
      <template v-else-if="!loaded">
        <div v-for="index in 4" :key="index" class="gc-skeleton h-[68px] w-full"></div>
      </template>
      <p v-else-if="!items.length" class="wh-empty">{{ t('welfare.history.empty') }}</p>
      <article v-for="item in items" v-else :key="item.id" class="wh-row" :data-mine="item.claim ? true : undefined">
        <strong class="wh-amount">{{ formatPackAmount(item.amount) }}</strong>
        <div class="wh-main">
          <p class="wh-title">{{ item.title }}<span>{{ t('welfare.issue', { n: item.issue_no }) }}</span></p>
          <p class="wh-meta">{{ formatZonedShort(item.opens_at, timezone) }} – {{ formatZonedShort(item.closes_at, timezone) }} · {{ t('welfare.history.sent', { n: item.total_count - item.remaining_count, total: item.total_count }) }}</p>
        </div>
        <button v-if="item.claim" type="button" class="btn btn-secondary btn-sm wh-codes" @click="emit('codes', item)">
          {{ t(item.claim.doubled ? 'welfare.history.mineDoubled' : 'welfare.history.mine', { amount: formatPackAmount(item.claim.total_amount) }) }}
        </button>
        <span v-else class="wh-none">{{ t('welfare.history.missed') }}</span>
      </article>
      <Pagination v-if="total > PAGE_SIZE" :page="page" :total="total" :page-size="PAGE_SIZE" :show-page-size-selector="false" @update:page="turn" />
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Pagination from '@/components/common/Pagination.vue'
import { welfareAPI, type WelfarePack } from '@/api/welfare'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatPackAmount, formatZonedShort } from './welfareFormat'

// 往期回顾：已结束的各期，领过的能重新打开兑换码。
const PAGE_SIZE = 8
const props = defineProps<{ show: boolean; timezone: string }>()
const emit = defineEmits<{ close: []; codes: [pack: WelfarePack] }>()
const { t } = useI18n()
const items = ref<WelfarePack[]>([])
const total = ref(0)
const page = ref(1)
const loaded = ref(false)
const error = ref('')

async function load() {
  error.value = ''
  try {
    const result = await welfareAPI.getHistory(page.value, PAGE_SIZE)
    items.value = result.items
    total.value = result.total
    loaded.value = true
  } catch (err) {
    error.value = extractApiErrorMessage(err, t('welfare.loadFailed'))
  }
}

function turn(next: number) {
  page.value = next
  void load()
}

watch(() => props.show, open => { if (open) turn(1) })
</script>

<style scoped>
.wh { display: flex; flex-direction: column; gap: 10px; }
.wh-empty { padding: 28px 0; text-align: center; font-size: 13px; color: var(--surface-muted); }
.wh-row { display: flex; align-items: center; gap: 16px; border-radius: var(--surface-radius-card); padding: 12px 14px; background: var(--surface-soft); }
.wh-row[data-mine] { background: var(--wf-soft); box-shadow: inset 0 0 0 1px var(--wf-edge); }
.wh-amount { min-width: 3.5rem; font-size: 22px; font-weight: 750; letter-spacing: -.03em; color: var(--surface-muted); }
.wh-row[data-mine] .wh-amount { color: var(--wf-ink); }
.wh-main { min-width: 0; flex: 1; }
.wh-title { font-size: 14px; font-weight: 650; color: var(--surface-text); }
.wh-title span { margin-left: 8px; font-size: 12px; font-weight: 500; color: var(--surface-muted); }
.wh-meta { margin-top: 3px; font-size: 12px; color: var(--surface-muted); font-variant-numeric: tabular-nums; }
.wh-codes, .wh-none { flex: none; }
.wh-none { font-size: 12px; color: var(--surface-muted); }
@media (max-width: 640px) { .wh-row { flex-wrap: wrap; gap: 8px 12px; } .wh-main { flex-basis: 60%; } }
</style>

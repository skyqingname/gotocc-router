<template>
  <section class="ts">
    <header class="ts-head">
      <h3 class="tb-title">{{ t('teamUsage.share.title') }}</h3>
      <div class="ts-tabs" role="tablist">
        <button v-for="item in DIMENSIONS" :key="item" type="button" role="tab" :aria-selected="dimension === item" @click="dimension = item">{{ t(`teamUsage.share.${item}`) }}</button>
      </div>
    </header>
    <p v-if="!rows.length" class="tb-empty">{{ t('teamUsage.empty') }}</p>
    <ol v-else class="ts-list">
      <li v-for="row in rows" :key="row.key" :data-tip="`${row.label} · ${formatTeamMetric(row.value, metric)} · ${row.share}`">
        <span class="ts-name">{{ row.label }}<small v-if="row.note">{{ row.note }}</small></span>
        <span class="ts-value">{{ formatTeamMetric(row.value, metric) }}</span>
        <span class="ts-bar"><i :style="{ width: `${row.width}%` }"></i></span>
        <span class="ts-share">{{ row.share }}</span>
      </li>
    </ol>
    <p v-if="hidden > 0" class="ts-more">{{ t('teamUsage.share.more', { n: hidden, share: hiddenShare }) }}</p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TeamUsageDashboard, TeamUsageMetric } from '@/api/admin/teamUsage'
import { formatTeamMetric } from './teamBoard'

// 用在哪：按模型、密钥或分组排行，条长是和第一名比，百分比是占团队合计。
const DIMENSIONS = ['models', 'keys', 'groups'] as const
const VISIBLE = 7
const props = defineProps<{ data: TeamUsageDashboard; metric: TeamUsageMetric }>()
const { t } = useI18n()
const dimension = ref<(typeof DIMENSIONS)[number]>('models')

const all = computed(() => {
  const { models, keys, groups } = props.data
  const items = {
    models: models.map(item => ({ key: item.model, label: item.model, note: '', value: item[props.metric] })),
    keys: keys.map(item => ({ key: String(item.api_key_id), label: item.name, note: item.deleted ? `${item.user_name} · ${t('teamUsage.share.deleted')}` : item.user_name, value: item[props.metric] })),
    groups: groups.map(item => ({ key: String(item.group_id), label: item.group_name || t('teamUsage.share.noGroup'), note: '', value: item[props.metric] })),
  }[dimension.value]
  return items.filter(item => item.value > 0).sort((a, b) => b.value - a.value)
})
const total = computed(() => props.data.summary[props.metric])
const percent = (value: number) => `${((value / total.value) * 100).toFixed(1)}%`
const rows = computed(() => all.value.slice(0, VISIBLE).map(item => ({ ...item, width: (item.value / all.value[0]!.value) * 100, share: percent(item.value) })))
const hidden = computed(() => Math.max(0, all.value.length - VISIBLE))
const hiddenShare = computed(() => percent(all.value.slice(VISIBLE).reduce((sum, item) => sum + item.value, 0)))
</script>

<style scoped>
.ts { display: flex; min-width: 0; flex-direction: column; gap: 14px; }
.ts-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px; }
.ts-tabs { display: inline-flex; border-radius: var(--surface-radius-control); padding: 2px; background: color-mix(in srgb, var(--surface-muted) 10%, transparent); }
.ts-tabs button { border-radius: var(--surface-radius-tag); padding: 3px 10px; font-size: 12px; color: var(--surface-muted); transition: background-color var(--motion-hover) var(--motion-ease), color var(--motion-hover) var(--motion-ease); }
.ts-tabs button[aria-selected='true'] { font-weight: 600; color: var(--surface-text); background: var(--surface-solid); box-shadow: 0 1px 3px rgb(0 0 0 / 12%); }
.ts-list { display: flex; flex-direction: column; gap: 13px; }
.ts-list li { display: grid; grid-template-columns: minmax(0, 1fr) 3.2rem; align-items: center; gap: 5px 10px; font-size: 13px; }
.ts-name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--surface-text); }
.ts-name small { margin-left: 6px; font-size: 11px; color: var(--surface-muted); }
.ts-value { grid-column: 2; justify-self: end; font-weight: 600; white-space: nowrap; font-variant-numeric: tabular-nums; color: var(--surface-text); }
.ts-bar { height: 6px; overflow: hidden; border-radius: 9999px; background: color-mix(in srgb, var(--surface-muted) 12%, transparent); }
.ts-bar > i { display: block; height: 100%; border-radius: 0 4px 4px 0; background: var(--console-mark); transition: width 700ms var(--motion-ease-fluid); }
.ts-share { justify-self: end; font-size: 11px; font-variant-numeric: tabular-nums; color: var(--surface-muted); }
.ts-more { font-size: 12px; color: var(--surface-muted); }
</style>

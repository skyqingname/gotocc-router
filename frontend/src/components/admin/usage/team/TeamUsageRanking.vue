<template>
  <div class="trk" :class="{ 'opacity-60': busy }">
    <p class="trk-lead">{{ t('teamUsage.ranking.lead') }}</p>
    <p v-if="!items.length" class="tb-empty">{{ t('teamUsage.ranking.empty') }}</p>
    <p v-else-if="!used.length" class="tb-empty">{{ t('teamUsage.empty') }}</p>
    <div v-else class="trk-grid">
      <button v-for="(item, index) in used" :key="item.team_id" type="button" class="trk-card" data-test="team-card" @click="emit('select', item.team_id)">
        <span class="trk-top">
          <span class="trk-rank" :data-rank="index < 3 ? index + 1 : undefined">{{ index + 1 }}</span>
          <span class="trk-name"><b>{{ item.name }}</b><small>{{ item.owner_email }}</small></span>
          <span v-if="item.dissolved || item.status !== 'active'" class="badge badge-gray">{{ t(item.dissolved ? 'teamUsage.dissolved' : 'teamUsage.suspended') }}</span>
        </span>
        <span class="trk-mid">
          <strong>{{ formatTeamMetric(item.actual_cost, 'actual_cost') }}</strong>
          <UsageSparkline v-if="item.trend.length" class="trk-spark" :values="valuesOn(buckets, item.trend, 'actual_cost')" />
        </span>
        <span class="trk-share"><i :style="{ width: `${total > 0 ? (item.actual_cost / total) * 100 : 0}%` }"></i></span>
        <span class="trk-facts">
          <span>{{ t('teamUsage.ranking.requests', { n: formatTeamMetric(item.request_count, 'request_count') }) }}</span>
          <span>{{ t('teamUsage.ranking.active', { n: item.active_members }) }}</span>
          <span>{{ t('teamUsage.ranking.balance', { amount: formatTeamMetric(item.balance, 'actual_cost') }) }}</span>
        </span>
      </button>
    </div>
    <details v-if="idle.length" class="trk-idle">
      <summary>{{ t('teamUsage.ranking.idle', { n: idle.length }) }}</summary>
      <div><button v-for="item in idle" :key="item.team_id" type="button" @click="emit('select', item.team_id)">{{ item.name }}</button></div>
    </details>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TeamUsageRange, TeamUsageRankItem } from '@/api/admin/teamUsage'
import UsageSparkline from '@/components/gotocc/dashboard/UsageSparkline.vue'
import { bucketsBetween, formatTeamMetric, valuesOn } from './teamBoard'

// 还没选团队时：各团队在当前时间范围里的消费排行，点一张卡进入该团队的看板；没有用量的团队收在下面。
const props = defineProps<{ items: TeamUsageRankItem[]; range: TeamUsageRange; busy: boolean }>()
const emit = defineEmits<{ select: [teamId: number] }>()
const { t } = useI18n()
const used = computed(() => props.items.filter(item => item.request_count > 0))
const idle = computed(() => props.items.filter(item => item.request_count === 0))
const total = computed(() => props.items.reduce((sum, item) => sum + item.actual_cost, 0))
const buckets = computed(() => bucketsBetween(props.range.start_date, props.range.end_date, props.range.granularity))
</script>

<style scoped>
.trk { display: flex; flex-direction: column; gap: 14px; transition: opacity var(--motion-hover) var(--motion-ease); }
.trk-lead { font-size: 13px; color: var(--surface-muted); }
.trk-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(19rem, 1fr)); gap: 14px; }
.trk-card {
  display: flex; min-width: 0; flex-direction: column; gap: 12px; border: 1px solid var(--surface-edge); border-radius: var(--surface-radius-card); padding: 16px; text-align: left; background: var(--surface-soft);
  transition: transform var(--motion-hover) var(--motion-ease), border-color var(--motion-hover) var(--motion-ease), box-shadow var(--motion-hover) var(--motion-ease);
}
.trk-card:hover { transform: translateY(var(--hover-lift-card)); border-color: var(--card-hover-edge); box-shadow: var(--card-hover-shadow); }
.trk-top { display: flex; align-items: center; gap: 10px; }
.trk-rank { display: grid; height: 28px; width: 28px; flex: none; place-items: center; border-radius: var(--surface-radius-tag); font-size: 13px; font-weight: 700; color: var(--surface-muted); background: color-mix(in srgb, var(--surface-muted) 12%, transparent); }
.trk-rank[data-rank='1'] { color: #7a4a00; background: #ffd66b; }
.trk-rank[data-rank='2'] { color: #3d4654; background: #d5dbe4; }
.trk-rank[data-rank='3'] { color: #6d3411; background: #f0bd94; }
.trk-name { min-width: 0; flex: 1; }
.trk-name b, .trk-name small { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.trk-name b { font-size: 15px; font-weight: 650; color: var(--surface-text); }
.trk-name small { font-size: 12px; color: var(--surface-muted); }
.trk-mid { display: flex; align-items: flex-end; justify-content: space-between; gap: 12px; }
.trk-mid strong { font-size: 24px; font-weight: 700; line-height: 1.1; letter-spacing: -.02em; color: var(--surface-text); }
.trk-spark { height: 30px; width: 112px; color: rgb(var(--console-accent-500)); }
.trk-share { height: 4px; overflow: hidden; border-radius: 9999px; background: color-mix(in srgb, var(--surface-muted) 14%, transparent); }
.trk-share > i { display: block; height: 100%; border-radius: inherit; background: var(--console-mark); }
.trk-facts { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 4px 12px; font-size: 12px; color: var(--surface-muted); font-variant-numeric: tabular-nums; }
.trk-idle { font-size: 13px; color: var(--surface-muted); }
.trk-idle summary { cursor: pointer; }
.trk-idle > div { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 10px; }
.trk-idle button { border: 1px solid var(--surface-edge); border-radius: var(--surface-radius-tag); padding: 4px 10px; font-size: 12px; transition: border-color var(--motion-hover) var(--motion-ease), color var(--motion-hover) var(--motion-ease); }
.trk-idle button:hover { border-color: var(--card-hover-edge); color: var(--surface-text); }
</style>

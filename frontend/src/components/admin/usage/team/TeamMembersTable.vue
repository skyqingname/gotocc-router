<template>
  <section class="tm">
    <header class="tm-head">
      <h3 class="tb-title">{{ t('teamUsage.members.title') }}</h3>
      <p class="tm-lead">{{ t('teamUsage.members.lead') }}</p>
    </header>
    <!-- 全队占比：一条按成员分段的宽条 -->
    <div v-if="segments.length" class="tm-stack">
      <span v-for="item in segments" :key="item.key" :style="{ flexGrow: item.value, backgroundColor: item.color }" :data-tip="`${item.label} · ${item.share}`"></span>
    </div>
    <div class="record-table-scroll overflow-x-auto">
      <table class="record-table w-full min-w-max text-left text-sm" data-test="team-members">
        <thead><tr class="surface-muted">
          <th class="px-3 py-2 font-medium">{{ t('teamUsage.members.member') }}</th>
          <th class="px-3 py-2 text-right font-medium">{{ t('teamUsage.metrics.actual_cost') }}</th>
          <th class="px-3 py-2 text-right font-medium">{{ t('teamUsage.metrics.request_count') }}</th>
          <th class="px-3 py-2 text-right font-medium">{{ t('teamUsage.metrics.total_tokens') }}</th>
          <th class="px-3 py-2 font-medium">{{ t('teamUsage.members.trend') }}</th>
          <th class="px-3 py-2 font-medium">{{ t('teamUsage.members.topModel') }}</th>
          <th class="px-3 py-2 font-medium">{{ t('teamUsage.members.limit') }}</th>
          <th class="px-3 py-2 font-medium">{{ t('teamUsage.members.lastUsed') }}</th>
        </tr></thead>
        <tbody>
          <tr v-for="member in data.members" :key="member.user_id" class="cursor-pointer" :data-tip="t('teamUsage.members.open')" @click="emit('select', member.user_id, member.email)">
            <td class="px-3 py-3">
              <span class="tm-person">
                <i :style="{ backgroundColor: colorOf(member.user_id) }"></i>
                <span><b>{{ member.display_name }}</b>
                  <em v-if="!member.in_team" class="badge badge-gray">{{ t('teamUsage.members.left') }}</em>
                  <em v-else-if="member.role === 'owner'" class="badge badge-primary">{{ t('teamUsage.members.owner') }}</em>
                  <small>{{ member.email }}</small>
                </span>
              </span>
            </td>
            <td class="px-3 py-3 text-right font-semibold gc-num">{{ formatTeamMetric(member.actual_cost, 'actual_cost') }}</td>
            <td class="px-3 py-3 text-right gc-num">{{ formatTeamMetric(member.request_count, 'request_count') }}</td>
            <td class="px-3 py-3 text-right gc-num">{{ formatTeamMetric(member.total_tokens, 'total_tokens') }}</td>
            <td class="px-3 py-3"><UsageSparkline v-if="member.trend.length" class="tm-spark" :style="{ color: colorOf(member.user_id) }" :values="valuesOn(buckets, member.trend, metric)" /><span v-else class="surface-muted">–</span></td>
            <td class="px-3 py-3"><span class="tm-model">{{ member.top_model || '–' }}</span></td>
            <td class="px-3 py-3">
              <span v-if="member.monthly_limit_usd > 0" class="tm-limit" :data-level="limitLevel(member)">
                <span class="gc-num">{{ formatTeamMetric(member.monthly_usage_usd, 'actual_cost') }} / {{ formatTeamMetric(member.monthly_limit_usd, 'actual_cost') }}</span>
                <span class="tm-meter"><i :style="{ width: `${Math.min(member.monthly_usage_usd / member.monthly_limit_usd, 1) * 100}%` }"></i></span>
              </span>
              <span v-else class="surface-muted">{{ t('teamUsage.members.unlimited') }}</span>
            </td>
            <td class="px-3 py-3 surface-muted">{{ member.last_used_at ? formatRelativeTime(member.last_used_at, locale) : '–' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TeamUsageDashboard, TeamUsageMember, TeamUsageMetric } from '@/api/admin/teamUsage'
import UsageSparkline from '@/components/gotocc/dashboard/UsageSparkline.vue'
import { useChartColors } from '@/components/gotocc/dashboard/tones'
import { formatRelativeTime } from '@/components/gotocc/team/teamFormat'
import { bucketsBetween, formatTeamMetric, OTHER_COLOR, slotColor, valuesOn } from './teamBoard'

// 成员用量：占比条、逐人明细、走势和本月限额用到哪；点一行把筛选收窄到这个人。
const props = defineProps<{ data: TeamUsageDashboard; metric: TeamUsageMetric; slots: Map<number, number> }>()
const emit = defineEmits<{ select: [userId: number, email: string] }>()
const { t, locale } = useI18n()
const { isDark } = useChartColors()

const buckets = computed(() => bucketsBetween(props.data.start_date, props.data.end_date, props.data.granularity))
const otherColor = computed(() => isDark.value ? OTHER_COLOR.dark : OTHER_COLOR.light)
const colorOf = (userId: number) => {
  const slot = props.slots.get(userId)
  return slot === undefined ? otherColor.value : slotColor(slot, isDark.value)
}
const segments = computed(() => {
  const total = props.data.summary[props.metric]
  return props.data.members.filter(member => member[props.metric] > 0).map(member => ({
    key: member.user_id, label: member.display_name, value: member[props.metric], color: colorOf(member.user_id),
    share: `${((member[props.metric] / total) * 100).toFixed(1)}%`,
  }))
})
const limitLevel = (member: TeamUsageMember) => {
  const used = member.monthly_usage_usd / member.monthly_limit_usd
  return used >= 1 ? 'full' : used >= .8 ? 'near' : 'ok'
}
</script>

<style scoped>
.tm { display: flex; min-width: 0; flex-direction: column; gap: 14px; }
.tm-lead { margin-top: 3px; font-size: 12px; color: var(--surface-muted); }
.tm-stack { display: flex; height: 12px; gap: 2px; }
.tm-stack > span { min-width: 3px; flex-basis: 0; border-radius: 3px; transition: flex-grow 700ms var(--motion-ease-fluid); }
.tm-stack > span:first-child { border-radius: 6px 3px 3px 6px; }
.tm-stack > span:last-child { border-radius: 3px 6px 6px 3px; }
.tm-person { display: flex; align-items: center; gap: 10px; }
.tm-person > i { height: 10px; width: 10px; flex: none; border-radius: 3px; }
.tm-person b { font-weight: 600; color: var(--surface-text); }
.tm-person em { margin-left: 6px; font-style: normal; }
.tm-person small { display: block; margin-top: 1px; font-size: 11px; color: var(--surface-muted); }
.tm-spark { height: 24px; width: 92px; }
.tm-model { display: inline-block; max-width: 11rem; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; vertical-align: bottom; }
.tm-limit { display: inline-flex; flex-direction: column; gap: 5px; font-size: 12px; }
.tm-meter { height: 4px; width: 108px; overflow: hidden; border-radius: 9999px; background: color-mix(in srgb, var(--surface-muted) 16%, transparent); }
.tm-meter > i { display: block; height: 100%; border-radius: inherit; background: var(--console-mark); }
.tm-limit[data-level='near'] .tm-meter { --console-mark: #f59e0b; }
.tm-limit[data-level='full'] .tm-meter { --console-mark: #dc2626; }
</style>

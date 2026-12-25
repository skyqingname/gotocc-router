<template>
  <div class="tb" :style="dashboardMotionVars" data-test="team-board">
    <p v-if="error" role="alert" class="tb-error">{{ error }}<button type="button" class="btn btn-secondary btn-sm" @click="load">{{ t('common.retry') }}</button></p>

    <template v-else-if="teamId === undefined">
      <TeamUsageRanking v-if="ranking" :items="ranking" :range="range" :busy="busy" @select="emit('select-team', $event)" />
      <div v-else class="tb-loading"><LoadingSpinner /></div>
    </template>

    <div v-else-if="!data" class="tb-loading"><LoadingSpinner /></div>
    <div v-else class="tb-body" :class="{ 'opacity-60': busy }">
      <!-- 团队名片：身份、上限和钱包 -->
      <section class="tb-hero">
        <div class="tb-identity">
          <span class="tb-avatar" aria-hidden="true">{{ initialsOf(data.team.name) }}</span>
          <div class="min-w-0">
            <h2>{{ data.team.name }}<span class="badge" :class="teamActive ? 'badge-success' : 'badge-gray'">{{ statusText }}</span></h2>
            <p>{{ t('teamUsage.hero.owner', { name: data.team.owner_name || data.team.owner_email }) }}<span v-if="data.team.owner_name"> · {{ data.team.owner_email }}</span></p>
            <ul class="tb-chips">
              <li>{{ t('teamUsage.hero.members', { n: data.team.member_count, limit: data.team.member_limit }) }}</li>
              <li>{{ t('teamUsage.hero.concurrency', { n: data.team.concurrency || t('teamUsage.hero.unlimited') }) }}</li>
              <li>{{ t('teamUsage.hero.rpm', { n: data.team.rpm_limit || t('teamUsage.hero.unlimited') }) }}</li>
              <li>{{ t('teamUsage.hero.keys', { n: data.summary.active_keys }) }}</li>
            </ul>
          </div>
        </div>
        <div class="tb-wallet">
          <span>{{ t('teamUsage.hero.balance') }}</span>
          <strong>{{ formatTeamMetric(data.team.balance, 'actual_cost') }}</strong>
          <p :data-level="runway.level">{{ runway.text }}</p>
          <p v-if="data.team.frozen_balance > 0">{{ t('teamUsage.hero.frozen', { amount: formatTeamMetric(data.team.frozen_balance, 'actual_cost') }) }}</p>
        </div>
        <button type="button" class="tb-back" @click="emit('select-team', undefined)"><Icon name="arrowLeft" size="sm" />{{ t('teamUsage.hero.all') }}</button>
      </section>

      <!-- 指标：前三张可点，切换下面所有图表的口径 -->
      <section class="tb-cards">
        <component
          :is="card.metric ? 'button' : 'div'"
          v-for="card in cards"
          :key="card.key"
          class="tb-card"
          :type="card.metric ? 'button' : undefined"
          :aria-pressed="card.metric ? metric === card.metric : undefined"
          @click="card.metric && (metric = card.metric)"
        >
          <span class="tb-card-label">{{ card.label }}</span>
          <span class="tb-card-value">{{ card.value }}</span>
          <span class="tb-card-foot"><span v-if="card.delta" class="tb-delta" :data-direction="card.delta.direction">{{ card.delta.text }}</span>{{ card.note }}</span>
          <UsageSparkline v-if="card.series" class="tb-card-spark" :values="card.series" />
        </component>
      </section>

      <div class="tb-row">
        <TeamUsageTrend class="tb-panel" :data="data" :metric="metric" :slots="slots" />
        <TeamShareList class="tb-panel" :data="data" :metric="metric" />
      </div>
      <TeamMembersTable class="tb-panel" :data="data" :metric="metric" :slots="slots" @select="(id, email) => emit('select-member', id, email)" />
      <TeamRhythm class="tb-panel" :data="data" :metric="metric" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getTeamUsageDashboard, listTeamUsage, type TeamUsageDashboard, type TeamUsageMetric, type TeamUsageRange, type TeamUsageRankItem, type TeamUsageTotals } from '@/api/admin/teamUsage'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'
import { dashboardMotionVars } from '@/components/gotocc/dashboard/motion'
import UsageSparkline from '@/components/gotocc/dashboard/UsageSparkline.vue'
import { initialsOf } from '@/components/gotocc/team/teamFormat'
import { extractApiErrorMessage } from '@/utils/apiError'
import TeamMembersTable from './TeamMembersTable.vue'
import TeamRhythm from './TeamRhythm.vue'
import TeamShareList from './TeamShareList.vue'
import TeamUsageRanking from './TeamUsageRanking.vue'
import TeamUsageTrend from './TeamUsageTrend.vue'
import { assignSlots, bucketsBetween, formatTeamMetric, TEAM_METRICS, valuesOn } from './teamBoard'

// 团队看板：跟随使用记录页的时间范围和筛选。没选团队时是各团队排行，选了就是这一个团队的
// 名片与钱包、指标、按成员堆叠的趋势、用在哪、成员明细和使用节奏。
const props = defineProps<{ teamId: number | undefined; range: TeamUsageRange; filters: Record<string, unknown> }>()
const emit = defineEmits<{ 'select-team': [teamId: number | undefined]; 'select-member': [userId: number, email: string] }>()

const { t } = useI18n()
const data = shallowRef<TeamUsageDashboard | null>(null)
const ranking = shallowRef<TeamUsageRankItem[] | null>(null)
const slots = shallowRef(new Map<number, number>())
const metric = ref<TeamUsageMetric>('actual_cost')
const busy = ref(false)
const error = ref('')
let sequence = 0

async function load() {
  const current = ++sequence
  busy.value = true
  error.value = ''
  try {
    if (props.teamId === undefined) {
      const items = await listTeamUsage({ ...props.filters, ...props.range })
      if (current === sequence) ranking.value = items
    } else {
      const next = await getTeamUsageDashboard(props.teamId, { ...props.filters, ...props.range })
      if (current !== sequence) return
      slots.value = assignSlots(data.value?.team.id === next.team.id ? slots.value : new Map(), next.members)
      data.value = next
    }
  } catch (err) {
    if (current === sequence) error.value = extractApiErrorMessage(err, t('teamUsage.loadFailed'))
  } finally {
    if (current === sequence) busy.value = false
  }
}

watch(() => props.teamId, () => { data.value = null })
watch(() => JSON.stringify([props.teamId, props.range, props.filters]), () => void load(), { immediate: true })
defineExpose({ reload: load })

const teamActive = computed(() => !data.value!.team.dissolved && data.value!.team.status === 'active')
const statusText = computed(() => t(data.value!.team.dissolved ? 'teamUsage.dissolved' : teamActive.value ? 'teamUsage.active' : 'teamUsage.suspended'))

// 余额按最近 7 天日均还能用几天。
const runway = computed(() => {
  const { team, recent_daily_cost: daily } = data.value!
  if (daily <= 0) return { level: 'ok', text: t('teamUsage.hero.idle') }
  const days = Math.max(0, Math.floor(team.balance / daily))
  return { level: days < 3 ? 'low' : 'ok', text: t('teamUsage.hero.runway', { days, daily: formatTeamMetric(daily, 'actual_cost') }) }
})

const buckets = computed(() => bucketsBetween(data.value!.start_date, data.value!.end_date, data.value!.granularity))
const cacheRate = (totals: TeamUsageTotals) => {
  const input = totals.input_tokens + totals.cache_read_tokens + totals.cache_creation_tokens
  return input > 0 ? (totals.cache_read_tokens / input) * 100 : 0
}
type Delta = { text: string; direction: 'up' | 'down' | 'flat' }
const signed = (value: number, digits: number, unit: string): Delta => ({
  text: `${value > 0 ? '+' : ''}${value.toFixed(digits)}${unit}`, direction: value > 0 ? 'up' : value < 0 ? 'down' : 'flat',
})
const growth = (now: number, before: number) => before > 0 ? signed(((now - before) / before) * 100, 0, '%') : null

const cards = computed(() => {
  const { summary, previous, trend } = data.value!
  const compared = previous.request_count > 0
  const note = t(compared ? 'teamUsage.cards.vsPrevious' : 'teamUsage.cards.noPrevious')
  return [
    ...TEAM_METRICS.map(key => {
      const delta = growth(summary[key], previous[key])
      return { key, metric: key, label: t(`teamUsage.metrics.${key}`), value: formatTeamMetric(summary[key], key), series: valuesOn(buckets.value, trend, key), delta, note: delta ? note : t('teamUsage.cards.noPrevious') }
    }),
    { key: 'active', metric: null, label: t('teamUsage.cards.activeMembers'), value: String(summary.active_members), series: null, delta: compared ? signed(summary.active_members - previous.active_members, 0, '') : null, note },
    { key: 'cache', metric: null, label: t('teamUsage.cards.cacheRate'), value: `${cacheRate(summary).toFixed(1)}%`, series: null, delta: compared ? signed(cacheRate(summary) - cacheRate(previous), 1, ' pp') : null, note },
    { key: 'average', metric: null, label: t('teamUsage.cards.perRequest'), value: formatTeamMetric(summary.request_count > 0 ? summary.actual_cost / summary.request_count : 0, 'actual_cost'), series: null, delta: null, note: t('teamUsage.cards.duration', { s: (summary.average_duration_ms / 1000).toFixed(1) }) },
  ]
})
</script>

<style scoped>
.tb { --console-mark: rgb(var(--console-accent-500)); padding: 20px 24px 24px; }
.tb-body { display: flex; flex-direction: column; gap: 14px; transition: opacity var(--motion-hover) var(--motion-ease); }
.tb-loading { display: grid; min-height: 260px; place-items: center; }
.tb-error { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; font-size: 13px; color: #dc2626; }
.tb :deep(.tb-title) { font-size: 14px; font-weight: 650; color: var(--surface-text); }
.tb :deep(.tb-empty) { display: grid; min-height: 140px; place-items: center; font-size: 13px; color: var(--surface-muted); }

.tb-hero {
  position: relative; display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 18px 32px; overflow: hidden;
  border-radius: var(--surface-radius-card); padding: 22px 24px; color: #ffffff;
  --console-hero: linear-gradient(118deg, rgb(var(--console-accent-900)) 0%, rgb(var(--console-accent-700)) 56%, rgb(var(--console-accent-600)) 100%); background: var(--console-hero);
}
.tb-hero::after { content: ''; position: absolute; right: -70px; top: -120px; height: 320px; width: 320px; border-radius: 9999px; pointer-events: none; background: radial-gradient(circle, rgb(255 255 255 / 20%), transparent 66%); }
.tb-identity { display: flex; min-width: 0; align-items: center; gap: 16px; }
.tb-avatar { display: grid; height: 60px; width: 60px; flex: none; place-items: center; border-radius: var(--surface-radius-card); font-size: 21px; font-weight: 750; background: rgb(255 255 255 / 16%); box-shadow: inset 0 0 0 1px rgb(255 255 255 / 26%); }
.tb-identity h2 { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; font-size: 21px; font-weight: 750; letter-spacing: -.01em; }
.tb-identity p { margin-top: 2px; overflow-wrap: anywhere; font-size: 13px; color: rgb(255 255 255 / 82%); }
.tb-chips { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 10px; }
.tb-chips li { border-radius: var(--surface-radius-tag); padding: 3px 9px; font-size: 12px; background: rgb(255 255 255 / 14%); }
.tb-wallet { position: relative; z-index: 1; margin-right: 128px; }
.tb-wallet > span { font-size: 12px; color: rgb(255 255 255 / 82%); }
.tb-wallet strong { display: block; font-size: 34px; font-weight: 750; line-height: 1.15; letter-spacing: -.03em; }
.tb-wallet p { margin-top: 3px; font-size: 12px; color: rgb(255 255 255 / 82%); }
.tb-wallet p[data-level='low'] { font-weight: 650; color: #ffd98a; }
.tb-back { position: absolute; right: 16px; top: 16px; z-index: 1; display: inline-flex; align-items: center; gap: 5px; border-radius: var(--surface-radius-control); padding: 6px 11px; font-size: 12px; font-weight: 600; background: rgb(255 255 255 / 15%); transition: background-color var(--motion-hover) var(--motion-ease); }
.tb-back:hover { background: rgb(255 255 255 / 26%); }

.tb-cards { display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 12px; }
.tb-card { position: relative; display: flex; min-width: 0; min-height: 126px; flex-direction: column; overflow: hidden; border: 1px solid var(--surface-edge); border-radius: var(--surface-radius-card); padding: 14px 16px; text-align: left; background: var(--surface-soft); transition: border-color var(--motion-hover) var(--motion-ease), box-shadow var(--motion-hover) var(--motion-ease); }
button.tb-card:hover { border-color: var(--card-hover-edge); }
.tb-card[aria-pressed='true'] { border-color: rgb(var(--console-accent-500)); box-shadow: 0 0 0 1px rgb(var(--console-accent-500)); }
.tb-card-label { font-size: 12px; color: var(--surface-muted); }
.tb-card-value { margin-top: 4px; font-size: 23px; font-weight: 700; line-height: 1.2; letter-spacing: -.02em; white-space: nowrap; color: var(--surface-text); }
.tb-card-foot { display: flex; flex-wrap: wrap; align-items: center; gap: 2px 6px; margin-top: 4px; font-size: 11px; color: var(--surface-muted); }
.tb-delta { font-weight: 650; font-variant-numeric: tabular-nums; }
.tb-delta[data-direction='up'] { color: #047857; }
.tb-delta[data-direction='down'] { color: #b91c1c; }
.dark .tb-delta[data-direction='up'] { color: #34d399; }
.dark .tb-delta[data-direction='down'] { color: #f87171; }
.tb-card-spark { height: 24px; width: 100%; margin-top: auto; color: color-mix(in srgb, var(--surface-muted) 46%, transparent); }
.tb-card[aria-pressed='true'] .tb-card-spark { color: rgb(var(--console-accent-500)); }

.tb-row { display: grid; grid-template-columns: minmax(0, 1.9fr) minmax(0, 1fr); gap: 14px; }
.tb-panel { border: 1px solid var(--surface-edge); border-radius: var(--surface-radius-card); padding: 18px 20px; }

@media (max-width: 1280px) { .tb-cards { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
@media (max-width: 1023px) { .tb-row { grid-template-columns: minmax(0, 1fr); } }
@media (max-width: 640px) {
  .tb { padding: 14px; }
  .tb-hero { padding: 58px 16px 18px; }
  .tb-wallet { margin-right: 0; }
  .tb-cards { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .tb-panel { padding: 14px; }
}
</style>

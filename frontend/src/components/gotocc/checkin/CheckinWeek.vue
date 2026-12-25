<template>
  <section class="week">
    <header class="week-head">
      <h2 class="week-title">{{ t('checkin.title') }}</h2>
      <span class="week-count">
        <i18n-t keypath="checkin.week.signed" scope="global"><template #n><strong class="gc-num">{{ signedCount }}</strong></template></i18n-t>
      </span>
    </header>
    <ol class="week-row">
      <li v-for="cell in cells" :key="cell.date" class="week-cell" :data-state="cell.state" :data-new="cell.date === justSigned || undefined" :data-tip="cell.tip">
        <span class="week-name">{{ cell.name }}</span>
        <span class="week-tile gc-num">
          <Icon v-if="cell.record" :name="cell.record.milestone_days ? 'gift' : 'check'" size="sm" :stroke-width="2.6" />
          <template v-else-if="cell.state === 'missed'">·</template>
          <template v-else>+{{ rewardText }}</template>
        </span>
      </li>
    </ol>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { CheckinDay } from '@/api/checkin'
import { formatPackAmount } from '@/components/gotocc/welfare/welfareFormat'
import { getLocale } from '@/i18n'
import { formatCurrency } from '@/utils/format'

// 本周一到周日七格：签过的盖勾，满里程碑那天是礼物，没到的写能拿多少，错过的留一个点。
const props = defineProps<{ dates: string[]; today: string; days: CheckinDay[]; dailyReward: number; justSigned: string }>()
const { t } = useI18n()

const rewardText = computed(() => formatPackAmount(props.dailyReward))
const signedCount = computed(() => cells.value.filter(cell => cell.record).length)

const cells = computed(() => {
  const records = new Map(props.days.map(day => [day.date, day]))
  const weekday = new Intl.DateTimeFormat(getLocale(), { weekday: 'narrow' })
  const label = new Intl.DateTimeFormat(getLocale(), { month: 'short', day: 'numeric' })
  return props.dates.map(date => {
    const [year, month, day] = date.split('-').map(Number) as [number, number, number]
    const local = new Date(year, month - 1, day)
    const record = records.get(date)
    const isToday = date === props.today
    const state = record ? 'signed' : isToday ? 'today' : date > props.today ? 'future' : 'missed'
    const tip = record
      ? t('checkin.tips.signed', { date: label.format(local), amount: formatCurrency(record.reward) })
      : isToday ? t('checkin.tips.todayPending') : t(state === 'future' ? 'checkin.tips.future' : 'checkin.tips.missed', { date: label.format(local) })
    return { date, record, state, tip, name: isToday ? t('checkin.calendar.today') : weekday.format(local) }
  })
})
</script>

<style scoped>
.week { display: flex; min-width: 0; flex-direction: column; gap: 14px; }
.week-head { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; }
.week-title { font-size: 19px; font-weight: 750; letter-spacing: -.01em; color: var(--surface-text); }
.week-count { font-size: 13px; color: var(--surface-muted); }
.week-count strong { font-weight: 700; color: var(--surface-text); }
.week-row { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 10px; }
.week-cell { display: flex; min-width: 0; flex-direction: column; align-items: center; gap: 8px; }
.week-name { font-size: 12px; color: var(--surface-muted); white-space: nowrap; }
.week-tile {
  display: grid; height: 44px; width: 100%; max-width: 48px; place-items: center; border-radius: var(--surface-radius-item);
  font-size: 12px; font-weight: 650; color: var(--surface-muted); background: var(--surface-soft);
  transition: transform var(--motion-hover) var(--motion-ease), box-shadow var(--motion-hover) var(--motion-ease);
}
.week-cell:hover .week-tile { transform: translateY(var(--hover-lift-card)); }
.week-cell[data-state='signed'] .week-tile { color: var(--wf-on); background: var(--console-wf-main); }
.week-cell[data-state='today'] .week-tile { color: var(--wf-ink); background: var(--wf-soft); box-shadow: inset 0 0 0 2px var(--console-wf-main); }
.week-cell:is([data-state='today'], [data-new]) .week-name { font-weight: 700; color: var(--wf-ink); }
.week-cell[data-new] .week-tile { animation: week-pop 620ms var(--motion-ease-fluid) 420ms both; }
@keyframes week-pop { 0% { transform: scale(.4); opacity: .2; } 60% { transform: scale(1.16); opacity: 1; } 100% { transform: scale(1); } }
@media (max-width: 640px) { .week-row { gap: 6px; } .week-tile { height: 40px; font-size: 11px; } }
@media (prefers-reduced-motion: reduce) { .week-cell[data-new] .week-tile { animation: none; } }
</style>

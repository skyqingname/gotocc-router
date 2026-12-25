<template>
  <section class="tr">
    <header>
      <h3 class="tb-title">{{ t('teamUsage.rhythm.title') }}</h3>
      <p class="tr-peak">{{ peakText }}</p>
    </header>
    <div class="tr-grid" role="img" :aria-label="peakText">
      <template v-for="row in rows" :key="row.weekday">
        <span class="tr-day">{{ row.name }}</span>
        <span v-for="cell in row.cells" :key="cell.hour" class="tr-cell" :data-level="cell.level" :data-tip="cell.tip"></span>
      </template>
      <span></span>
      <span v-for="hour in 24" :key="hour" class="tr-hour">{{ (hour - 1) % 6 === 0 ? hour - 1 : '' }}</span>
    </div>
    <p class="tr-scale">{{ t('teamUsage.rhythm.less') }}<i v-for="level in LEVELS + 1" :key="level" class="tr-cell" :data-level="level - 1"></i>{{ t('teamUsage.rhythm.more') }}</p>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TeamUsageDashboard, TeamUsageMetric } from '@/api/admin/teamUsage'
import { getLocale } from '@/i18n'
import { formatTeamMetric } from './teamBoard'

// 使用节奏：一周七天乘二十四小时，颜色越深用得越多，一眼看出团队在什么时候干活。
const LEVELS = 5
const props = defineProps<{ data: TeamUsageDashboard; metric: TeamUsageMetric }>()
const { t } = useI18n()

const values = computed(() => new Map(props.data.rhythm.map(item => [`${item.weekday}-${item.hour}`, item[props.metric]])))
const max = computed(() => Math.max(0, ...values.value.values()))
// 2024-01-01 是周一。
const dayNames = computed(() => ['short', 'long'].map(weekday => Array.from({ length: 7 }, (_, index) =>
  new Intl.DateTimeFormat(getLocale(), { weekday: weekday as 'short' | 'long' }).format(new Date(2024, 0, 1 + index)))))
const hourRange = (hour: number) => `${String(hour).padStart(2, '0')}:00–${String(hour + 1).padStart(2, '0')}:00`

const rows = computed(() => Array.from({ length: 7 }, (_, day) => ({
  weekday: day + 1,
  name: dayNames.value[0]![day],
  cells: Array.from({ length: 24 }, (_, hour) => {
    const value = values.value.get(`${day + 1}-${hour}`) ?? 0
    return {
      hour,
      level: value > 0 ? Math.max(1, Math.ceil((value / max.value) * LEVELS)) : 0,
      tip: `${dayNames.value[1]![day]} ${hourRange(hour)} · ${formatTeamMetric(value, props.metric)}`,
    }
  }),
})))

const peakText = computed(() => {
  const peak = props.data.rhythm.reduce<TeamUsageDashboard['rhythm'][number] | null>((best, item) => best && best[props.metric] >= item[props.metric] ? best : item, null)
  return peak ? t('teamUsage.rhythm.peak', { day: dayNames.value[1]![peak.weekday - 1], hour: hourRange(peak.hour) }) : t('teamUsage.empty')
})
</script>

<style scoped>
.tr { display: flex; min-width: 0; flex-direction: column; gap: 14px; }
.tr-peak { margin-top: 3px; font-size: 12px; color: var(--surface-muted); }
.tr-grid { display: grid; grid-template-columns: auto repeat(24, minmax(0, 1fr)); align-items: center; gap: 2px; }
.tr-day { padding-right: 6px; font-size: 11px; line-height: 1; white-space: nowrap; color: var(--surface-muted); }
.tr-cell { display: block; height: 20px; border-radius: 3px; background: var(--console-level); transition: transform var(--motion-hover) var(--motion-ease); }
.tr-grid .tr-cell:hover { transform: scale(1.12); }
.tr-cell[data-level='0'] { --console-level: color-mix(in srgb, var(--surface-muted) 11%, transparent); }
.tr-cell[data-level='1'] { --console-level: rgb(var(--console-accent-500) / 24%); }
.tr-cell[data-level='2'] { --console-level: rgb(var(--console-accent-500) / 42%); }
.tr-cell[data-level='3'] { --console-level: rgb(var(--console-accent-500) / 62%); }
.tr-cell[data-level='4'] { --console-level: rgb(var(--console-accent-500) / 82%); }
.tr-cell[data-level='5'] { --console-level: rgb(var(--console-accent-600)); }
.dark .tr-cell[data-level='5'] { --console-level: rgb(var(--console-accent-300)); }
.tr-hour { font-size: 10px; line-height: 1.4; color: var(--surface-muted); white-space: nowrap; }
.tr-scale { display: flex; align-items: center; justify-content: flex-end; gap: 3px; font-size: 11px; color: var(--surface-muted); }
.tr-scale .tr-cell { height: 10px; width: 10px; }
.tr-scale .tr-cell:first-of-type { margin-left: 4px; }
.tr-scale .tr-cell:last-of-type { margin-right: 4px; }
</style>

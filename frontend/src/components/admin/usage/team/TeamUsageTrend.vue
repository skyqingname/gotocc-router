<template>
  <section class="tt">
    <header class="tt-head">
      <h3 class="tb-title">{{ t('teamUsage.trend.title', { metric: t(`teamUsage.metrics.${metric}`) }) }}</h3>
      <button v-if="hasPrevious" type="button" class="tt-previous" :aria-pressed="showPrevious" @click="showPrevious = !showPrevious"><i></i>{{ t('teamUsage.trend.previous') }}</button>
    </header>
    <div class="tt-plot">
      <Bar v-if="hasUsage" :data="chartData" :options="chartOptions" />
      <p v-else class="tb-empty">{{ t('teamUsage.empty') }}</p>
    </div>
    <ul class="tt-legend">
      <li v-for="item in series" :key="item.key"><i :style="{ backgroundColor: item.color }"></i>{{ item.label }}</li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { BarController, BarElement, CategoryScale, Chart as ChartJS, LinearScale, LineController, LineElement, PointElement, Tooltip, type ChartData, type ChartOptions, type TooltipItem } from 'chart.js'
import { Bar } from 'vue-chartjs'
import type { TeamUsageDashboard, TeamUsageMetric } from '@/api/admin/teamUsage'
import { CHART_TICK_FONT_SIZE, useChartColors } from '@/components/gotocc/dashboard/tones'
import { bucketsBetween, formatTeamAxis, formatTeamMetric, OTHER_COLOR, slotColor, valuesOn } from './teamBoard'

// 团队趋势：每个时段一根柱，按成员分段堆叠，看得出总量也看得出是谁用的；虚线是上一周期同一位置的总量。
ChartJS.register(BarController, BarElement, CategoryScale, LinearScale, LineController, LineElement, PointElement, Tooltip)

const props = defineProps<{ data: TeamUsageDashboard; metric: TeamUsageMetric; slots: Map<number, number> }>()
const { t } = useI18n()
const { colors, isDark } = useChartColors()
const showPrevious = ref(true)

const buckets = computed(() => bucketsBetween(props.data.start_date, props.data.end_date, props.data.granularity))
const previousBuckets = computed(() => bucketsBetween(props.data.previous_start_date, props.data.previous_end_date, props.data.granularity))
const hasUsage = computed(() => props.data.trend.length > 0)
const hasPrevious = computed(() => props.data.previous_trend.length > 0)

const series = computed(() => {
  const named = props.data.members.filter(member => props.slots.has(member.user_id)).map(member => ({
    key: String(member.user_id), label: member.display_name,
    color: slotColor(props.slots.get(member.user_id)!, isDark.value), values: valuesOn(buckets.value, member.trend, props.metric),
  }))
  const rest = props.data.members.filter(member => !props.slots.has(member.user_id) && member.trend.length > 0)
  if (rest.length === 0) return named
  const each = rest.map(member => valuesOn(buckets.value, member.trend, props.metric))
  return [...named, {
    key: 'other', label: t('teamUsage.trend.others', { n: rest.length }), color: isDark.value ? OTHER_COLOR.dark : OTHER_COLOR.light,
    values: buckets.value.map((_, index) => each.reduce((sum, values) => sum + values[index]!, 0)),
  }]
})

const chartData = computed(() => {
  const datasets: ChartData<'bar' | 'line', number[]>['datasets'] = series.value.map(item => ({
    type: 'bar' as const, label: item.label, data: item.values, backgroundColor: item.color, stack: 'members',
    // 相邻分段之间留 2px 底色间隙，不描边。
    borderColor: colors.value.surface, borderWidth: { top: 2, right: 0, bottom: 0, left: 0 }, borderSkipped: false as const,
    borderRadius: 3, maxBarThickness: 24, categoryPercentage: .78, barPercentage: 1, order: 2,
  }))
  if (showPrevious.value && hasPrevious.value) {
    datasets.push({
      type: 'line' as const, label: t('teamUsage.trend.previous'), data: valuesOn(previousBuckets.value, props.data.previous_trend, props.metric).slice(0, buckets.value.length),
      borderColor: colors.value.text, borderWidth: 1.5, borderDash: [6, 4], cubicInterpolationMode: 'monotone' as const,
      pointRadius: 0, pointHoverRadius: 4, pointHoverBackgroundColor: colors.value.text, stack: 'previous', order: 1,
    })
  }
  const labels = buckets.value.map(bucket => props.data.granularity === 'hour' ? bucket.slice(5, 16) : bucket.slice(5))
  return { labels, datasets } as ChartData<'bar', number[]>
})

const chartOptions = computed<ChartOptions<'bar'>>(() => ({
  responsive: true,
  maintainAspectRatio: false,
  interaction: { mode: 'index', intersect: false },
  animation: { duration: 700, easing: 'easeOutQuart' },
  plugins: {
    legend: { display: false },
    tooltip: {
      backgroundColor: colors.value.tooltip, padding: 10, cornerRadius: 8, usePointStyle: true, boxWidth: 8, boxHeight: 8, boxPadding: 4,
      filter: (item: TooltipItem<'bar'>) => (item.raw as number) > 0,
      itemSort: (a: TooltipItem<'bar'>, b: TooltipItem<'bar'>) => (b.raw as number) - (a.raw as number),
      callbacks: {
        title: (items: TooltipItem<'bar'>[]) => items.length ? buckets.value[items[0]!.dataIndex]! : '',
        label: (item: TooltipItem<'bar'>) => `${item.dataset.label}: ${formatTeamMetric(item.raw as number, props.metric)}`,
        footer: (items: TooltipItem<'bar'>[]) => items.length
          ? t('teamUsage.trend.total', { value: formatTeamMetric(series.value.reduce((sum, item) => sum + item.values[items[0]!.dataIndex]!, 0), props.metric) })
          : '',
      },
    },
  },
  scales: {
    x: { stacked: true, grid: { display: false }, border: { color: colors.value.grid }, ticks: { color: colors.value.text, maxRotation: 0, autoSkip: true, maxTicksLimit: 9, font: { size: CHART_TICK_FONT_SIZE } } },
    y: { stacked: true, beginAtZero: true, border: { display: false }, grid: { color: colors.value.grid, drawTicks: false }, ticks: { color: colors.value.text, padding: 8, maxTicksLimit: 5, font: { size: CHART_TICK_FONT_SIZE }, callback: (value: string | number) => formatTeamAxis(Number(value), props.metric) } },
  },
}))
</script>

<style scoped>
.tt { display: flex; min-width: 0; flex-direction: column; gap: 12px; }
.tt-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.tt-previous { display: inline-flex; align-items: center; gap: 6px; border-radius: var(--surface-radius-control); padding: 4px 8px; font-size: 12px; color: var(--surface-muted); }
.tt-previous:hover { background: var(--surface-hover); }
.tt-previous[aria-pressed='false'] { opacity: .5; }
.tt-previous i { width: 14px; border-top: 2px dashed currentColor; }
.tt-plot { position: relative; height: 268px; flex: 1 0 268px; }
.tt-legend { display: flex; flex-wrap: wrap; gap: 6px 16px; font-size: 12px; color: var(--surface-muted); }
.tt-legend li { display: inline-flex; align-items: center; gap: 6px; }
.tt-legend i { height: 9px; width: 9px; border-radius: 3px; }
</style>

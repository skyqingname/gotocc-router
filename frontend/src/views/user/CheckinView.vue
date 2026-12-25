<template>
  <AppLayout appearance="user">
    <div class="ck-page wf-theme" :data-festive="festive || undefined" data-test="checkin">
      <SnowFall v-if="festive === 'christmas'" />
      <div v-if="loadFailed" class="card ck-failed">
        <span>{{ t('checkin.loadFailed') }}</span>
        <button type="button" class="btn btn-secondary btn-sm" @click="load">{{ t('checkin.retry') }}</button>
      </div>

      <template v-else-if="current">
        <section class="card ck-hero" :data-festive="festive || undefined">
          <div class="ck-hero-main">
            <dl class="ck-month">
              <div :data-tip="t('checkin.tips.monthDays')">
                <dt><Icon name="calendar" size="sm" />{{ t('checkin.stats.monthDays') }}</dt>
                <dd class="ck-month-days">{{ t('checkin.stats.days', { n: Math.round(monthDaysShown) }) }}</dd>
              </div>
              <div :data-tip="t('checkin.tips.monthReward')">
                <dt>{{ t('checkin.stats.monthReward') }}</dt>
                <dd>{{ formatCurrency(monthRewardShown) }}</dd>
              </div>
            </dl>

            <div class="ck-week">
              <CheckinWeek :dates="weekDates" :today="current.today" :days="weekRecords" :daily-reward="current.daily_reward" :just-signed="gained?.date ?? ''" />
              <p :key="hintKey" class="ck-hint gc-reveal" :data-state="!current.unlocked ? 'locked' : undefined">{{ hintText }}</p>
            </div>

            <div class="ck-action">
              <CheckinTearCalendar :today="current.today" :state="!current.unlocked ? 'locked' : current.checked_in_today ? 'done' : 'ready'" :just-signed="gained !== null" :festive="festive">
                <RouterLink
                  v-if="!current.unlocked"
                  :to="rechargePath(app.cachedPublicSettings)"
                  class="ck-strip"
                  data-state="locked"
                  data-test="checkin-locked"
                  :data-tip="t('checkin.tips.locked')"
                ><Icon name="lock" size="sm" />{{ t('checkin.button.locked') }}</RouterLink>
                <button
                  v-else-if="!current.checked_in_today"
                  v-support-readonly
                  type="button"
                  class="ck-strip"
                  data-state="ready"
                  data-test="checkin-button"
                  :disabled="submitting"
                  :data-tip="t('checkin.tips.checkIn', { amount: formatCurrency(current.today_reward) })"
                  @click="checkIn"
                >
                  <span class="ck-strip-sheen" aria-hidden="true"></span>
                  <Icon v-if="current.today_milestone_days" name="gift" size="sm" />
                  {{ submitting ? t('checkin.button.checking') : t('checkin.button.checkIn', { amount: formatPackAmount(current.today_reward) }) }}
                </button>
                <div v-else class="ck-strip" data-state="done" data-test="checkin-done" :data-tip="t('checkin.tips.done')">{{ t('checkin.button.done') }}</div>
              </CheckinTearCalendar>
              <span v-if="gained" :key="gained.date" class="ck-gained gc-num" data-test="checkin-gained">{{ t('checkin.gained', { amount: formatCurrency(gainedShown) }) }}</span>
            </div>
          </div>

          <p v-if="gained?.milestone_days" :key="`ms-${gained.milestone_days}`" class="ck-milestone-banner gc-reveal" data-test="checkin-milestone">
            <Icon name="trophy" size="sm" />
            {{ t('checkin.gainedMilestone', { days: gained.milestone_days, amount: formatCurrency(gained.milestone_reward) }) }}
          </p>

          <CheckinMilestones
            :milestones="current.milestones"
            :days="current.month_days"
            :just-reached="gained?.milestone_days ?? 0"
          />
        </section>

        <WelfarePackCard :festive="festive" />

        <div class="ck-body">
          <CheckinCalendar
            :month="viewed!.month"
            :current-month="current.current_month"
            :today="current.today"
            :days="viewed!.days"
            :month-reward="viewed!.month_reward"
            :loading="monthLoading"
            :just-signed="gained?.date ?? ''"
            @change="selectMonth"
          />

          <aside class="ck-side">
            <section class="card ck-stats">
              <div class="ck-stat" :data-tip="t('checkin.tips.totalReward')">
                <span class="ck-stat-icon" data-tone="amber"><Icon name="trophy" size="sm" /></span>
                <span class="ck-stat-label">{{ t('checkin.stats.totalReward') }}</span>
                <strong class="ck-stat-value gc-num">{{ formatCurrency(totalRewardShown) }}</strong>
              </div>
            </section>

            <section class="card ck-rules">
              <h3 class="ck-rules-title">{{ t('checkin.rules.title') }}</h3>
              <ul>
                <li>{{ t('checkin.rules.daily', { amount: formatCurrency(current.daily_reward) }) }}</li>
                <li v-for="item in current.milestones" :key="item.days">{{ t('checkin.rules.milestone', { days: item.days, amount: formatCurrency(item.reward) }) }}</li>
                <li>{{ t('checkin.rules.month') }}</li>
                <li>{{ t('checkin.rules.unlock') }}</li>
                <li>{{ t('checkin.rules.timezone', { tz: current.timezone }) }}</li>
              </ul>
            </section>
          </aside>
        </div>
      </template>

      <template v-else>
        <div class="gc-skeleton h-[260px] w-full"></div>
        <div class="gc-skeleton h-[420px] w-full"></div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import CheckinMilestones from '@/components/gotocc/checkin/CheckinMilestones.vue'
import CheckinCalendar from '@/components/gotocc/checkin/CheckinCalendar.vue'
import CheckinTearCalendar from '@/components/gotocc/checkin/CheckinTearCalendar.vue'
import CheckinWeek from '@/components/gotocc/checkin/CheckinWeek.vue'
import { festiveThemeOn } from '@/components/gotocc/festive/festive'
import SnowFall from '@/components/gotocc/festive/SnowFall.vue'
import WelfarePackCard from '@/components/gotocc/welfare/WelfarePackCard.vue'
import { formatPackAmount } from '@/components/gotocc/welfare/welfareFormat'
import { useCountUp } from '@/components/gotocc/dashboard/useCountUp'
import { checkinAPI, type CheckinDay, type CheckinOverview, type CheckinResult } from '@/api/checkin'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import { rechargePath } from '@/router/walletRedirect'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatCurrency, formatDateLocalInput } from '@/utils/format'
import '@/styles/welfare.css'

// 福利中心：第一张卡是每日签到（本月合计、本周七格、手撕台历按钮、每月累计奖励），第二张是福利包，
// 再下面左边月历可切月，右边是累计获得与规则。规则和金额全部来自接口。
// 节日当天（根目录 festive-theme.json 的日期，按站点时区）整页换节日配色、飘雪和装饰。
const { t } = useI18n()
const app = useAppStore()
const auth = useAuthStore()

const current = shallowRef<CheckinOverview | null>(null)
const viewed = shallowRef<CheckinOverview | null>(null)
const loadFailed = ref(false)
const monthLoading = ref(false)
const submitting = ref(false)
const gained = shallowRef<CheckinResult | null>(null)

const festive = computed(() => festiveThemeOn(current.value?.today))

// 本周一到周日；跨月的那几天在上个月的签到记录里，单独取一次。
const weekDates = computed(() => {
  const [year, month, day] = current.value!.today.split('-').map(Number) as [number, number, number]
  const monday = day - (new Date(year, month - 1, day).getDay() + 6) % 7
  return Array.from({ length: 7 }, (_, index) => formatDateLocalInput(new Date(year, month - 1, monday + index)))
})
const lastMonthDays = shallowRef<CheckinDay[]>([])
const weekRecords = computed(() => [...lastMonthDays.value, ...current.value!.days])

const hintKey = computed(() => !current.value!.unlocked ? 'locked' : current.value!.checked_in_today ? 'done' : 'ready')
const hintText = computed(() => {
  const view = current.value!
  if (!view.unlocked) return t('checkin.hint.locked')
  if (view.checked_in_today) return t('checkin.hint.done')
  if (view.today_milestone_days) return t('checkin.hint.milestoneToday', { days: view.today_milestone_days, amount: formatCurrency(view.today_reward) })
  return t('checkin.hint.ready')
})

const monthDaysShown = useCountUp(() => current.value?.month_days ?? 0, 700)
const monthRewardShown = useCountUp(() => current.value?.month_reward ?? 0, 900)
const totalRewardShown = useCountUp(() => current.value?.total_reward ?? 0, 900)
const gainedShown = useCountUp(() => gained.value?.total ?? 0, 900)

async function load() {
  loadFailed.value = false
  try {
    const overview = await checkinAPI.getOverview()
    current.value = overview
    const firstMonth = weekDates.value[0]!.slice(0, 7)
    lastMonthDays.value = firstMonth === overview.month ? [] : (await checkinAPI.getOverview(firstMonth)).days
    if (!viewed.value || viewed.value.month === overview.month) viewed.value = overview
    else viewed.value = await checkinAPI.getOverview(viewed.value.month)
  } catch (err) {
    loadFailed.value = true
    app.showError(extractApiErrorMessage(err, t('checkin.loadFailed')))
  }
}

async function selectMonth(month: string) {
  if (month === current.value!.month) {
    viewed.value = current.value
    return
  }
  monthLoading.value = true
  try {
    viewed.value = await checkinAPI.getOverview(month)
  } catch (err) {
    app.showError(extractApiErrorMessage(err, t('checkin.loadFailed')))
  } finally {
    monthLoading.value = false
  }
}

async function checkIn() {
  submitting.value = true
  try {
    gained.value = await checkinAPI.checkIn()
    if (auth.user) auth.user = { ...auth.user, balance: gained.value.balance }
    await Promise.all([load(), auth.refreshUser()])
  } catch (err) {
    app.showError(extractApiErrorMessage(err, t('checkin.loadFailed')))
    await load()
  } finally {
    submitting.value = false
  }
}

// 跨过站点午夜时同步签到日和节日主题，计时不依赖用户所在时区。
watch(current, (overview, _, onCleanup) => {
  if (!overview?.next_day_in_ms) return
  const timer = window.setTimeout(() => {
    gained.value = null
    void load()
  }, overview.next_day_in_ms)
  onCleanup(() => window.clearTimeout(timer))
})
onMounted(() => { void load() })
</script>

<style scoped>
.ck-page { display: flex; width: 100%; max-width: 72rem; flex-direction: column; gap: 14px; margin-inline: auto; }
.ck-failed { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; padding: 14px 16px; font-size: 13px; color: var(--surface-muted); }

.ck-hero { display: flex; flex-direction: column; gap: 20px; padding: 22px 26px 24px; }
.ck-hero-main { display: flex; align-items: center; gap: 20px 34px; }
.ck-month { display: flex; min-width: 9.5rem; flex: none; flex-direction: column; align-items: center; gap: 12px; align-self: stretch; justify-content: center; border-right: 1px solid var(--surface-edge); padding-right: 34px; text-align: center; }
.ck-month dt { display: inline-flex; align-items: center; gap: 6px; font-size: 13px; color: var(--surface-muted); }
.ck-month dt :deep(svg) { color: var(--wf-ink); }
.ck-month dd { margin-top: 2px; font-size: 15px; font-weight: 650; color: var(--surface-text); }
.ck-month .ck-month-days { font-size: 34px; font-weight: 750; line-height: 1.2; letter-spacing: -.03em; }
.ck-week { display: flex; min-width: 0; flex: 1; flex-direction: column; gap: 12px; }
.ck-action { position: relative; flex: none; }

/* 台历底部那一条就是签到按钮。 */
.ck-strip {
  position: relative; display: flex; min-height: 42px; width: 100%; align-items: center; justify-content: center; gap: 6px; overflow: hidden;
  border-radius: 0 0 12px 12px; padding: 0 10px; font-size: 14px; font-weight: 700; white-space: nowrap;
  transition: background-color var(--motion-hover) var(--motion-ease);
}
.ck-strip[data-state='ready'] { color: var(--wf-on); background: var(--console-wf-main); }
.ck-strip[data-state='ready']:hover:not(:disabled) { background: var(--console-wf-main-hover); }
.ck-strip[data-state='ready']:disabled { cursor: progress; opacity: .8; }
.ck-strip:is([data-state='done'], [data-state='locked']) { color: var(--console-wf-paper-ink); background: var(--console-wf-paper-soft); }
.ck-strip[data-state='locked']:hover { text-decoration: underline; text-underline-offset: 3px; }
.ck-strip:focus-visible { outline: 2px solid var(--console-wf-main); outline-offset: 2px; }
.ck-strip-sheen {
  position: absolute; inset: 0; pointer-events: none;
  background: linear-gradient(105deg, transparent 30%, rgb(255 255 255 / 38%) 48%, transparent 66%);
  transform: translateX(-120%); animation: ck-sheen 3.2s var(--motion-ease-fluid) 1.2s infinite;
}
@keyframes ck-sheen { 0%, 60% { transform: translateX(-120%); } 100% { transform: translateX(120%); } }
.ck-gained {
  position: absolute; right: 4px; top: 4px; z-index: 6; border-radius: var(--surface-radius-tag); padding: 3px 10px;
  font-size: 14px; font-weight: 750; color: var(--wf-on); pointer-events: none; background: var(--console-wf-main);
  box-shadow: 0 10px 20px -8px var(--wf-glow); animation: ck-gained 3s var(--motion-ease-fluid) 700ms both;
}
@keyframes ck-gained {
  0% { opacity: 0; transform: translateY(16px) scale(.8); }
  12% { opacity: 1; transform: translateY(-4px) scale(1.05); }
  20% { transform: translateY(0) scale(1); }
  80% { opacity: 1; }
  100% { opacity: 0; transform: translateY(-14px); }
}
.ck-hint { font-size: 12px; line-height: 1.6; color: var(--surface-muted); }
.ck-hint[data-state='locked'] { font-weight: 600; color: var(--wf-ink); }
.ck-milestone-banner {
  display: flex; align-items: center; gap: 8px; border-radius: 12px; padding: 10px 14px;
  font-size: 13px; font-weight: 650; color: theme('colors.amber.800');
  background: linear-gradient(90deg, rgb(251 191 36 / 20%), rgb(249 115 22 / 8%));
  box-shadow: inset 0 0 0 1px rgb(251 191 36 / 35%);
}
.dark .ck-milestone-banner { color: theme('colors.amber.200'); }

.ck-body { display: grid; grid-template-columns: minmax(0, 1fr) 19rem; align-items: start; gap: 14px; }
.ck-side { display: flex; min-width: 0; flex-direction: column; gap: 14px; }
.ck-stats { display: flex; flex-direction: column; gap: 4px; padding: 10px; }
.ck-stat {
  display: grid; grid-template-columns: auto 1fr auto; align-items: center; gap: 10px; border-radius: 12px; padding: 10px;
  transition: background-color var(--motion-hover) var(--motion-ease);
}
.ck-stat:hover { background: var(--surface-hover); }
.ck-stat-icon { display: grid; height: 32px; width: 32px; place-items: center; border-radius: 10px; }
.ck-stat-icon[data-tone='amber'] { color: theme('colors.amber.600'); background: rgb(251 191 36 / 16%); }
.dark .ck-stat-icon[data-tone='amber'] { color: theme('colors.amber.300'); }
.ck-stat-label { font-size: 13px; color: var(--surface-muted); }
.ck-stat-value { font-size: 17px; font-weight: 750; color: var(--surface-text); }
.ck-rules { padding: 16px 18px; }
.ck-rules-title { font-size: 13px; font-weight: 650; color: var(--surface-text); }
.ck-rules ul { margin-top: 8px; display: flex; flex-direction: column; gap: 6px; }
.ck-rules li { position: relative; padding-left: 14px; font-size: 12px; line-height: 1.6; color: var(--surface-muted); }
.ck-rules li::before { content: ''; position: absolute; left: 2px; top: .62em; height: 5px; width: 5px; border-radius: 9999px; background: var(--console-wf-main); }

@media (max-width: 1100px) {
  .ck-hero-main { flex-wrap: wrap; }
  .ck-month { order: 2; flex: 1 1 100%; flex-direction: row; justify-content: space-around; border-right: 0; border-top: 1px solid var(--surface-edge); padding: 14px 0 0; }
}
@media (max-width: 1024px) {
  .ck-body { grid-template-columns: minmax(0, 1fr); }
  .ck-side { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 760px) {
  .ck-week { flex-basis: 100%; }
  .ck-action { order: -1; margin-inline: auto; }
}
@media (max-width: 640px) {
  .ck-hero { padding: 18px 16px; gap: 16px; }
  .ck-side { grid-template-columns: minmax(0, 1fr); }
}
@media (prefers-reduced-motion: reduce) {
  .ck-strip-sheen { animation: none; }
}
</style>

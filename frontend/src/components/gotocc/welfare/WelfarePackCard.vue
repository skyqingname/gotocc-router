<template>
  <section class="card wp wf-theme" :data-festive="festive || undefined" data-test="welfare-pack">
    <ChristmasLights v-if="festive === 'christmas'" />

    <div v-if="loadFailed" class="wp-empty">
      <span>{{ t('welfare.loadFailed') }}</span>
      <button type="button" class="btn btn-secondary btn-sm" @click="load">{{ t('checkin.retry') }}</button>
    </div>
    <div v-else-if="!overview" class="gc-skeleton h-[320px] w-full"></div>

    <template v-else>
      <header class="wp-head">
        <h2 class="wp-title">{{ pack ? pack.title : t('welfare.title') }}</h2>
        <template v-if="pack">
          <span class="wp-divider" aria-hidden="true"></span>
          <span class="wp-issue">{{ t('welfare.issue', { n: pack.issue_no }) }}</span>
          <span class="wp-status" :data-state="state" data-test="welfare-status">{{ t(`welfare.status.${state}`) }}</span>
          <button v-if="pack.claim" type="button" class="wp-replay" :aria-label="t('welfare.replay')" :data-tip="t('welfare.replay')" @click="openCodes(true)">
            <Icon name="sync" size="sm" />
          </button>
        </template>
        <button type="button" class="wp-rules" @click="rulesOpen = true"><Icon name="questionCircle" size="sm" />{{ t('welfare.rules.title') }}</button>
      </header>

      <p v-if="!pack" class="wp-empty">{{ t('welfare.empty') }}</p>
      <template v-else>
        <div class="wp-ticket">
          <div class="wp-main">
            <div class="wp-copy">
              <p class="wp-amount">
                <strong>{{ formatPackAmount(pack.claim ? pack.claim.total_amount : pack.amount) }}</strong>
                <span>{{ headline }}</span>
              </p>
              <p class="wp-note">
                <Icon :name="pack.claim ? 'checkCircle' : 'gift'" size="sm" />
                <span>{{ note }}</span>
              </p>
            </div>
            <div class="wp-art" :data-festive="festive || undefined" aria-hidden="true">
              <ChristmasTree v-if="festive === 'christmas'" class="wp-tree" />
              <div class="wp-tickets">
                <WelfareTicket tone="ghost" class="wp-ticket-back" />
                <WelfareTicket class="wp-ticket-front" :label="pack.claim?.doubled ? '×2' : formatPackAmount(pack.amount)" :festive="festive" />
                <svg class="wp-spark" data-at="a" viewBox="0 0 24 24"><path d="M12 0l2.6 9.4L24 12l-9.4 2.6L12 24l-2.6-9.4L0 12l9.4-2.6z" /></svg>
                <svg class="wp-spark" data-at="b" viewBox="0 0 24 24"><path d="M12 0l2.6 9.4L24 12l-9.4 2.6L12 24l-2.6-9.4L0 12l9.4-2.6z" /></svg>
              </div>
            </div>
          </div>

          <div class="wp-stub">
            <div class="wp-stock">
              <strong>{{ t('welfare.remaining', { n: pack.remaining_count.toLocaleString() }) }}</strong>
              <span>{{ t('welfare.total', { n: pack.total_count.toLocaleString() }) }}</span>
            </div>
            <div class="wp-meter" role="progressbar" :aria-valuenow="pack.remaining_count" aria-valuemin="0" :aria-valuemax="pack.total_count" :aria-label="t('welfare.remaining', { n: pack.remaining_count })">
              <i :style="{ width: `${(pack.remaining_count / pack.total_count) * 100}%` }"></i>
            </div>

            <button v-if="pack.claim" type="button" class="wf-button wp-action" data-test="welfare-codes" @click="openCodes(false)">{{ t('welfare.action.codes') }}</button>
            <RouterLink v-else-if="state === 'locked'" :to="rechargePath(app.cachedPublicSettings)" class="wf-button wf-button-quiet wp-action" data-test="welfare-locked">
              <Icon name="lock" size="sm" />{{ t('welfare.action.locked') }}
            </RouterLink>
            <button
              v-else
              v-support-readonly
              type="button"
              class="wf-button wp-action"
              data-test="welfare-claim"
              :disabled="state !== 'open' || submitting"
              :data-busy="submitting || undefined"
              @click="claim"
            >
              <span v-if="state === 'open'" class="wp-sheen" aria-hidden="true"></span>
              {{ actionText }}
            </button>
            <p class="wp-foot">{{ footnote }}</p>
          </div>
        </div>

        <footer class="wp-time">
          <span><Icon name="clock" size="sm" />{{ t('welfare.period', { from: formatZonedShort(pack.opens_at, overview.timezone), to: formatZonedShort(pack.closes_at, overview.timezone), tz: timezoneLabel }) }}</span>
          <button type="button" class="wp-history" @click="historyOpen = true">{{ t('welfare.history.title') }}<Icon name="chevronRight" size="sm" /></button>
        </footer>
      </template>

    </template>

    <WelfareClaimDialog
      v-if="overview"
      :show="dialog !== null"
      :pack="dialog?.pack ?? null"
      :reveal="dialog?.reveal ?? false"
      :festive="festive"
      @close="dialog = null"
      @redeemed="onRedeemed"
    />
    <WelfareHistoryDialog v-if="overview" :show="historyOpen" :timezone="overview.timezone" @close="historyOpen = false" @codes="showHistoryCodes" />
    <BaseDialog :show="rulesOpen" :title="t('welfare.rules.title')" close-on-click-outside @close="rulesOpen = false">
      <ul class="wp-rule-list">
        <li>{{ t('welfare.rules.once') }}</li>
        <li>{{ t('welfare.rules.stock') }}</li>
        <li v-if="pack?.double_enabled">{{ t('welfare.rules.double') }}</li>
        <li>{{ t('welfare.rules.code') }}</li>
        <li v-if="pack?.lock_reason">{{ t('welfare.rules.recharge') }}</li>
        <li>{{ t('welfare.rules.funding') }}</li>
      </ul>
    </BaseDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIntervalFn } from '@vueuse/core'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import ChristmasLights from '@/components/gotocc/festive/ChristmasLights.vue'
import ChristmasTree from '@/components/gotocc/festive/ChristmasTree.vue'
import type { FestiveTheme } from '@/components/gotocc/festive/festive'
import { welfareAPI, type WelfareOverview, type WelfarePack } from '@/api/welfare'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import { rechargePath } from '@/router/walletRedirect'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage, extractI18nErrorMessage } from '@/utils/apiError'
import WelfareClaimDialog from './WelfareClaimDialog.vue'
import WelfareHistoryDialog from './WelfareHistoryDialog.vue'
import WelfareTicket from './WelfareTicket.vue'
import { formatPackAmount, formatZonedShort, remainingUntil } from './welfareFormat'

// 福利包：一张大票，左边是面额和插画，右边票根是余量和领取按钮，下面是时间和往期。
// 领到后弹出领取弹窗（节日当天换成节日版），之后按钮变成「查看兑换码」，标题旁可以重播一次。
defineProps<{ festive: FestiveTheme | null }>()

const { t } = useI18n()
const app = useAppStore()
const overview = shallowRef<WelfareOverview | null>(null)
const loadFailed = ref(false)
const submitting = ref(false)
const historyOpen = ref(false)
const rulesOpen = ref(false)
const dialog = shallowRef<{ pack: WelfarePack; reveal: boolean } | null>(null)

const pack = computed(() => overview.value?.pack ?? null)
const state = computed(() => {
  const view = pack.value!
  if (view.claim) return 'claimed'
  if (view.status !== 'open') return view.status
  if (view.remaining_count === 0) return 'soldOut'
  return view.lock_reason ? 'locked' : 'open'
})

// 以服务器时间为准倒计时：记下取数那一刻两边的时差。
const now = ref(0)
let clockOffset = 0
const { pause, resume } = useIntervalFn(() => {
  now.value = Date.now() + clockOffset
  if (now.value >= boundary.value) {
    pause()
    void load()
  }
}, 1000, { immediate: false })
// 下一个会改变状态的时刻：没开放时是开放时间，开放中是截止时间。
const boundary = computed(() => Date.parse(pack.value!.status === 'upcoming' ? pack.value!.opens_at : pack.value!.closes_at))
watch(pack, value => {
  if (value && value.status !== 'ended') resume()
  else pause()
})

const headline = computed(() => {
  if (pack.value!.claim) return t(pack.value!.claim.doubled ? 'welfare.headline.doubled' : 'welfare.headline.claimed')
  return t('welfare.headline.card')
})
const note = computed(() => {
  const view = pack.value!
  if (view.claim) return t('welfare.note.claimed', { n: view.claim.codes.length, amount: formatPackAmount(view.claim.codes[0]!.amount) })
  return t(view.double_enabled ? 'welfare.note.double' : 'welfare.note.plain')
})
const countdown = computed(() => {
  const left = remainingUntil(new Date(boundary.value).toISOString(), now.value)
  return left.days > 0
    ? t('welfare.countdown.days', { d: left.days, h: left.hours })
    : [left.hours, left.minutes, left.seconds].map(value => String(value).padStart(2, '0')).join(':')
})
const actionText = computed(() => {
  if (submitting.value) return t('welfare.action.claiming')
  if (state.value === 'upcoming') return t('welfare.action.upcoming', { left: countdown.value })
  if (state.value === 'soldOut') return t('welfare.action.soldOut')
  if (state.value === 'ended') return t('welfare.action.ended')
  return t('welfare.action.claim')
})
const footnote = computed(() => {
  if (state.value === 'claimed') return t('welfare.foot.claimed')
  if (state.value === 'locked') return t('welfare.foot.locked')
  if (state.value === 'open') return t('welfare.foot.open', { left: countdown.value })
  return t('welfare.foot.once')
})
const timezoneLabel = computed(() => overview.value!.timezone === 'Asia/Shanghai' ? t('welfare.beijing') : overview.value!.timezone)

async function load() {
  loadFailed.value = false
  try {
    const next = await welfareAPI.getOverview()
    clockOffset = Date.parse(next.server_time) - Date.now()
    now.value = Date.now() + clockOffset
    overview.value = next
  } catch (err) {
    loadFailed.value = true
    app.showError(extractApiErrorMessage(err, t('welfare.loadFailed')))
  }
}

async function claim() {
  submitting.value = true
  try {
    const claimed = await welfareAPI.claim(pack.value!.id)
    overview.value = { ...overview.value!, pack: claimed }
    dialog.value = { pack: claimed, reveal: true }
  } catch (err) {
    app.showError(extractI18nErrorMessage(err, t, 'welfare.errors', t('welfare.claimFailed')))
  } finally {
    submitting.value = false
    await load()
  }
}

const openCodes = (reveal: boolean) => { dialog.value = { pack: pack.value!, reveal } }

function showHistoryCodes(past: WelfarePack) {
  historyOpen.value = false
  dialog.value = { pack: past, reveal: false }
}

// 码存进余额后，弹窗里的状态跟着变，本期的话主卡一起更新。
function onRedeemed(updated: WelfarePack) {
  if (dialog.value?.pack.id === updated.id) dialog.value = { pack: updated, reveal: false }
  if (pack.value?.id === updated.id) overview.value = { ...overview.value!, pack: updated }
}

onMounted(() => { void load() })
</script>

<style scoped>
.wp { position: relative; display: flex; flex-direction: column; gap: 18px; padding: 22px 26px 24px; }
.wp[data-festive='christmas'] { padding-top: 44px; }
.wp-empty { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; padding: 18px 0; font-size: 13px; color: var(--surface-muted); }

.wp-head { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 12px; font-size: 13px; color: var(--surface-muted); }
.wp-title { font-size: 19px; font-weight: 750; letter-spacing: -.01em; color: var(--surface-text); }
.wp-divider { height: 18px; width: 1px; background: var(--surface-edge); }
.wp-status { display: inline-flex; align-items: center; gap: 6px; font-weight: 600; }
.wp-status::before { content: ''; height: 6px; width: 6px; border-radius: 9999px; background: currentColor; }
.wp-status:is([data-state='claimed'], [data-state='open']) { color: var(--wf-ok); }
.wp-status[data-state='locked'] { color: var(--wf-ink); }
.wp-replay { display: grid; height: 28px; width: 28px; place-items: center; border-radius: var(--surface-radius-control); color: var(--wf-ink); transition: background-color var(--motion-hover) var(--motion-ease); }
.wp-replay:hover { background: var(--wf-soft); }
.wp-replay :deep(svg) { transition: transform 420ms var(--motion-ease-fluid); }
.wp-replay:hover :deep(svg) { transform: rotate(-180deg); }
.wp-rules { display: inline-flex; align-items: center; gap: 5px; margin-left: auto; border-radius: var(--surface-radius-control); padding: 4px 8px; transition: color var(--motion-hover) var(--motion-ease); }
.wp-rules:hover { color: var(--surface-text); }

/* 票面：左右两联之间一条齿孔线，齿孔两端各咬掉半圆。 */
.wp-ticket {
  --stub: 19rem; --bite: 9px;
  display: grid; grid-template-columns: minmax(0, 1fr) var(--stub); min-height: 224px; border-radius: var(--surface-radius-card); background: var(--wf-soft);
  mask:
    radial-gradient(circle var(--bite) at calc(100% - var(--stub)) 0, transparent 97%, #000) intersect,
    radial-gradient(circle var(--bite) at calc(100% - var(--stub)) 100%, transparent 97%, #000);
}
.wp-main { display: flex; min-width: 0; align-items: center; justify-content: space-between; gap: 20px; padding: 24px 28px 24px 32px; }
.wp-copy { min-width: 0; }
.wp-amount { display: flex; flex-wrap: wrap; align-items: baseline; gap: 4px 12px; color: var(--wf-ink); }
.wp-amount strong { font-size: 60px; font-weight: 750; line-height: 1; letter-spacing: -.045em; }
.wp-amount span { font-size: 16px; font-weight: 700; }
.wp-note { display: flex; align-items: center; gap: 8px; margin-top: 14px; font-size: 14px; font-weight: 600; line-height: 1.55; color: var(--wf-ink); }
.wp-note :deep(svg) { flex: none; }

.wp-art { display: flex; flex: none; align-items: flex-end; }
.wp-tree { height: 172px; width: 145px; margin-right: -30px; }
.wp-tickets { position: relative; height: 128px; width: 176px; }
.wp-ticket-back, .wp-ticket-front { position: absolute; left: 14px; top: 20px; width: 148px; transition: transform 420ms var(--motion-ease-fluid); }
.wp-ticket-back { transform: translate(-10px, -8px) rotate(-14deg); }
.wp-ticket-front { transform: rotate(6deg); filter: drop-shadow(0 12px 16px var(--wf-glow)); }
.wp-ticket:hover .wp-ticket-back { transform: translate(-18px, -12px) rotate(-20deg); }
.wp-ticket:hover .wp-ticket-front { transform: translate(4px, -4px) rotate(9deg); }
.wp-spark { position: absolute; fill: var(--wf-ink); animation: wp-twinkle 2.8s ease-in-out infinite; }
.wp-spark[data-at='a'] { right: -2px; top: 0; height: 20px; width: 20px; }
.wp-spark[data-at='b'] { bottom: 4px; left: -4px; height: 14px; width: 14px; animation-delay: 1.1s; }
.wp-art[data-festive] .wp-spark { fill: #f5b301; }
@keyframes wp-twinkle { 0%, 100% { opacity: 1; transform: scale(1) rotate(0); } 50% { opacity: .35; transform: scale(.65) rotate(45deg); } }

.wp-stub { display: flex; min-width: 0; flex-direction: column; justify-content: center; border-left: 1.5px dashed var(--wf-track); padding: 24px 26px; }
.wp-stock { display: flex; align-items: baseline; justify-content: space-between; gap: 10px; font-size: 13px; color: var(--surface-muted); }
.wp-stock strong { font-size: 15px; font-weight: 700; color: var(--surface-text); }
.wp-meter { margin-top: 10px; height: 6px; overflow: hidden; border-radius: 9999px; background: var(--wf-track); }
.wp-meter > i { display: block; height: 100%; border-radius: inherit; background: var(--console-wf-main); transition: width 900ms var(--motion-ease-fluid); }
.wp-action { width: 100%; margin-top: 20px; }
.wp-sheen { position: absolute; inset: 0; pointer-events: none; background: linear-gradient(105deg, transparent 34%, rgb(255 255 255 / 42%) 50%, transparent 66%); transform: translateX(-120%); animation: wp-sheen 3.4s var(--motion-ease-fluid) 900ms infinite; }
@keyframes wp-sheen { 0%, 60% { transform: translateX(-120%); } 100% { transform: translateX(120%); } }
.wp-foot { margin-top: 10px; text-align: center; font-size: 12px; color: var(--surface-muted); font-variant-numeric: tabular-nums; }

.wp-time { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 16px; font-size: 13px; color: var(--surface-muted); }
.wp-time > span { display: inline-flex; align-items: center; gap: 7px; }
.wp-history { display: inline-flex; align-items: center; gap: 3px; border-radius: var(--surface-radius-control); font-weight: 600; color: var(--wf-ink); }
.wp-history :deep(svg) { transition: transform var(--motion-hover) var(--motion-ease); }
.wp-history:hover :deep(svg) { transform: translateX(var(--icon-nudge)); }

.wp-rule-list { display: flex; flex-direction: column; gap: 10px; }
.wp-rule-list li { position: relative; padding-left: 16px; font-size: 13px; line-height: 1.7; color: var(--surface-muted); }
.wp-rule-list li::before { content: ''; position: absolute; left: 2px; top: .68em; height: 5px; width: 5px; border-radius: 9999px; background: #f97316; }

@media (max-width: 1100px) {
  .wp-ticket { --stub: 16.5rem; }
  .wp-main { padding-inline: 24px 18px; }
  .wp-amount strong { font-size: 50px; }
  .wp-tree { display: none; }
}
@media (max-width: 860px) {
  .wp-ticket { grid-template-columns: minmax(0, 1fr); mask: none; }
  .wp-tree { display: block; }
  .wp-stub { border-left: 0; border-top: 1.5px dashed var(--wf-track); }
}
@media (max-width: 640px) {
  .wp { gap: 14px; padding: 18px 16px; }
  .wp-main { padding: 20px 14px 20px 18px; gap: 8px; }
  .wp-amount strong { font-size: 44px; }
  .wp-note { font-size: 13px; }
  .wp-tree { display: none; }
  .wp-tickets { height: 92px; width: 116px; }
  .wp-ticket-back, .wp-ticket-front { width: 96px; }
  .wp-stub { padding: 18px; }
}
@media (prefers-reduced-motion: reduce) {
  .wp-spark, .wp-sheen { animation: none; }
  .wp-ticket-back, .wp-ticket-front { transition: none; }
}
</style>

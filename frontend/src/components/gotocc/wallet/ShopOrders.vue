<template>
  <!-- 付款进行中和结果 -->
  <section v-if="order" class="card workspace-shell shop-order" :data-status="order.status" data-test="shop-order">
    <ol class="shop-steps" :aria-label="t('walletCenter.shop.steps.label')">
      <li v-for="(step, index) in STEPS" :key="step" :data-state="index < stepIndex ? 'done' : index === stepIndex ? 'current' : 'todo'">
        <span class="shop-step-dot"><Icon v-if="index < stepIndex" name="check" size="xs" :stroke-width="3" /><template v-else>{{ index + 1 }}</template></span>
        {{ t(`walletCenter.shop.steps.${step}`) }}
      </li>
    </ol>

    <div class="shop-order-main" aria-live="polite">
      <strong class="shop-order-amount">{{ order.status === 'completed' ? `+${withCreditUnit(order.credited_amount.toFixed(2))}` : payText(order.amount) }}</strong>
      <h2 class="shop-order-title">{{ t(`walletCenter.shop.${order.status}.title`) }}</h2>
      <p v-if="order.status === 'pending' && !order.pay_url" class="shop-order-lead">{{ t('walletCenter.shop.qrLead') }}</p>
      <p v-else-if="order.status === 'completed' && order.bonus_amount > 0" class="shop-order-lead">{{ bonusText(order.bonus_amount) }}</p>
      <p v-else class="shop-order-lead">{{ t(`walletCenter.shop.${order.status}.lead`, { amount: withCreditUnit(order.credited_amount) }) }}</p>

      <canvas v-show="order.status === 'pending' && order.qr_code" ref="qrCanvas" class="shop-qr"></canvas>

      <ul v-if="order.status === 'manual'" class="shop-cards">
        <li v-for="card in order.cards" :key="card">
          <code>{{ card }}</code>
          <button type="button" class="btn btn-secondary btn-sm" @click="copyToClipboard(card, t('walletCenter.shop.manual.copied'))"><Icon name="copy" size="sm" />{{ t('walletCenter.shop.manual.copy') }}</button>
        </li>
      </ul>

      <button v-if="shop.queryFailed" type="button" class="btn btn-secondary mt-4" @click="shop.refresh">{{ t('walletCenter.shop.retryStatus') }}</button>
      <div v-if="order.status !== 'paid'" class="shop-order-actions">
        <a v-if="order.status === 'pending' && order.pay_url" :href="order.pay_url" target="_blank" rel="noopener noreferrer" class="btn btn-primary" data-test="shop-pay-link"><Icon name="externalLink" size="sm" />{{ t('walletCenter.shop.pending.open') }}</a>
        <RouterLink v-if="order.status === 'manual'" to="/wallet?tab=redeem" class="btn btn-primary">{{ t('walletCenter.shop.manual.redeem') }}</RouterLink>
        <button type="button" class="btn" :class="order.status === 'completed' || order.status === 'expired' ? 'btn-primary' : 'btn-secondary'" data-test="shop-again" @click="shop.leaveOrder">{{ t(`walletCenter.shop.${order.status === 'pending' ? 'change' : 'again'}`) }}</button>
      </div>
    </div>

    <p class="shop-order-no">{{ t('walletCenter.shop.orderNo') }} <code>{{ order.trade_no }}</code>
      <button type="button" class="shop-copy" :aria-label="t('walletCenter.shop.copyOrderNo')" :data-tip="t('walletCenter.shop.copyOrderNo')" @click="copyToClipboard(order.trade_no, t('walletCenter.shop.orderNoCopied'))"><Icon name="copy" size="sm" /></button>
    </p>
  </section>

  <section v-if="!shop.loading && !order && shop.orders.length" class="card workspace-shell shop-recent">
    <h2 class="wallet-section-title">{{ t('walletCenter.shop.recent') }}</h2>
    <ul>
      <li v-for="item in shop.orders" :key="item.trade_no" data-test="shop-recent-row">
        <span class="shop-recent-amount">{{ payText(item.amount) }}</span>
        <span class="surface-muted">{{ formatDateTimeToMinute(item.created_at) }}</span>
        <span class="shop-recent-status" :data-status="item.status">
          <template v-if="item.status === 'completed'">
            {{ t('payment.rechargeBonus.creditedShort', { amount: withCreditUnit(item.credited_amount.toFixed(2)) }) }}
            <small v-if="item.bonus_amount > 0" class="block surface-muted">{{ bonusText(item.bonus_amount) }}</small>
          </template>
          <template v-else>{{ t(`walletCenter.shop.status.${item.status}`) }}</template>
        </span>
        <button v-if="item.status !== 'completed' && item.status !== 'expired'" type="button" class="btn btn-secondary btn-sm" @click="shop.follow(item)">{{ t(`walletCenter.shop.resume.${item.status}`) }}</button>
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import Icon from '@/components/icons/Icon.vue'
import { formatPaymentAmount } from '@/components/payment/currency'
import { useClipboard } from '@/composables/useClipboard'
import { withCreditUnit } from '@/utils/credits'
import { formatDateTimeToMinute } from '@/utils/format'
import type { useShopRecharge } from './useShopRecharge'

const props = defineProps<{ shop: ReturnType<typeof useShopRecharge> }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const order = computed(() => props.shop.order)
const STEPS = ['pay', 'confirm', 'credit'] as const
const qrCanvas = ref<HTMLCanvasElement | null>(null)
const bonusText = (bonus: number) => t('payment.orders.bonusIncluded', { amount: withCreditUnit(bonus.toFixed(2)) })
const payText = (value: number) => formatPaymentAmount(value, 'CNY')
const stepIndex = computed(() => ({ pending: 0, paid: 2, completed: 3, manual: 2, expired: 0 })[order.value!.status])

watch([qrCanvas, () => order.value?.qr_code], async ([canvas, code]) => {
  if (canvas && code) await QRCode.toCanvas(canvas, code, { width: 200, margin: 2, errorCorrectionLevel: 'M' })
}, { flush: 'post' })
</script>

<style scoped>
/* 订单进度：上面三步，中间大号金额和一句话，下面是操作和订单号 */
.shop-order { display: flex; flex-direction: column; align-items: center; gap: 30px; padding: 30px 24px 24px; border-radius: var(--surface-radius); }
.shop-steps { display: flex; width: 100%; max-width: 30rem; justify-content: space-between; font-size: 13px; color: var(--surface-muted); }
.shop-steps li { position: relative; display: flex; flex: 1; flex-direction: column; align-items: center; gap: 8px; }
.shop-steps li + li::before { content: ''; position: absolute; top: 14px; right: calc(50% + 22px); left: calc(-50% + 22px); height: 2px; border-radius: 2px; background: var(--surface-edge); }
.shop-steps li:is([data-state='done'], [data-state='current']) { font-weight: 650; color: var(--surface-text); }
.shop-steps li:is([data-state='done'], [data-state='current']) + li:not([data-state='todo'])::before { --console-step: #10b981; background: var(--console-step); }
.shop-step-dot { display: grid; height: 28px; width: 28px; place-items: center; border-radius: 9999px; font-size: 13px; font-weight: 700; background: var(--surface-soft); box-shadow: inset 0 0 0 1px var(--surface-edge); }
[data-state='done'] > .shop-step-dot { --console-step: #10b981; color: #fff; background: var(--console-step); box-shadow: none; }
[data-state='current'] > .shop-step-dot { box-shadow: inset 0 0 0 2px #f5a600; animation: shop-pulse 1.8s ease-out infinite; }
[data-status='expired'] .shop-step-dot, [data-status='manual'] .shop-step-dot { animation: none; }
@keyframes shop-pulse { from { outline: 0 solid rgb(245 166 0 / 45%); } to { outline: 10px solid rgb(245 166 0 / 0%); } }

.shop-order-main { display: flex; width: 100%; max-width: 34rem; flex-direction: column; align-items: center; text-align: center; }
.shop-order-amount { font-size: 46px; font-weight: 800; line-height: 1.1; letter-spacing: -.035em; color: var(--surface-text); font-variant-numeric: tabular-nums; }
[data-status='completed'] .shop-order-amount { color: theme('colors.emerald.600'); }
.dark [data-status='completed'] .shop-order-amount { color: theme('colors.emerald.400'); }
.shop-order-title { margin-top: 10px; font-size: 18px; font-weight: 700; color: var(--surface-text); }
.shop-order-lead { margin-top: 6px; font-size: 14px; line-height: 1.7; color: var(--surface-muted); }
.shop-qr { margin-top: 18px; border-radius: var(--surface-radius-item); }
.shop-cards { display: flex; width: 100%; flex-direction: column; gap: 8px; margin-top: 18px; }
.shop-cards li { display: flex; align-items: center; justify-content: space-between; gap: 12px; border-radius: var(--surface-radius-item); padding: 10px 12px; background: var(--surface-soft); }
.shop-cards code { min-width: 0; overflow-wrap: anywhere; text-align: left; font-size: 13px; }
.shop-order-actions { display: flex; flex-wrap: wrap; justify-content: center; gap: 10px; margin-top: 22px; }
.shop-order-no { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 6px; font-size: 12px; color: var(--surface-muted); }
.shop-order-no code { overflow-wrap: anywhere; }
.shop-copy { display: grid; height: 26px; width: 26px; place-items: center; border-radius: var(--surface-radius-control); transition: color var(--motion-hover) var(--motion-ease); }
.shop-copy:hover { color: var(--surface-text); }

.shop-recent { padding: 18px 20px; border-radius: var(--surface-radius); }
.shop-recent ul { margin-top: 8px; }
.shop-recent li { display: grid; min-height: 48px; grid-template-columns: 6rem minmax(0, 1fr) auto auto; align-items: center; gap: 6px 16px; font-size: 13px; }
.shop-recent li + li { border-top: 1px solid var(--surface-edge); }
.shop-recent-amount { font-size: 15px; font-weight: 700; color: var(--surface-text); font-variant-numeric: tabular-nums; }
.shop-recent-status { color: var(--surface-muted); }
.shop-recent-status[data-status='completed'], .shop-recent-status[data-status='expired'] { grid-column: 3 / -1; text-align: right; }
.shop-recent-status[data-status='completed'] { color: theme('colors.emerald.700'); }
.dark .shop-recent-status[data-status='completed'] { color: theme('colors.emerald.400'); }
.shop-recent-status:is([data-status='paid'], [data-status='manual']) { font-weight: 600; color: theme('colors.amber.700'); }
.dark .shop-recent-status:is([data-status='paid'], [data-status='manual']) { color: theme('colors.amber.300'); }


@media (max-width: 640px) {
  .shop-order { padding: 24px 16px 20px; }
  .shop-order-amount { font-size: 38px; }
  .shop-recent { padding: 16px; }
  .shop-recent li { grid-template-columns: minmax(0, 1fr) auto; padding: 10px 0; }
  .shop-recent-status[data-status='completed'], .shop-recent-status[data-status='expired'] { grid-column: 1 / -1; text-align: left; }
  .shop-recent-status small { display: inline; margin-left: 4px; }
}
@media (prefers-reduced-motion: reduce) { [data-state='current'] > .shop-step-dot { animation: none; } }
</style>

<template>
  <!-- 充值与订阅的「充值」选项卡，以及「订阅」选项卡里可购买的套餐；选哪个由 tab 决定。 -->
    <div class="payment-page workspace-page">
      <div v-if="loading" class="card workspace-shell workspace-scroll items-center justify-center py-20">
        <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-500 border-t-transparent"></div>
      </div>
      <template v-else>
        <div class="workspace-shell workspace-scroll payment-activity" data-testid="payment-activity" tabindex="0">
        <!-- 订阅选项卡：上方先放「我的订阅」 -->
        <slot v-if="activeTab === 'subscription' && paymentPhase === 'select' && !selectedPlan" name="lead" />
        <div v-if="errorMessage" role="alert" class="card workspace-shell border border-amber-300 p-4 text-sm text-amber-800 dark:border-amber-700 dark:text-amber-200">
          <p>{{ errorMessage }}</p>
          <p v-if="errorHintMessage" class="mt-1">{{ errorHintMessage }}</p>
        </div>
        <!-- Payment in progress (shared by recharge and subscription) -->
        <template v-if="paymentPhase === 'paying'">
          <PaymentStatusPanel
            :order-id="paymentState.orderId"
            :amount="paymentState.amount"
            :pay-amount="paymentState.payAmount"
            :qr-code="paymentState.qrCode"
            :expires-at="paymentState.expiresAt"
            :payment-type="paymentState.paymentType"
            :pay-url="paymentState.payUrl"
            :order-type="paymentState.orderType"
            :currency="paymentState.currency || selectedCurrency"
            :out-trade-no="paymentState.outTradeNo"
            :mobile-alipay-deep-link="paymentState.alipayMobilePrecreateDeepLink"
            @done="onPaymentDone"
            @success="onPaymentSuccess"
            @settled="onPaymentSettled"
          />
        </template>
        <!-- Tab content (select phase) -->
        <template v-else>
          <!-- Neither top-up nor subscriptions available (balance recharge disabled via API while subscriptions are off) -->
          <div v-if="tabs.length === 0" class="card workspace-shell py-16 text-center">
            <p class="surface-muted">{{ t('payment.billingUnavailable') }}</p>
          </div>
          <!-- Top-up Tab -->
          <template v-else-if="activeTab === 'recharge'">
            <div v-if="methodOptions.length === 0" class="card workspace-shell py-16 text-center">
              <p class="surface-muted">{{ t('payment.notAvailable') }}</p>
            </div>
            <!-- 充值台：屏幕、金额键、明细、支付方式和支付键都装在一块带厚度的底座上 -->
            <div v-else-if="!nativeShop || !shop.order" class="recharge-stage" :data-test="nativeShop ? 'shop-recharge' : undefined">
              <div class="recharge-console">
                <!-- 充值赠送活动文案（后台 Markdown 配置，空则不渲染） -->
                <div
                  v-if="renderedBonusNotice"
                  class="recharge-notice leading-relaxed [&_a]:font-medium [&_a]:underline [&_h1]:text-base [&_h1]:font-semibold [&_h2]:text-base [&_h2]:font-semibold [&_h3]:text-sm [&_h3]:font-semibold [&_ol]:my-1 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:my-1 [&_strong]:font-semibold [&_ul]:my-1 [&_ul]:ml-5 [&_ul]:list-disc"
                  data-testid="recharge-bonus-notice"
                  v-html="renderedBonusNotice"
                ></div>
                <div v-if="nativeShop && !shop.ready" class="shop-message" aria-live="polite">
                  <div v-if="shop.loading" class="gc-skeleton h-44 w-full"></div>
                  <template v-else>
                    <p>{{ t(shop.loadFailed ? 'walletCenter.shop.loadFailed' : 'walletCenter.shop.soldOut') }}</p>
                    <button type="button" class="btn btn-secondary btn-sm" @click="shop.load">{{ t('common.retry') }}</button>
                  </template>
                </div>
                <AmountInput
                  v-else-if="!shopSelected || nativeShop"
                  v-model="amount"
                  :amounts="nativeShop ? shop.amounts : RECHARGE_AMOUNTS"
                  :min="nativeShop ? shop.min : globalMinAmount"
                  :max="nativeShop ? shop.max : globalMaxAmount"
                  :bonus-tiers="rechargeBonusTiers"
                  :bonus-mode="rechargeBonusMode"
                  :currency="selectedCurrency"
                >
                  <template #readout>
                    <div class="recharge-readout" data-testid="recharge-credited-row">
                      <span class="recharge-readout-label">{{ t('payment.creditedBalance') }}</span>
                      <strong class="recharge-readout-value" :class="{ 'is-idle': creditedAmount <= 0 }">{{ withCreditUnit(creditedAmount.toFixed(2)) }}</strong>
                    </div>
                  </template>
                </AmountInput>
                <p v-if="amountError" class="recharge-error" :data-test="nativeShop ? 'shop-amount-error' : undefined">{{ amountError }}</p>
                <!-- 有优惠、赠送或手续费时才列明细；到账在屏幕上，实付在支付键上 -->
                <div v-if="creditedAmount > 0 && (showActualPay || showBonusRow)" class="recharge-ledger">
                  <div class="recharge-ledger-item">
                    <span>{{ t(nativeShop ? 'payment.amountLabel' : 'payment.paymentAmount') }}</span>
                    <strong :class="{ 'line-through opacity-50': discountAmount > 0 }">{{ formatSelectedPaymentAmount(validAmount) }}</strong>
                  </div>
                  <div v-if="discountAmount > 0" class="recharge-ledger-item" data-testid="recharge-discount-row">
                    <span>{{ t('payment.rechargeBonus.discountLabelWithPercent', { percent: formatRechargeBonusNumber(bonusQuote.percent) }) }}</span>
                    <strong class="text-red-600 dark:text-red-400">-{{ formatSelectedPaymentAmount(discountAmount) }}</strong>
                  </div>
                  <div v-if="feeRate > 0" class="recharge-ledger-item">
                    <span>{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                    <strong>{{ formatSelectedPaymentAmount(feeAmount) }}</strong>
                  </div>
                  <div v-if="showBonusRow" class="recharge-ledger-item" data-testid="recharge-bonus-row">
                    <span>{{ t('payment.rechargeBonus.amountLabelWithPercent', { percent: formatRechargeBonusNumber(bonusQuote.percent) }) }}</span>
                    <strong class="text-red-600 dark:text-red-400">+{{ withCreditUnit(bonusQuote.bonus.toFixed(2)) }}</strong>
                  </div>
                  <div v-if="showActualPay" class="recharge-ledger-item">
                    <span>{{ t('payment.actualPay') }}</span>
                    <strong>{{ formatSelectedPaymentAmount(totalAmount) }}</strong>
                  </div>
                </div>
                <div class="recharge-pay-row" :class="{ 'link-only': shopSelected && !nativeShop }" data-testid="recharge-checkout-action">
                  <PaymentMethodSelector
                    recharge
                    :methods="methodOptions"
                    :selected="shopSelected ? 'shop' : selectedMethod"
                    :busy="submitting || shop.submitting"
                    @select="selectRechargeMethod"
                  />
                  <button
                    v-if="!shopSelected || nativeShop" v-support-readonly type="button"
                    class="keycap keycap-ink payment-pay-key recharge-pay-key"
                    :data-test="nativeShop ? 'shop-pay' : undefined"
                    :disabled="!canSubmit || submitting || shop.submitting" @click="handleSubmitRecharge"
                  >
                    <span class="keycap-skirt"></span>
                    <span class="keycap-face">
                      <span v-if="submitting || shop.submitting" class="flex items-center justify-center gap-2">
                        <span class="h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent"></span>
                        {{ t(shop.submitting ? 'walletCenter.shop.creating' : 'common.processing') }}
                      </span>
                      <span v-else>{{ nativeShop ? t('walletCenter.shop.pay') : `${t('payment.createOrder')} ${formatSelectedPaymentAmount(totalAmount)}` }}<span class="payment-pay-enter" aria-hidden="true">↵</span></span>
                    </span>
                  </button>
                </div>
                <p v-if="nativeShop && shop.ready" class="shop-promise">{{ t('walletCenter.shop.promise') }}</p>
              </div>
            </div>
            <ShopOrders v-if="nativeShop" :shop="shop" />
            <ShopLink v-else-if="shopSelected" />
          </template>
          <!-- Subscribe Tab -->
          <template v-else-if="activeTab === 'subscription'">
            <!-- Subscription confirm (inline, replaces plan list) -->
            <template v-if="selectedPlan">
              <div class="card workspace-shell p-5">
                <!-- Header: platform badge + plan name -->
                <div class="mb-3 flex flex-wrap items-center gap-2">
                  <span :class="['rounded-md border px-2 py-0.5 text-xs font-medium', planBadgeClass]">
                    {{ platformLabel(selectedPlan.group_platform || '') }}
                  </span>
                  <h3 class="text-lg font-bold text-gray-900 dark:text-white">{{ selectedPlan.name }}</h3>
                </div>
                <!-- Price -->
                <div class="flex items-baseline gap-2">
                  <span v-if="selectedPlan.original_price" class="text-sm line-through surface-muted">
                    {{ formatSelectedSubscriptionPaymentAmount(selectedPlan.original_price) }}
                  </span>
                  <span :class="['text-3xl font-bold', planTextClass]">{{ formatSelectedSubscriptionPaymentAmount(selectedPlan.price) }}</span>
                  <span class="text-sm surface-muted">/ {{ planValiditySuffix }}</span>
                </div>
                <!-- Description -->
                <p v-if="selectedPlan.description" class="mt-2 text-sm leading-relaxed surface-muted">
                  {{ selectedPlan.description }}
                </p>
                <!-- Rate + Limits grid -->
                <div class="mt-3 grid grid-cols-2 gap-3">
                  <div>
                    <span class="text-xs surface-muted">{{ t('payment.planCard.rate') }}</span>
                    <div class="flex items-baseline">
                      <span :class="['text-lg font-bold', planTextClass]">{{ planRateLabel(selectedPlan) ?? t('billingRates.unknown') }}</span>
                    </div>
                  </div>
                  <div v-if="planHasPeakRate(selectedPlan)">
                    <span class="text-xs surface-muted">{{ t('payment.planCard.peakRate') }}</span>
                    <div class="text-sm font-semibold text-amber-700 dark:text-amber-300">
                      {{ planPeakRateLabel(selectedPlan) }}
                    </div>
                  </div>
                  <div v-if="selectedPlan.daily_limit_usd != null">
                    <span class="text-xs surface-muted">{{ t('payment.planCard.dailyLimit') }}</span>
                    <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">{{ withCreditUnit(selectedPlan.daily_limit_usd) }}</div>
                  </div>
                  <div v-if="selectedPlan.weekly_limit_usd != null">
                    <span class="text-xs surface-muted">{{ t('payment.planCard.weeklyLimit') }}</span>
                    <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">{{ withCreditUnit(selectedPlan.weekly_limit_usd) }}</div>
                  </div>
                  <div v-if="selectedPlan.monthly_limit_usd != null">
                    <span class="text-xs surface-muted">{{ t('payment.planCard.monthlyLimit') }}</span>
                    <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">{{ withCreditUnit(selectedPlan.monthly_limit_usd) }}</div>
                  </div>
                  <div v-if="selectedPlan.five_hour_limit_usd != null">
                    <span class="text-xs surface-muted">{{ t('payment.planCard.fiveHourLimit') }}</span>
                    <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">{{ withCreditUnit(selectedPlan.five_hour_limit_usd) }}</div>
                  </div>
                  <div v-if="selectedPlan.daily_limit_usd == null && selectedPlan.weekly_limit_usd == null && selectedPlan.monthly_limit_usd == null && selectedPlan.five_hour_limit_usd == null">
                    <span class="text-xs surface-muted">{{ t('payment.planCard.quota') }}</span>
                    <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">{{ t('payment.planCard.unlimited') }}</div>
                  </div>
                </div>
              </div>
              <PlanModelCatalog :catalog="selectedPlan.model_catalog" />
              <div v-if="enabledMethods.length >= 1" class="card workspace-shell p-6">
                <PaymentMethodSelector
                  :methods="subMethodOptions"
                  :selected="selectedMethod"
                  @select="selectedMethod = $event"
                />
              </div>
              <div v-if="feeRate > 0 && selectedPlan.price > 0" class="card workspace-shell p-6">
                <div class="space-y-2 text-sm">
                  <div class="flex justify-between">
                    <span class="surface-muted">{{ t('payment.amountLabel') }}</span>
                    <span class="text-gray-900 dark:text-white">{{ formatSelectedPaymentAmount(subPaymentAmount) }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="surface-muted">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                    <span class="text-gray-900 dark:text-white">{{ formatSelectedPaymentAmount(subFeeAmount) }}</span>
                  </div>
                  <div class="flex justify-between border-t border-gray-200 pt-2 dark:border-dark-600">
                    <span class="font-medium surface-muted">{{ t('payment.actualPay') }}</span>
                    <span class="text-lg font-bold text-primary-600 dark:text-primary-400">{{ formatSelectedPaymentAmount(subTotalAmount) }}</span>
                  </div>
                </div>
              </div>
            </template>
            <!-- Plan list -->
            <template v-else>
              <header class="wallet-section-head">
                <div class="min-w-0">
                  <h2 class="wallet-section-title">{{ t('walletCenter.subscription.plansTitle') }}</h2>
                  <p class="wallet-section-lead">{{ t('walletCenter.subscription.plansLead') }}</p>
                </div>
              </header>
              <div v-if="checkout.plans.length === 0" class="card workspace-shell py-16 text-center">
                <Icon name="gift" size="xl" class="mx-auto mb-3 text-gray-300 dark:text-dark-600" />
                <p class="surface-muted">{{ t('payment.noPlans') }}</p>
              </div>
              <div v-else class="payment-plan-grid grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
                <SubscriptionPlanCard v-for="plan in checkout.plans" :key="plan.id" catalog :plan="plan" :active-subscriptions="activeSubscriptions" @select="selectPlan" />
              </div>
            </template>
          </template>
        </template>
        <div v-if="!shopSelected && (checkout.help_text || checkout.help_image_url) && paymentPhase === 'select' && !selectedPlan" class="card workspace-shell p-4">
          <div class="flex flex-col items-center gap-3">
            <img v-if="checkout.help_image_url" :src="checkout.help_image_url" alt=""
              class="h-40 max-w-full cursor-pointer rounded-lg object-contain transition-opacity hover:opacity-80"
              @click="previewImage = checkout.help_image_url" />
            <div v-if="checkout.help_text" class="markdown-body w-full overflow-x-auto break-words" v-html="renderedHelpText"></div>
          </div>
        </div>
        </div>
        <div
          v-if="paymentPhase === 'select' && activeTab === 'subscription' && selectedPlan"
          class="card workspace-shell workspace-fixed payment-checkout-action flex flex-col gap-2 p-4"
          data-testid="subscription-checkout-action"
        >
          <button v-support-readonly type="button" class="keycap keycap-ink payment-pay-key" :disabled="!canSubmitSubscription || submitting" @click="confirmSubscribe">
            <span class="keycap-skirt"></span>
            <span class="keycap-face">
              <span v-if="submitting" class="flex items-center justify-center gap-2">
                <span class="h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent"></span>
                {{ t('common.processing') }}
              </span>
              <span v-else>{{ t('payment.createOrder') }} {{ formatSelectedPaymentAmount(subTotalAmount) }}<span class="payment-pay-enter" aria-hidden="true">↵</span></span>
            </span>
          </button>
          <button class="btn btn-secondary w-full" @click="cancelPlan">{{ t('common.cancel') }}</button>
        </div>
      </template>
    </div>
    <!-- Renewal Plan Selection Modal -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="showRenewalModal" class="fixed inset-0 z-50 flex items-center justify-center p-4 surface-overlay" @click.self="closeRenewalModal">
          <div class="glass-surface relative flex max-h-full w-full max-w-lg flex-col border p-6">
            <!-- Close button -->
            <button class="absolute right-4 top-4 rounded-lg p-1 transition-colors hover:text-gray-600 dark:hover:text-gray-200 surface-control surface-muted" @click="closeRenewalModal">
              <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" /></svg>
            </button>
            <h3 class="mb-4 shrink-0 text-lg font-semibold text-gray-900 dark:text-white">{{ t('payment.selectPlan') }}</h3>
            <div class="min-h-0 space-y-4 overflow-y-auto">
              <SubscriptionPlanCard v-for="plan in renewalPlans" :key="plan.id" :plan="plan" :active-subscriptions="activeSubscriptions" @select="selectPlanFromModal" />
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
    <!-- Image Preview Overlay -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="previewImage" class="fixed inset-0 z-[60] flex items-center justify-center surface-overlay" @click="previewImage = ''">
          <img :src="previewImage" alt="" class="max-h-[85vh] max-w-[90vw] rounded-xl object-contain shadow-2xl" />
        </div>
      </Transition>
    </Teleport>
</template>

<script setup lang="ts">
import '@/styles/keycap.css'
import '@/styles/recharge-stage.css'
import { withCreditUnit } from '@/utils/credits'
import { useLocaleRefresh } from '@/utils/localeRefresh'
import { adminSupportContext } from '@/utils/adminSupportContext'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import { ref, computed, onMounted, onScopeDispose, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import '@/styles/announcement-markdown.css'
import { useRoute, useRouter } from 'vue-router'
import { useUserView as useAuthStore } from '@/composables/useUserView'
import { usePaymentStore } from '@/stores/payment'
import { useQuoteRefresh } from '@/composables/useQuoteRefresh'
import { useSubscriptionStore } from '@/stores/subscriptions'
import { useAppStore } from '@/stores'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { paymentAPI } from '@/api/payment'
import { extractApiErrorMessage, extractI18nErrorMessage } from '@/utils/apiError'
import { isMobileDevice } from '@/utils/device'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import type { SubscriptionPlan, CheckoutInfoResponse, CreateOrderResult, OrderType } from '@/types/payment'
import { formatRechargeBonusNumber, normalizeRechargeBonusMode, normalizeRechargeBonusTiers, quoteRechargeBonus } from '@/utils/rechargeBonus'
import AmountInput from '@/components/payment/AmountInput.vue'
import { RECHARGE_AMOUNTS } from '@/components/payment/rechargeAmounts'
import PaymentMethodSelector from '@/components/payment/PaymentMethodSelector.vue'
import { METHOD_ORDER, getPaymentPopupFeatures } from '@/components/payment/providerConfig'
import {
  PAYMENT_RECOVERY_STORAGE_KEY,
  buildCreateOrderPayload,
  clearPaymentRecoverySnapshot,
  decidePaymentLaunch,
  getVisibleMethods,
  normalizeVisibleMethod,
  readPaymentRecoverySnapshot,
  type PaymentRecoverySnapshot,
  writePaymentRecoverySnapshot,
} from '@/components/payment/paymentFlow'
import { platformBadgeClass, platformTextClass, platformLabel } from '@/utils/platformColors'
import SubscriptionPlanCard from '@/components/payment/SubscriptionPlanCard.vue'
import PlanModelCatalog from '@/components/payment/PlanModelCatalog.vue'
import { planRateLabel, saleQuoteChanged } from '@/utils/billingRate'
import PaymentStatusPanel from '@/components/payment/PaymentStatusPanel.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatPaymentAmount, normalizePaymentCurrency } from '@/components/payment/currency'
import { planValiditySuffix as validitySuffixOf } from '@/components/payment/validity'
import type { PaymentMethodOption } from '@/components/payment/PaymentMethodSelector.vue'
import { buildPaymentErrorToastMessage, describePaymentScenarioError } from './paymentUx'
import { hasWechatResumeQuery, parseWechatResumeRoute, stripWechatResumeQuery } from './paymentWechatResume'
import { shopRechargeEnabled, walletPathForOrder } from '@/router/walletRedirect'
import { useShopRecharge } from '@/components/gotocc/wallet/useShopRecharge'
import ShopOrders from '@/components/gotocc/wallet/ShopOrders.vue'
import ShopLink from '@/components/gotocc/wallet/ShopLink.vue'

const i18n = useI18n()
const { t } = i18n
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const paymentStore = usePaymentStore()
const subscriptionStore = useSubscriptionStore()
const appStore = useAppStore()

const activeSubscriptions = computed(() => subscriptionStore.activeSubscriptions)

const loading = ref(true)
const submitting = ref(false)
const errorMessage = ref('')
const errorHintMessage = ref('')
const props = defineProps<{ tab: 'recharge' | 'subscription' }>()
const emit = defineEmits<{ 'update:tab': [tab: 'recharge' | 'subscription']; 'embed-shop': [embedded: boolean] }>()
// 选项卡由「充值与订阅」页决定，切换时本组件重新挂载。
const activeTab = computed(() => props.tab)
const amount = ref<number | null>(null)
const selectedMethod = ref('')
const selectedPlan = ref<SubscriptionPlan | null>(null)
const previewImage = ref('')

const paymentPhase = ref<'select' | 'paying'>('select')

interface CreateOrderOptions {
  openid?: string
  wechatResumeToken?: string
  paymentType?: string
  isResume?: boolean
  mobileQrFallbackAttempted?: boolean
}

interface WeixinJSBridgeLike {
  invoke(
    action: string,
    payload: Record<string, unknown>,
    callback: (result: Record<string, unknown>) => void,
  ): void
}

function emptyPaymentState(): PaymentRecoverySnapshot {
  return {
    orderId: 0,
    amount: 0,
    qrCode: '',
    expiresAt: '',
    paymentType: '',
    payUrl: '',
    outTradeNo: '',
    clientSecret: '',
    intentId: '',
    currency: '',
    countryCode: '',
    paymentEnv: '',
    payAmount: 0,
    orderType: '',
    paymentMode: '',
    resumeToken: '',
    alipayMobilePrecreateDeepLink: false,
    createdAt: 0,
  }
}

function getWeixinJSBridge(): WeixinJSBridgeLike | undefined {
  return (window as Window & { WeixinJSBridge?: WeixinJSBridgeLike }).WeixinJSBridge
}

function waitForWeixinJSBridge(timeoutMs = 4000): Promise<WeixinJSBridgeLike | null> {
  const existing = getWeixinJSBridge()
  if (existing) return Promise.resolve(existing)

  return new Promise((resolve) => {
    let settled = false
    const finish = (bridge: WeixinJSBridgeLike | null) => {
      if (settled) return
      settled = true
      document.removeEventListener('WeixinJSBridgeReady', handleReady)
      document.removeEventListener('onWeixinJSBridgeReady', handleReady)
      window.clearTimeout(timer)
      resolve(bridge)
    }
    const handleReady = () => finish(getWeixinJSBridge() ?? null)
    const timer = window.setTimeout(() => finish(getWeixinJSBridge() ?? null), timeoutMs)
    document.addEventListener('WeixinJSBridgeReady', handleReady, false)
    document.addEventListener('onWeixinJSBridgeReady', handleReady, false)
  })
}

async function invokeWechatJsapiPayment(payload: Record<string, unknown>): Promise<Record<string, unknown>> {
  const bridge = await waitForWeixinJSBridge()
  if (!bridge) {
    throw new Error('WECHAT_JSAPI_UNAVAILABLE')
  }
  return new Promise((resolve) => {
    bridge.invoke('getBrandWCPayRequest', payload, (result) => resolve(result || {}))
  })
}

const paymentState = ref<PaymentRecoverySnapshot>(emptyPaymentState())

function persistRecoverySnapshot(snapshot: PaymentRecoverySnapshot) {
  if (typeof window === 'undefined' || !snapshot.orderId) return
  writePaymentRecoverySnapshot(window.localStorage, snapshot, PAYMENT_RECOVERY_STORAGE_KEY)
}

function removeRecoverySnapshot() {
  if (typeof window === 'undefined') return
  clearPaymentRecoverySnapshot(window.localStorage, PAYMENT_RECOVERY_STORAGE_KEY)
}

function resetPayment() {
  paymentPhase.value = 'select'
  paymentState.value = emptyPaymentState()
  removeRecoverySnapshot()
}

async function redirectToPaymentResult(state: PaymentRecoverySnapshot): Promise<void> {
  const query: Record<string, string | undefined> = {}
  if (state.orderId > 0) {
    query.order_id = String(state.orderId)
  }
  if (state.outTradeNo) {
    query.out_trade_no = state.outTradeNo
  }
  if (state.resumeToken) {
    query.resume_token = state.resumeToken
  }
  await router.push({
    path: '/payment/result',
    query,
  })
}

function buildWechatOAuthAuthorizeUrl(
  authorizeUrl: string,
  context: { paymentType: string; orderType: OrderType; planId?: number; orderAmount: number },
): string {
  const normalizedUrl = authorizeUrl.trim()
  if (!normalizedUrl || typeof window === 'undefined') {
    return normalizedUrl
  }

  try {
    const targetUrl = new URL(normalizedUrl, window.location.origin)
    const redirectPath = targetUrl.searchParams.get('redirect') || walletPathForOrder(context.orderType)
    const redirectUrl = new URL(redirectPath, window.location.origin)
    const paymentType = normalizeVisibleMethod(context.paymentType) || context.paymentType.trim() || 'wxpay'

    redirectUrl.searchParams.set('payment_type', paymentType)
    redirectUrl.searchParams.set('order_type', context.orderType)

    if (context.planId) {
      redirectUrl.searchParams.set('plan_id', String(context.planId))
    } else {
      redirectUrl.searchParams.delete('plan_id')
    }

    if (context.orderAmount > 0) {
      redirectUrl.searchParams.set('amount', String(context.orderAmount))
    } else {
      redirectUrl.searchParams.delete('amount')
    }

    targetUrl.searchParams.set('redirect', `${redirectUrl.pathname}${redirectUrl.search}`)
    return targetUrl.toString()
  } catch {
    return normalizedUrl
  }
}

function onPaymentDone() {
  const wasSubscription = paymentState.value.orderType === 'subscription'
  resetPayment()
  cancelPlan()
  emit('update:tab', wasSubscription || checkout.value.balance_disabled ? 'subscription' : 'recharge')
  if (wasSubscription) {
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  }
}

async function onPaymentSuccess() {
  const completedPayment = { ...paymentState.value }
  removeRecoverySnapshot()
  authStore.refreshUser()
  if (paymentState.value.orderType === 'subscription') {
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  }
  await redirectToPaymentResult(completedPayment)
}

function onPaymentSettled() {
  removeRecoverySnapshot()
}

// All checkout data from single API call
const checkout = ref<CheckoutInfoResponse>({
  methods: {}, global_min: 0, global_max: 0,
  plans: [], balance_disabled: false, balance_recharge_multiplier: 1, subscription_usd_to_cny_rate: 0, recharge_fee_rate: 0, help_text: '', help_image_url: '', stripe_publishable_key: '',
  recharge_bonus_tiers: [], recharge_bonus_mode: 'bonus', recharge_bonus_notice: '',
})
// Confirmation supersedes any background request already in flight.
let saleQuoteRequest = 0
// Cancellation, including cancel/reselect of the same plan, invalidates the
// pending confirmation before its checkout response can create an order.
watch(() => selectedPlan.value?.id, () => { ++saleQuoteRequest }, { flush: 'sync' })
onScopeDispose(() => { ++saleQuoteRequest })

const renderedHelpText = computed(() => DOMPurify.sanitize(
  marked.parse(checkout.value.help_text || '', { async: false, gfm: true, breaks: false }),
))

// 订阅功能开关（public settings 的 subscription_enabled，opt-out）。关闭后购买页只保留充值：
// 不再渲染「订阅」tab，只剩单个 tab 时顶部切换器也随之隐藏。
const subscriptionEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))

const tabs = computed(() => {
  const result: { value: 'recharge' | 'subscription'; label: string }[] = []
  if (subscriptionEnabled.value) result.push({ value: 'subscription', label: t('payment.tabSubscribe') })
  if (!checkout.value.balance_disabled || shopEnabled.value) result.push({ value: 'recharge', label: t('payment.tabTopUp') })
  return result
})

// 余额充值只走支付宝或小铺。套餐购买仍按后台渠道配置结算。
const shopEnabled = computed(() => activeTab.value === 'recharge' && !adminSupportContext.value && shopRechargeEnabled(appStore.cachedPublicSettings))
const visibleMethods = computed<CheckoutInfoResponse['methods']>(() => {
  const methods = getVisibleMethods(checkout.value.methods)
  if (activeTab.value === 'subscription') return methods
  if (checkout.value.balance_disabled || !methods.alipay) return {}
  return { alipay: methods.alipay }
})
const shopSelected = computed(() => !loading.value && shopEnabled.value && (
  route.query.method === 'shop' || !visibleMethods.value.alipay || visibleMethods.value.alipay.available === false
))
const nativeShop = computed(() => shopSelected.value && appStore.cachedPublicSettings?.payment_redeem_purchase_mode === 'native')
const shop = useShopRecharge(nativeShop, amount)
watch(() => shopSelected.value && appStore.cachedPublicSettings?.payment_redeem_purchase_mode === 'iframe',
  embedded => emit('embed-shop', embedded), { immediate: true })

function selectRechargeMethod(method: string) {
  const query = { ...route.query }
  if (method === 'shop') query.method = 'shop'
  else delete query.method
  errorMessage.value = ''
  errorHintMessage.value = ''
  void router.replace({ path: route.path, query, hash: route.hash })
}

const enabledMethods = computed(() => Object.keys(visibleMethods.value))
const validAmount = computed(() => amount.value ?? 0)
// 支付宝与小铺按整笔充值金额使用同一套赠金阶梯。外部收银台无法抵扣现金折扣。
const bonusConfig = computed(() => {
  if (!shopSelected.value) return checkout.value
  if (!nativeShop.value || !shop.ready || normalizeRechargeBonusMode(shop.catalog?.recharge_bonus_mode) === 'discount') return null
  return shop.catalog
})
const rechargeBonusTiers = computed(() => normalizeRechargeBonusTiers(bonusConfig.value?.recharge_bonus_tiers))
const rechargeBonusMode = computed(() => normalizeRechargeBonusMode(bonusConfig.value?.recharge_bonus_mode))
const renderedBonusNotice = computed(() => {
  const raw = bonusConfig.value?.recharge_bonus_notice?.trim()
  if (!raw) return ''
  return DOMPurify.sanitize(marked.parse(raw, { async: false, gfm: true, breaks: true }))
})

// Check if an amount fits a method's [min, max]. 0 = no limit.
function amountFitsMethod(amt: number, methodType: string): boolean {
  if (amt <= 0) return true
  const ml = visibleMethods.value[methodType]
  if (!ml) return false
  if (ml.single_min > 0 && amt < ml.single_min) return false
  if (ml.single_max > 0 && amt > ml.single_max) return false
  return true
}

// Visible methods decide the amount range shown to users.
const globalMinAmount = computed(() => {
  const limits = Object.values(visibleMethods.value)
  if (limits.length === 0) return 0
  if (limits.some(limit => limit.single_min <= 0)) return 0
  return Math.min(...limits.map(limit => limit.single_min))
})
const globalMaxAmount = computed(() => {
  const limits = Object.values(visibleMethods.value)
  if (limits.length === 0) return 0
  if (limits.some(limit => limit.single_max <= 0)) return 0
  return Math.max(...limits.map(limit => limit.single_max))
})

// Selected method's limits (for validation and error messages)
const selectedLimit = computed(() => visibleMethods.value[selectedMethod.value])
const selectedCurrency = computed(() => nativeShop.value ? 'CNY' : normalizePaymentCurrency(selectedLimit.value?.currency))
const localeCode = computed(() => {
  const raw = i18n.locale as unknown
  if (typeof raw === 'string') return raw
  if (raw && typeof raw === 'object' && 'value' in raw) {
    return String((raw as { value?: string }).value || '')
  }
  return undefined
})

function currencyFractionDigits(currency: string): number {
  try {
    return new Intl.NumberFormat(undefined, {
      style: 'currency',
      currency,
    }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function roundPaymentAmount(value: number, currency: string): number {
  if (!Number.isFinite(value)) return 0
  const factor = 10 ** currencyFractionDigits(currency)
  return Math.round(value * factor) / factor
}

function ceilPaymentAmount(value: number, currency: string): number {
  if (!Number.isFinite(value)) return 0
  const factor = 10 ** currencyFractionDigits(currency)
  return Math.ceil(value * factor) / factor
}

function subscriptionPaymentAmountForCurrency(value: number, currency: string): number {
  return roundPaymentAmount(value, currency)
}

function formatSelectedPaymentAmount(value: number): string {
  return formatPaymentAmount(value, selectedCurrency.value, localeCode.value)
}

function formatSelectedSubscriptionPaymentAmount(value: number): string {
  return formatSelectedPaymentAmount(subscriptionPaymentAmountForCurrency(value, selectedCurrency.value))
}

// 充值优惠：阈值按输入金额命中；赠金模式按到账基数（输入金额）加赠送，折扣模式按百分比减实付。
// 与后端 quoteRechargeBonus 一致；渠道限额、手续费、实付都按折后基数（payBaseAmount）计算，提交仍发送输入金额。
const bonusQuote = computed(() => quoteRechargeBonus(rechargeBonusTiers.value, validAmount.value, {
  mode: rechargeBonusMode.value,
  currencyDigits: currencyFractionDigits(selectedCurrency.value),
}))
const payBaseAmount = computed(() => bonusQuote.value.payBase)
const discountAmount = computed(() => roundPaymentAmount(validAmount.value - payBaseAmount.value, selectedCurrency.value))
const canPayShop = computed(() => nativeShop.value && shop.ready && !!shop.plan)
const creditedAmount = computed(() => shopSelected.value && !canPayShop.value ? 0 : bonusQuote.value.credited)
const showBonusRow = computed(() => bonusQuote.value.mode !== 'discount' && bonusQuote.value.bonus > 0)

const methodOptions = computed<PaymentMethodOption[]>(() => {
  const options: PaymentMethodOption[] = []
  const alipay = visibleMethods.value.alipay
  if (alipay) options.push({ type: 'alipay', fee_rate: alipay.fee_rate ?? 0, available: alipay.available !== false })
  if (shopEnabled.value) options.push({ type: 'shop', fee_rate: 0, available: true })
  return options
})

const feeRate = computed(() => shopSelected.value ? 0 : checkout.value.recharge_fee_rate)
const feeAmount = computed(() =>
  feeRate.value > 0 && payBaseAmount.value > 0
    ? Math.ceil(((payBaseAmount.value * feeRate.value) / 100) * 100) / 100
    : 0
)
const totalAmount = computed(() =>
  feeRate.value > 0 && payBaseAmount.value > 0
    ? Math.round((payBaseAmount.value + feeAmount.value) * 100) / 100
    : payBaseAmount.value
)
const showActualPay = computed(() => feeRate.value > 0 || discountAmount.value > 0)

const amountError = computed(() => {
  if (validAmount.value <= 0) return ''
  if (shopSelected.value) return nativeShop.value && shop.ready && !shop.plan ? t('walletCenter.shop.amountError') : ''
  const ml = selectedLimit.value
  if (ml) {
    if (ml.single_min > 0 && payBaseAmount.value < ml.single_min) return t('payment.amountTooLow', { min: formatSelectedPaymentAmount(ml.single_min) })
    if (ml.single_max > 0 && payBaseAmount.value > ml.single_max) return t('payment.amountTooHigh', { max: formatSelectedPaymentAmount(ml.single_max) })
  }
  return ''
})

const canSubmit = computed(() => shopSelected.value
  ? canPayShop.value
  : validAmount.value > 0
    && amountFitsMethod(payBaseAmount.value, selectedMethod.value)
    && selectedLimit.value?.available !== false
)

const subPaymentAmount = computed(() => {
  const price = selectedPlan.value?.price ?? 0
  return subscriptionPaymentAmountForCurrency(price, selectedCurrency.value)
})

const subFeeAmount = computed(() => {
  if (feeRate.value <= 0 || subPaymentAmount.value <= 0) return 0
  return ceilPaymentAmount((subPaymentAmount.value * feeRate.value) / 100, selectedCurrency.value)
})

const subTotalAmount = computed(() => {
  if (feeRate.value <= 0 || subPaymentAmount.value <= 0) return subPaymentAmount.value
  return roundPaymentAmount(subPaymentAmount.value + subFeeAmount.value, selectedCurrency.value)
})

function subscriptionTotalAmountForCurrency(value: number, currency: string): number {
  const paymentAmount = subscriptionPaymentAmountForCurrency(value, currency)
  if (feeRate.value <= 0 || paymentAmount <= 0) return paymentAmount
  const fee = ceilPaymentAmount((paymentAmount * feeRate.value) / 100, currency)
  return roundPaymentAmount(paymentAmount + fee, currency)
}

// Subscription-specific: method options based on gateway pay amount
const subMethodOptions = computed<PaymentMethodOption[]>(() => {
  const price = selectedPlan.value?.price ?? 0
  return enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    const currency = normalizePaymentCurrency(ml?.currency)
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false && amountFitsMethod(subscriptionTotalAmountForCurrency(price, currency), type),
    }
  })
})

const canSubmitSubscription = computed(() =>
  selectedPlan.value !== null
    && amountFitsMethod(subTotalAmount.value, selectedMethod.value)
    && selectedLimit.value?.available !== false
)

// Auto-switch to first available method when current selection can't handle the amount
watch(() => [payBaseAmount.value, selectedMethod.value] as const, ([amt, method]) => {
  if (amt <= 0 || amountFitsMethod(amt, method)) return
  const available = enabledMethods.value.find((m) => amountFitsMethod(amt, m))
  if (available) selectedMethod.value = available
})

// Subscription confirm: platform accent colors (clean card, no gradient)
const planBadgeClass = computed(() => platformBadgeClass(selectedPlan.value?.group_platform || ''))
const planTextClass = computed(() => platformTextClass(selectedPlan.value?.group_platform || ''))

// Renewal modal state
const showRenewalModal = ref(false)
const renewGroupId = ref<number | null>(null)
const renewalPlans = computed(() => {
  if (renewGroupId.value == null) return []
  return checkout.value.plans.filter(p => p.group_id === renewGroupId.value)
})

const planValiditySuffix = computed(() => {
  if (!selectedPlan.value) return ''
  return validitySuffixOf(selectedPlan.value, t)
})

function planHasPeakRate(plan: SubscriptionPlan): boolean {
  return hasPeakRate(plan)
}

function planPeakRateLabel(plan: SubscriptionPlan): string {
  return formatPeakRateWindow(plan, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

function selectPlan(plan: SubscriptionPlan) {
  selectedPlan.value = plan
  errorMessage.value = ''
}

function selectPlanFromModal(plan: SubscriptionPlan) {
  showRenewalModal.value = false
  renewGroupId.value = null
  selectedPlan.value = plan
  errorMessage.value = ''
}

function closeRenewalModal() {
  showRenewalModal.value = false
  renewGroupId.value = null
  clearRenewalQuery()
}

// 续费由地址里的 ?group= 打开；取消或付完后去掉它，再点同一个分组的「立即续费」才会重新打开。
function clearRenewalQuery() {
  const { group: _group, ...query } = route.query
  void router.replace({ path: route.path, query, hash: route.hash })
}

function cancelPlan() {
  selectedPlan.value = null
  clearRenewalQuery()
}

async function handleSubmitRecharge() {
  if (!canSubmit.value || submitting.value) return
  if (nativeShop.value) return shop.pay()
  await createOrder(validAmount.value, 'balance')
}

async function confirmSubscribe() {
  if (!selectedPlan.value || submitting.value) return
  const previous = selectedPlan.value
  const previousPayAmount = subTotalAmount.value
  const previousCurrency = selectedCurrency.value
  submitting.value = true
  errorMessage.value = ''
  const request = ++saleQuoteRequest
  try {
    const response = await paymentAPI.getCheckoutInfo()
    if (request !== saleQuoteRequest || selectedPlan.value?.id !== previous.id) return
    const current = response.data.plans.find(plan => plan.id === previous.id)
    checkout.value = response.data
    if (!current) {
      selectedPlan.value = null
      errorMessage.value = t('billingRates.unavailablePlan')
      return
    }
    selectedPlan.value = current
    if (saleQuoteChanged(previous, current) || previousPayAmount !== subTotalAmount.value || previousCurrency !== selectedCurrency.value || !canSubmitSubscription.value) {
      errorMessage.value = t('billingRates.changed')
      return
    }
  } catch {
    if (request === saleQuoteRequest) errorMessage.value = t('billingRates.refreshFailed')
    return
  } finally {
    submitting.value = false
  }
  await createOrder(selectedPlan.value!.price, 'subscription', selectedPlan.value!.id)
}

async function createOrder(orderAmount: number, orderType: OrderType, planId?: number, options: CreateOrderOptions = {}) {
  submitting.value = true
  errorMessage.value = ''
  errorHintMessage.value = ''
  const requestType = normalizeVisibleMethod(options.paymentType || selectedMethod.value) || options.paymentType || selectedMethod.value
  try {
    const payload = buildCreateOrderPayload({
      amount: orderAmount,
      paymentType: requestType,
      orderType,
      planId,
      origin: typeof window !== 'undefined' ? window.location.origin : '',
      isMobile: isMobileDevice(),
      isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
      forceQRCode: !!(checkout.value.alipay_force_qrcode && normalizeVisibleMethod(requestType) === 'alipay'),
      mobilePrecreateDeepLink: checkout.value.alipay_mobile_precreate_deep_link === true,
    })
    if (options.openid) {
      payload.openid = options.openid
    }
    if (options.wechatResumeToken) {
      payload.wechat_resume_token = options.wechatResumeToken
    }
    if (orderType === 'subscription' && selectedPlan.value && selectedPlan.value.id === planId && selectedPlan.value.model_catalog) {
      payload.expected_billing_policy_version = selectedPlan.value.model_catalog.policy_version
    }

    const result = await paymentStore.createOrder(payload) as CreateOrderResult & { resume_token?: string }
    const openWindow = (url: string) => {
      const win = window.open(url, 'paymentPopup', getPaymentPopupFeatures())
      if (!win || win.closed) {
        window.location.href = url
      }
    }
    const visibleMethod = normalizeVisibleMethod(requestType) || requestType
    // When user clicks the dedicated Stripe button, leave method blank so the
    // landing page renders Stripe's full Payment Element (card/link/alipay/wxpay).
    const stripeMethod = visibleMethod === 'stripe'
      ? ''
      : visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const stripeRouteUrl = result.client_secret && visibleMethod !== 'airwallex'
      ? router.resolve({
        path: '/payment/stripe',
        query: {
          order_id: String(result.order_id),
          method: stripeMethod || undefined,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const airwallexRouteUrl = result.client_secret && result.intent_id
      ? router.resolve({
        path: '/payment/airwallex',
        query: {
          order_id: String(result.order_id),
          out_trade_no: result.out_trade_no || undefined,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const decision = decidePaymentLaunch(result, {
      visibleMethod,
      orderType,
      isMobile: isMobileDevice(),
      isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
      forceQRCode: !!(checkout.value.alipay_force_qrcode && visibleMethod === 'alipay'),
      mobilePrecreateDeepLink: checkout.value.alipay_mobile_precreate_deep_link === true,
      stripePopupUrl: stripeRouteUrl,
      stripeRouteUrl,
      airwallexRouteUrl,
    })

    if (decision.kind === 'wechat_oauth' && decision.oauth?.authorize_url) {
      window.location.href = buildWechatOAuthAuthorizeUrl(decision.oauth.authorize_url, {
        paymentType: visibleMethod,
        orderType,
        planId,
        orderAmount,
      })
      return
    }

    if (decision.kind === 'unhandled') {
      applyScenarioError({ reason: 'UNHANDLED_PAYMENT_SCENARIO' }, visibleMethod)
      return
    }

    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)

    if (decision.kind === 'stripe_popup') {
      openWindow(decision.paymentState.payUrl)
      return
    }
    if (decision.kind === 'stripe_route') {
      window.location.href = decision.paymentState.payUrl
      return
    }
    if (decision.kind === 'airwallex_route') {
      window.location.href = decision.paymentState.payUrl
      return
    }
    if (decision.kind === 'wechat_jsapi' && decision.jsapi) {
      try {
        const jsapiResult = await invokeWechatJsapiPayment(decision.jsapi as Record<string, unknown>)
        const errMsg = String(jsapiResult.err_msg || '').toLowerCase()
        if (errMsg.includes('cancel')) {
          appStore.showInfo(t('payment.qr.cancelled'))
          resetPayment()
        } else if (errMsg && !errMsg.includes('ok')) {
          resetPayment()
          const fallbackApplied = await attemptMobileQrFallback(
            { reason: 'WECHAT_JSAPI_FAILED', message: errMsg },
            {
              orderAmount,
              orderType,
              planId,
              paymentType: visibleMethod,
              attempted: options.mobileQrFallbackAttempted === true,
            },
          )
          if (!fallbackApplied) {
            applyScenarioError({ reason: 'WECHAT_JSAPI_FAILED', message: errMsg }, visibleMethod)
          }
        } else {
          const resultState = { ...decision.paymentState }
          resetPayment()
          await redirectToPaymentResult(resultState)
        }
      } catch (err: unknown) {
        resetPayment()
        const fallbackApplied = await attemptMobileQrFallback(err, {
          orderAmount,
          orderType,
          planId,
          paymentType: visibleMethod,
          attempted: options.mobileQrFallbackAttempted === true,
        })
        if (!fallbackApplied) {
          throw err
        }
      }
      return
    }
    if (decision.kind === 'redirect_waiting' && decision.paymentState.payUrl) {
      if (isMobileDevice()) {
        window.location.href = decision.paymentState.payUrl
        return
      }
      openWindow(decision.paymentState.payUrl)
    }
  } catch (err: unknown) {
    const apiErr = err as Record<string, unknown>
    if (apiErr.reason === 'BILLING_POLICY_CHANGED') {
      errorMessage.value = t('billingRates.changed')
      errorHintMessage.value = ''
    } else if (apiErr.reason === 'TOO_MANY_PENDING') {
      const metadata = apiErr.metadata as Record<string, unknown> | undefined
      errorMessage.value = t('payment.errors.tooManyPending', { max: metadata?.max || '' })
      errorHintMessage.value = ''
    } else if (apiErr.reason === 'CANCEL_RATE_LIMITED') {
      errorMessage.value = t('payment.errors.cancelRateLimited')
      errorHintMessage.value = ''
    } else if (await attemptMobileQrFallback(err, {
      orderAmount,
      orderType,
      planId,
      paymentType: requestType,
      attempted: options.mobileQrFallbackAttempted === true,
    })) {
      return
    } else {
      const handled = applyScenarioError(
        err,
        normalizeVisibleMethod(options.paymentType || selectedMethod.value) || selectedMethod.value,
      )
      if (!handled) {
        errorMessage.value = extractI18nErrorMessage(err, t, 'payment.errors', extractApiErrorMessage(err, t('payment.result.failed')))
        errorHintMessage.value = ''
      }
      if (handled) {
        return
      }
    }
    appStore.showError(buildPaymentErrorToastMessage(errorMessage.value, errorHintMessage.value))
  } finally {
    submitting.value = false
  }
}

interface MobileQrFallbackContext {
  orderAmount: number
  orderType: OrderType
  planId?: number
  paymentType: string
  attempted: boolean
}

function shouldFallbackToDesktopQr(err: unknown, paymentMethod: string, attempted: boolean): boolean {
  if (attempted || !isMobileDevice()) {
    return false
  }

  const normalizedMethod = normalizeVisibleMethod(paymentMethod) || paymentMethod
  const reason = typeof err === 'object' && err && 'reason' in err && typeof err.reason === 'string'
    ? err.reason
    : ''
  const message = err instanceof Error
    ? err.message
    : (typeof err === 'object' && err && 'message' in err && typeof err.message === 'string'
      ? err.message
      : '')
  const normalizedMessage = message.toLowerCase()

  if (normalizedMethod === 'wxpay') {
    return reason === 'WECHAT_H5_NOT_AUTHORIZED'
      || reason === 'WECHAT_PAYMENT_MP_NOT_CONFIGURED'
      || reason === 'WECHAT_JSAPI_FAILED'
      || reason === 'PAYMENT_GATEWAY_ERROR'
      || reason === 'UNHANDLED_PAYMENT_SCENARIO'
      || normalizedMessage.includes('weixinjsbridge is unavailable')
      || normalizedMessage.includes('wechat_jsapi_unavailable')
  }

  if (normalizedMethod === 'alipay') {
    return reason === 'PAYMENT_GATEWAY_ERROR' || reason === 'UNHANDLED_PAYMENT_SCENARIO'
  }

  return false
}

async function attemptMobileQrFallback(err: unknown, context: MobileQrFallbackContext): Promise<boolean> {
  if (!shouldFallbackToDesktopQr(err, context.paymentType, context.attempted)) {
    return false
  }

  try {
    const visibleMethod = normalizeVisibleMethod(context.paymentType) || context.paymentType
    const payload = buildCreateOrderPayload({
      amount: context.orderAmount,
      paymentType: visibleMethod,
      orderType: context.orderType,
      planId: context.planId,
      origin: typeof window !== 'undefined' ? window.location.origin : '',
      isMobile: false,
      isWechatBrowser: false,
    })
    if (context.orderType === 'subscription' && selectedPlan.value && selectedPlan.value.id === context.planId && selectedPlan.value.model_catalog) {
      payload.expected_billing_policy_version = selectedPlan.value.model_catalog.policy_version
    }
    const result = await paymentStore.createOrder(payload) as CreateOrderResult & { resume_token?: string }
    const stripeMethod = visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const stripeRouteUrl = result.client_secret
      ? router.resolve({
        path: '/payment/stripe',
        query: {
          order_id: String(result.order_id),
          method: stripeMethod,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const decision = decidePaymentLaunch(result, {
      visibleMethod,
      orderType: context.orderType,
      isMobile: false,
      isWechatBrowser: false,
      stripePopupUrl: stripeRouteUrl,
      stripeRouteUrl,
    })

    if (decision.kind !== 'qr_waiting' || !decision.paymentState.qrCode) {
      return false
    }

    errorMessage.value = ''
    errorHintMessage.value = ''
    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)
    appStore.showWarning(t('payment.errors.mobilePaymentFallbackToQr'))
    return true
  } catch {
    return false
  }
}

function applyScenarioError(err: unknown, paymentMethod: string): boolean {
  const descriptor = describePaymentScenarioError(err, {
    paymentMethod,
    isMobile: isMobileDevice(),
    isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
  })
  if (!descriptor) {
    errorMessage.value = ''
    errorHintMessage.value = ''
    return false
  }
  errorMessage.value = t(descriptor.messageKey)
  errorHintMessage.value = descriptor.hintKey ? t(descriptor.hintKey) : ''
  appStore.showError(buildPaymentErrorToastMessage(errorMessage.value, errorHintMessage.value))
  return true
}

async function resumeWechatPaymentFromQuery() {
  const resume = parseWechatResumeRoute(route.query, checkout.value.plans, validAmount.value)
  if (!resume || resume.orderType !== 'subscription' || activeTab.value !== 'subscription') {
    if (hasWechatResumeQuery(route.query)) await router.replace({ path: route.path, query: stripWechatResumeQuery(route.query) })
    return
  }

  selectedMethod.value = resume.paymentType
  if (resume.planId) {
    selectedPlan.value = checkout.value.plans.find(plan => plan.id === resume.planId) ?? null
  }

  await router.replace({ path: route.path, query: stripWechatResumeQuery(route.query) })

  if (resume.wechatResumeToken) {
    await createOrder(0, resume.orderType, resume.planId, {
      wechatResumeToken: resume.wechatResumeToken,
      paymentType: resume.paymentType,
      isResume: true,
    })
    return
  }

  if (resume.orderAmount > 0 && resume.openid) {
    await createOrder(resume.orderAmount, resume.orderType, resume.planId, {
      openid: resume.openid,
      paymentType: resume.paymentType,
      isResume: true,
    })
  }
}

let checkoutRequest = 0
useQuoteRefresh(async () => {
  if (activeTab.value !== 'subscription' || loading.value || paymentPhase.value !== 'select' || submitting.value) return
  const request = ++saleQuoteRequest
  const response = await paymentAPI.getCheckoutInfo()
  if (request !== saleQuoteRequest || paymentPhase.value !== 'select' || submitting.value) return
  checkout.value.plans = response.data.plans
  if (selectedPlan.value) {
    const updated = response.data.plans.find(plan => plan.id === selectedPlan.value!.id)
    if (!updated) {
      selectedPlan.value = null
      errorMessage.value = t('billingRates.unavailablePlan')
    } else if (saleQuoteChanged(selectedPlan.value, updated)) {
      selectedPlan.value = updated
      errorMessage.value = t('billingRates.changed')
    } else {
      selectedPlan.value = updated
    }
  }
})
let translatedGroupNames: Map<number, SubscriptionPlan['group_name']> | null = null
function applyTranslatedGroupNames() {
  if (!translatedGroupNames) return
  for (const plan of checkout.value.plans) {
    if (translatedGroupNames.has(plan.id)) plan.group_name = translatedGroupNames.get(plan.id)!
  }
  if (selectedPlan.value && translatedGroupNames.has(selectedPlan.value.id)) {
    selectedPlan.value.group_name = translatedGroupNames.get(selectedPlan.value.id)!
  }
}
useLocaleRefresh(async () => {
  if (activeTab.value !== 'subscription') return
  const request = ++checkoutRequest
  const res = await paymentAPI.getCheckoutInfo()
  if (request !== checkoutRequest) return
  // Only refresh translated display text. Preserve selected prices, payment
  // methods, recovery state and any recharge/confirmation draft.
  translatedGroupNames = new Map(res.data.plans.map(plan => [plan.id, plan.group_name]))
  applyTranslatedGroupNames()
})
onMounted(async () => {
  try {
    if (activeTab.value === 'recharge' && (!resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.payment) || appStore.cachedPublicSettings?.payment_balance_disabled)) return
    const res = await paymentAPI.getCheckoutInfo()
    checkout.value = res.data
    applyTranslatedGroupNames()
    if (enabledMethods.value.length) {
      const order: readonly string[] = METHOD_ORDER
      const sorted = [...enabledMethods.value].sort((a, b) => {
        const ai = order.indexOf(a)
        const bi = order.indexOf(b)
        return (ai === -1 ? 999 : ai) - (bi === -1 ? 999 : bi)
      })
      selectedMethod.value = sorted[0]
    }
    if (typeof window !== 'undefined' && !adminSupportContext.value) {
      if (hasWechatResumeQuery(route.query)) {
        removeRecoverySnapshot()
      }
      const routeResumeToken = typeof route.query.resume_token === 'string'
        ? route.query.resume_token
        : typeof route.query.wechat_resume_token === 'string'
          ? route.query.wechat_resume_token
          : undefined
      const restored = readPaymentRecoverySnapshot(
        window.localStorage.getItem(PAYMENT_RECOVERY_STORAGE_KEY),
        { resumeToken: routeResumeToken },
      )
      if (restored && (activeTab.value === 'subscription'
        ? restored.orderType === 'subscription'
        : restored.orderType !== 'subscription' && normalizeVisibleMethod(restored.paymentType) === 'alipay' && route.query.method !== 'shop')) {
        paymentState.value = restored
        paymentPhase.value = 'paying'
        const restoredMethod = normalizeVisibleMethod(restored.paymentType)
          || (visibleMethods.value[restored.paymentType] ? restored.paymentType : '')
        if (restoredMethod) {
          selectedMethod.value = restoredMethod
        }
      } else if (!restored) {
        removeRecoverySnapshot()
      }
    }
    if (!adminSupportContext.value) await resumeWechatPaymentFromQuery()
    // 只开订阅、关了余额充值的站点，充值选项卡转到订阅。
    if (activeTab.value === 'recharge' && checkout.value.balance_disabled && !shopEnabled.value && subscriptionEnabled.value) {
      emit('update:tab', 'subscription')
    }
    openRenewal()
  } catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
  finally { loading.value = false }
  // Fetch active subscriptions (uses cache, non-blocking); skipped when the subscription feature is off
  if (subscriptionEnabled.value) {
    subscriptionStore.fetchActiveSubscriptions().catch(() => {})
  }
})

// 续费：订阅选项卡带 ?group= 时，直接选中该分组的套餐（多个时弹出选择）。「我的订阅」里点续费只改查询参数，这里跟着打开。
function openRenewal() {
  if (activeTab.value !== 'subscription' || !route.query.group) return
  const groupId = Number(route.query.group)
  const groupPlans = checkout.value.plans.filter(p => p.group_id === groupId)
  if (groupPlans.length === 1) {
    selectedPlan.value = groupPlans[0]
  } else if (groupPlans.length > 1) {
    renewGroupId.value = groupId
    showRenewalModal.value = true
  }
}
watch(() => route.query.group, () => { if (!loading.value) openRenewal() })
</script>

<style scoped>
.payment-activity { border-radius: var(--surface-radius); }
.shop-message { display: flex; flex-direction: column; gap: 12px; align-items: center; justify-content: center; min-height: 11rem; color: var(--surface-muted); }
.shop-promise { margin-top: 16px; font-size: 13px; text-align: center; color: var(--surface-muted); }
.recharge-pay-row.link-only { margin-top: 0; grid-template-columns: minmax(0, 1fr); max-width: 36rem; }

/* 限时活动：台面最上面一条红底金字的喜庆横幅，右端撒几粒金点；内容是后台配置的 Markdown。
   颜色放在变量里、在渐变中引用，跟键帽一样不随卡片透明度变淡。 */
.recharge-notice {
  --notice-red: #d42a1e;
  --notice-red-mid: #ec4127;
  --notice-orange: #ff7537;
  --notice-gold: #ffd36b;
  --notice-gold-soft: #ffe7a6;
  --notice-spark: #ffffff;
  margin-bottom: 16px;
  padding: 12px 64px 12px 20px;
  border-radius: calc(var(--surface-radius-card) * 1.5);
  background:
    radial-gradient(circle at calc(100% - 44px) 32%, var(--notice-gold) 0 2.5px, transparent 3.5px),
    radial-gradient(circle at calc(100% - 26px) 66%, var(--notice-gold-soft) 0 2px, transparent 3px),
    radial-gradient(circle at calc(100% - 16px) 28%, var(--notice-spark) 0 1.5px, transparent 2.5px),
    radial-gradient(circle at calc(100% - 58px) 74%, var(--notice-spark) 0 1.5px, transparent 2.5px),
    linear-gradient(100deg, var(--notice-red) 0%, var(--notice-red-mid) 55%, var(--notice-orange) 100%);
  color: #fff6e3;
  font-size: 15px;
  font-weight: 700;
  box-shadow: 0 0 0 1.5px rgb(255 211 107 / 75%), inset 0 1px 0 rgb(255 255 255 / 30%), 0 10px 20px -12px rgb(200 40 20 / 75%);
}
.recharge-notice :deep(strong) { color: #ffe08a; }

/* 明细：虚线隔开的一行读数 */
.recharge-ledger {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  margin-top: 24px;
  padding-top: 16px;
  border-top: 2px dashed rgb(150 128 98 / 24%);
}
.dark .recharge-ledger { border-top-color: rgb(255 255 255 / 10%); }
.recharge-ledger-item { display: flex; align-items: baseline; gap: 10px; padding: 2px 22px; font-size: 14px; color: var(--surface-muted); }
.recharge-ledger-item + .recharge-ledger-item { border-left: 1px solid rgb(150 128 98 / 28%); }
.recharge-ledger-item strong { font-size: 17px; font-weight: 800; color: var(--surface-text); font-variant-numeric: tabular-nums; }

@media (min-width: 960px) and (max-height: 920px) {
  .recharge-notice { padding-block: 7px; margin-bottom: 12px; }
  .recharge-ledger { margin-top: 14px; padding-top: 8px; }
  .shop-promise { margin-top: 9px; }
}
@container recharge-stage (max-width: 760px) {
  .recharge-ledger-item { padding: 2px 12px; }
  .recharge-ledger-item + .recharge-ledger-item { border-left: 0; }
  .recharge-notice { padding: 10px 40px 10px 14px; font-size: 14px; }
}
</style>

<template>
  <AppLayout appearance="user" :workspace="!embeddedShop">
    <div class="workspace-page wallet-page">
      <!-- 顶部：可用余额和选项卡。选项卡记在地址栏 ?tab=，刷新、分享、支付回跳都回到同一处。 -->
      <section class="card workspace-fixed wallet-hero">
        <div class="wallet-hero-main">
          <div class="wallet-balance" :data-tip="balanceTip">
            <span class="wallet-balance-label">{{ t('walletCenter.balance') }}</span>
            <strong class="wallet-balance-value gc-num">
              <span aria-hidden="true">{{ money(animatedBalance) }}</span>
              <span class="sr-only">{{ money(available) }}</span>
            </strong>
            <span v-if="frozen > 0" class="wallet-balance-frozen" :data-tip="t('walletCenter.tips.frozen', { amount: exactCredit(frozen) })">
              {{ t('walletCenter.frozen', { amount: money(frozen) }) }}
            </span>
          </div>
          <p class="wallet-hero-lead">{{ paymentEnabled ? t('walletCenter.leadPayment') : t('walletCenter.leadRedeem') }}</p>
        </div>
        <WorkspaceTabs v-model="tab" embedded class="wallet-tabs" :tabs="tabs" :label="t('nav.wallet')" />
      </section>

      <div :key="tab" class="workspace-body wallet-body gc-reveal">
        <WalletShopTab v-if="tab === 'shop'" />
        <PaymentView v-else-if="tab === 'recharge'" tab="recharge" @update:tab="tab = $event" />
        <PaymentView v-else-if="tab === 'subscription' && paymentEnabled" tab="subscription" @update:tab="tab = $event">
          <template #lead><SubscriptionsView /></template>
        </PaymentView>
        <div v-else-if="tab === 'subscription'" class="workspace-scroll wallet-scroll"><SubscriptionsView /></div>
        <UserOrdersView v-else-if="tab === 'orders'" />
        <div v-else class="workspace-scroll wallet-scroll"><RedeemView /></div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import '@/styles/wallet.css'
import { computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import WorkspaceTabs from '@/components/common/WorkspaceTabs.vue'
import PaymentView from './PaymentView.vue'
import SubscriptionsView from './SubscriptionsView.vue'
import UserOrdersView from './UserOrdersView.vue'
import RedeemView from './RedeemView.vue'
import WalletShopTab from '@/components/gotocc/wallet/WalletShopTab.vue'
import { useUserView } from '@/composables/useUserView'
import { useCountUp } from '@/components/gotocc/dashboard/useCountUp'
import { COUNT_UP_MS } from '@/components/gotocc/dashboard/motion'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { exactCredit } from '@/utils/consoleTips'
import { withCreditUnit } from '@/utils/credits'
import { defaultWalletTab, walletTabs, type WalletTab } from '@/router/walletRedirect'
import { useAppStore } from '@/stores/app'

// 充值与订阅：小铺充值（后台「兑换码购买」）和原「充值/订阅」「我的订阅」「我的订单」「兑换」合成一个入口。
// 有哪些选项卡和默认选项卡见 router/walletRedirect.ts：小铺充值要开着兑换码购买且填了地址，排第一；充值要开着在线支付且没关余额充值；
// 订单要开着在线支付；订阅要开着订阅功能，其中可购买的套餐也要开着在线支付；兑换始终有。
// 默认是排第一的小铺充值；没有小铺时是充值，没有充值时开着支付进订阅、关着进兑换。
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const view = useUserView()
const appStore = useAppStore()

const paymentEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.payment))

const tabs = computed(() => walletTabs(appStore.cachedPublicSettings).map(value => ({ value, label: t(`walletCenter.tabs.${value}`), tip: t(`walletCenter.tips.${value}`) })))

// 换选项卡时只留 tab，支付回跳、续费分组这类一次性参数不跟到别的选项卡。
const tab = computed<WalletTab>({
  get: () => tabs.value.find(item => item.value === route.query.tab)?.value ?? defaultWalletTab(appStore.cachedPublicSettings),
  set: value => { void router.replace({ path: route.path, query: { tab: value } }) },
})

// 内嵌小铺使用主内容区滚动，余额和选项卡随店铺一起上移。
const embeddedShop = computed(() => tab.value === 'shop' && appStore.cachedPublicSettings?.payment_redeem_purchase_mode === 'iframe')

// 地址栏始终带着当前选项卡：侧栏「充值与订阅」的子项按 ?tab= 高亮，不带 tab 或 tab 不存在时补成实际显示的那个。
// 公开设置到了才补，免得按没加载完的设置落到别的选项卡。
// 只在本页的地址上补：离开本页时路由已经换成别的页面，不动它。
const walletPath = route.path
watch(() => appStore.publicSettingsLoaded && route.path === walletPath && route.query.tab !== tab.value, (stale) => {
  if (stale) void router.replace({ path: walletPath, query: { ...route.query, tab: tab.value }, hash: route.hash })
}, { immediate: true })

const available = computed(() => Number(view.user?.balance ?? 0))
const frozen = computed(() => Number(view.user?.frozen_balance ?? 0))
const animatedBalance = useCountUp(available, COUNT_UP_MS)
const money = (value: number) => withCreditUnit(value.toFixed(2))
const balanceTip = computed(() => t('consoleTips.header.balance', {
  available: exactCredit(available.value),
  frozen: exactCredit(frozen.value),
  total: exactCredit(available.value + frozen.value),
}))

onMounted(() => { void view.refreshUser() })
</script>

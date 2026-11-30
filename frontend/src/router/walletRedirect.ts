import type { RouteLocation, RouteLocationRaw } from 'vue-router'
import type { PublicSettings } from '@/types'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'

export type WalletTab = 'shop' | 'recharge' | 'subscription' | 'orders' | 'redeem'

/**
 * 原充值/订阅、我的订阅、我的订单、兑换四页并入 /wallet 后的重定向：查询参数和锚点原样带上。
 * 旧 /purchase 带 tab=subscription，或是订阅订单的支付回跳（order_type=subscription、plan_id）进订阅选项卡，其余进充值。
 */
export function walletRedirect(to: RouteLocation, from: 'purchase' | Exclude<WalletTab, 'recharge'>): RouteLocationRaw {
  const subscription = to.query.tab === 'subscription' || to.query.order_type === 'subscription' || Boolean(to.query.plan_id)
  const tab: WalletTab = from === 'purchase' ? (subscription ? 'subscription' : 'recharge') : from
  return { path: '/wallet', query: { ...to.query, tab }, hash: to.hash }
}

type WalletSettings = Partial<PublicSettings> | null | undefined

/**
 * 「充值与订阅」有哪些选项卡：小铺充值排第一，要开着「兑换码购买」且填了地址（与在线支付无关）；
 * 充值要开着在线支付且没关余额充值；订阅要开着订阅功能；订单要开着在线支付；兑换始终有。
 */
export function walletTabs(settings: WalletSettings): WalletTab[] {
  const payment = resolveFeatureFlag(settings, FeatureFlags.payment)
  const subscription = resolveFeatureFlag(settings, FeatureFlags.subscription)
  return [
    ...(settings?.payment_redeem_purchase_enabled === true && settings.payment_redeem_purchase_url ? ['shop' as const] : []),
    ...(payment && settings?.payment_balance_disabled !== true ? ['recharge' as const] : []),
    ...(subscription ? ['subscription' as const] : []),
    ...(payment ? ['orders' as const] : []),
    'redeem',
  ]
}

/** 默认选项卡，也是各处「去充值」的去处：有小铺充值就是小铺；否则能充值就是充值；开着支付但关了余额充值时是订阅；没开支付是兑换。 */
export function defaultWalletTab(settings: WalletSettings): WalletTab {
  const tabs = walletTabs(settings)
  if (tabs.includes('shop')) return 'shop'
  if (tabs.includes('recharge')) return 'recharge'
  return resolveFeatureFlag(settings, FeatureFlags.payment) && tabs.includes('subscription') ? 'subscription' : 'redeem'
}

export function rechargePath(settings: WalletSettings): string {
  return `/wallet?tab=${defaultWalletTab(settings)}`
}

/** 支付回跳的默认去处：订阅订单回订阅选项卡，其余回充值选项卡。 */
export function walletPathForOrder(orderType: string): string {
  return `/wallet?tab=${orderType === 'subscription' ? 'subscription' : 'recharge'}`
}

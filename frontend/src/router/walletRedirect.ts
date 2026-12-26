import type { RouteLocation, RouteLocationRaw } from 'vue-router'
import type { PublicSettings } from '@/types'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'

export type WalletTab = 'recharge' | 'subscription' | 'invoices' | 'redeem'

/**
 * 原充值/订阅、我的订阅、我的订单/发票中心、兑换四页并入 /wallet 后的重定向：查询参数和锚点原样带上。
 * 旧 /purchase 带 tab=subscription，或是订阅订单的支付回跳（order_type=subscription、plan_id）进订阅选项卡，其余进充值。
 * 旧 /orders 与 ?tab=orders 自动落到发票中心。
 */
export function walletRedirect(to: RouteLocation, from: 'purchase' | 'orders' | Exclude<WalletTab, 'recharge'>): RouteLocationRaw {
  const subscription = to.query.tab === 'subscription' || to.query.order_type === 'subscription' || Boolean(to.query.plan_id)
  const target: WalletTab = from === 'orders' ? 'invoices' : (from === 'purchase' ? (subscription ? 'subscription' : 'recharge') : from)
  return { path: '/wallet', query: { ...to.query, tab: target }, hash: to.hash }
}

type WalletSettings = Partial<PublicSettings> | null | undefined

export function shopRechargeEnabled(settings: WalletSettings): boolean {
  return settings?.payment_redeem_purchase_enabled === true && Boolean(settings.payment_redeem_purchase_url)
}

/** 小铺和在线充值共用一个入口，开关各自独立；发票中心取代原「我的订单」。 */
export function walletTabs(settings: WalletSettings): WalletTab[] {
  const payment = resolveFeatureFlag(settings, FeatureFlags.payment)
  const subscription = resolveFeatureFlag(settings, FeatureFlags.subscription)
  const shop = shopRechargeEnabled(settings)
  return [
    ...((payment && settings?.payment_balance_disabled !== true) || shop ? ['recharge' as const] : []),
    ...(subscription ? ['subscription' as const] : []),
    ...(payment || shop ? ['invoices' as const] : []),
    'redeem',
  ]
}

export function defaultWalletTab(settings: WalletSettings): WalletTab {
  const tabs = walletTabs(settings)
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

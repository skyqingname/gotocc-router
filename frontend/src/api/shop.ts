/** 小铺自动充值（GoToCC）：站内选金额，后端代下单，付款后自动取码入账。金额是数字，时间是 RFC3339。 */
import type { RechargeBonusConfig } from '@/types/payment'
import { apiClient } from './client'

export interface ShopProduct {
  key: string
  name: string
  price: number
  min_quantity: number
  /** 这次最多能买几张，0 即缺货。 */
  max_quantity: number
}

/** pending 待付款 · paid 已付款入账中 · completed 已到账 · manual 有卡密要手动兑换 · expired 超时未付 */
export type ShopOrderStatus = 'pending' | 'paid' | 'completed' | 'manual' | 'expired'

export interface ShopOrder {
  trade_no: string
  product_name: string
  quantity: number
  amount: number
  status: ShopOrderStatus
  /** 已入账合计，包含成功发放的赠金。 */
  credited_amount: number
  bonus_amount: number
  pay_url: string
  qr_code: string
  cards: string[]
  created_at: string
  completed_at: string | null
}

export interface ShopRecharge extends RechargeBonusConfig {
  products: ShopProduct[]
  /** 本人最近几单，新到旧。 */
  orders: ShopOrder[]
}

export async function getRecharge(): Promise<ShopRecharge> {
  const { data } = await apiClient.get<ShopRecharge>('/shop/recharge')
  return data
}

export async function createOrder(productKey: string, quantity: number): Promise<ShopOrder> {
  const { data } = await apiClient.post<ShopOrder>('/shop/orders', { product_key: productKey, quantity })
  return data
}

export async function getOrder(tradeNo: string): Promise<ShopOrder> {
  const { data } = await apiClient.get<ShopOrder>(`/shop/orders/${encodeURIComponent(tradeNo)}`)
  return data
}

export const shopAPI = { getRecharge, createOrder, getOrder }

export default shopAPI

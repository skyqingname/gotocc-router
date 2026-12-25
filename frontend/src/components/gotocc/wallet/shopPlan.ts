import type { ShopProduct } from '@/api/shop'

// 小铺按张卖固定面额，一单只能买一种。用户只填金额，这里挑出单价最大、张数最少的买法；凑不出来返回 null。
export interface ShopPlan {
  product: ShopProduct
  quantity: number
}

const cents = (amount: number) => Math.round(amount * 100)

export const buyable = (product: ShopProduct) => product.max_quantity > 0

export function planFor(products: ShopProduct[], amount: number): ShopPlan | null {
  const plans = products
    .filter(product => buyable(product) && cents(amount) % cents(product.price) === 0)
    .map(product => ({ product, quantity: cents(amount) / cents(product.price) }))
    .filter(({ product, quantity }) => quantity >= product.min_quantity && quantity <= product.max_quantity)
  return plans.sort((a, b) => a.quantity - b.quantity)[0] ?? null
}

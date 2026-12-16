// 充值页的金额键：每档金额和键上金额下面那行推荐语（文案在 payment.amountHints.<hint>）。
export interface RechargeAmount {
  amount: number
  hint: string
}

export const RECHARGE_AMOUNTS: RechargeAmount[] = [
  { amount: 10, hint: 'try' },
  { amount: 20, hint: 'light' },
  { amount: 50, hint: 'daily' },
  { amount: 100, hint: 'developer' },
  { amount: 200, hint: 'heavy' },
  { amount: 500, hint: 'team' },
]

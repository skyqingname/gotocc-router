/** 控制台彩蛋：小家伙这次能不能出现，以及点中后领取。金额是余额单位。 */
import { apiClient } from './client'

export interface EasterEggStatus {
  /** 不是站长客户、今天全站还有名额、这个人今天还没领过。 */
  available: boolean
}

export interface EasterEggResult {
  /** false：今天的名额刚被别人领完，不发额度。 */
  found: boolean
  reward: number
  balance: number
}

export async function getStatus(): Promise<EasterEggStatus> {
  const { data } = await apiClient.get<EasterEggStatus>('/easter-egg')
  return data
}

export async function claim(): Promise<EasterEggResult> {
  const { data } = await apiClient.post<EasterEggResult>('/easter-egg')
  return data
}

export const easterEggAPI = { getStatus, claim }

export default easterEggAPI

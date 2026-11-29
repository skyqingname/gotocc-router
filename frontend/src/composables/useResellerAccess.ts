import { computed, ref } from 'vue'
import { resellerAPI } from '@/api/reseller'
import { useAuthStore } from '@/stores/auth'
import { adminSupportContext } from '@/utils/adminSupportContext'
const enabled = ref(false)
// 管理员代看时被代看用户的站长资格，经协助路由读取，不写进管理员自己的登录信息。
const viewed = ref<{ userId: number; enabled: boolean } | null>(null)
let loadedUser: number | null = null
export function useResellerAccess() {
  async function load(force = false): Promise<boolean> {
    const auth = useAuthStore()
    const userID = auth.user?.id ?? null
    if (!userID) { enabled.value = false; loadedUser = null; return false }
    if (!force && loadedUser === userID && auth.user?.reseller_customer !== undefined) return enabled.value
    const result = await resellerAPI.access()
    if (auth.user?.id === userID) { enabled.value = result.enabled; loadedUser = userID
      auth.user.reseller_customer = result.customer
      if (result.customer) { auth.user.balance = result.customer.credit_balance; auth.user.frozen_balance = result.customer.frozen_credit } }
    return result.enabled
  }
  async function loadViewed(userId: number): Promise<void> {
    const result = await resellerAPI.supportAccess(userId)
    if (adminSupportContext.value?.userId === userId) viewed.value = { userId, enabled: result.enabled }
  }
  // 当前看的人有没有站长资格：管理员代看时是被代看的用户，否则是登录的本人。
  const viewedEnabled = computed(() => {
    const support = adminSupportContext.value
    return support ? viewed.value?.userId === support.userId && viewed.value.enabled : enabled.value
  })
  return { enabled, load, loadViewed, viewedEnabled }
}

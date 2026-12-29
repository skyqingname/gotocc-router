import { computed, ref, watch } from 'vue'
import { getAnnualReportMeta, type AnnualReportMeta } from '@/api/annualReport'
import { useResellerCustomer } from '@/composables/useResellerCustomer'
import { useAuthStore } from '@/stores/auth'
import { adminSupportContext } from '@/utils/adminSupportContext'

// 年度报告的入口状态，侧栏、搜索和仪表盘横幅共用，每个登录身份只取一次。
// 站长客户和管理员代看用户时不请求，也不显示任何入口。
const meta = ref<AnnualReportMeta | null>(null)
let owner: number | null = null
let pending: Promise<AnnualReportMeta> | null = null

export function loadAnnualReportMeta(userId: number): Promise<AnnualReportMeta> {
  if (owner === userId && pending) return pending
  if (owner !== userId) meta.value = null
  owner = userId
  const request = getAnnualReportMeta()
  pending = request
  request.then(
    value => { if (pending === request) meta.value = value },
    () => { if (pending === request) pending = null },
  )
  return request
}

/** 看过之后仪表盘横幅换成「再看一遍」，不必重新请求。 */
export function markAnnualReportViewed(year: number) {
  if (meta.value?.active_year === year) meta.value = { ...meta.value, has_viewed_active: true }
}

export function markAnnualReportEggClaimed(year: number) {
  if (meta.value?.active_year === year) meta.value = { ...meta.value, egg_claimed_active: true }
}

export function useAnnualReportMeta() {
  const auth = useAuthStore()
  const { isCustomer } = useResellerCustomer()
  const allowed = computed(() => !!auth.user && !isCustomer.value && !adminSupportContext.value)
  watch(() => (allowed.value ? auth.user!.id : null), id => {
    if (id !== null) void loadAnnualReportMeta(id).catch(() => undefined)
  }, { immediate: true })

  const visible = computed(() => allowed.value && owner === auth.user!.id && meta.value?.available === true)
  const activeYear = computed(() => meta.value?.active_year ?? 0)
  return { meta, visible, activeYear }
}

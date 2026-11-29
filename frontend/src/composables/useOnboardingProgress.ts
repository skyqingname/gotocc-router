import { computed, ref } from 'vue'
import { useDashboardStats } from '@/composables/useDashboardStats'
import { rechargePath } from '@/router/walletRedirect'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useSubscriptionStore } from '@/stores/subscriptions'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import consoleGuide from '../../../console-guide.json'

// 「开始使用」四步的完成情况，全部来自真实数据：
// 有密钥算第 1 步；余额大于 0、累计充值过或有生效订阅算第 2 步「充值」（站长客户是「向站长获取额度」，客户额度大于 0 算完成）；
// 在 CC Switch 导入弹窗里确认拉起了 CC Switch 算第 3 步（记在本浏览器）；有用量记录算第 4 步。
// 仪表盘的设置引导卡片收起后也记在本浏览器。密钥数和请求数取自与仪表盘重点卡共用的统计（只请求一次）。

export type OnboardingStepId = 'key' | 'recharge' | 'credits' | 'ccswitch' | 'request'

const prefix = consoleGuide.onboarding.storage_prefix
const ccswitchDone = ref(false)
const dismissed = ref(false)

const storageKey = (name: string) => `${prefix}${name}_${useAuthStore().user!.id}`

function readFlags() {
  ccswitchDone.value = localStorage.getItem(storageKey('ccswitch')) === '1'
  dismissed.value = localStorage.getItem(storageKey('dismissed')) === '1'
}

/** 第 3 步：用户在导入弹窗里拉起了 CC Switch。 */
export function markCcSwitchImported() {
  localStorage.setItem(storageKey('ccswitch'), '1')
  ccswitchDone.value = true
}

export function useOnboardingProgress() {
  const authStore = useAuthStore()
  const appStore = useAppStore()
  const subscriptionStore = useSubscriptionStore()
  const { stats, load } = useDashboardStats()
  const subscriptionEnabled = () => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription)
  const isCustomer = computed(() => !!authStore.user?.reseller_customer)

  async function refresh() {
    readFlags()
    await Promise.all([
      load(),
      !isCustomer.value && subscriptionEnabled() ? subscriptionStore.fetchActiveSubscriptions() : undefined,
    ])
  }

  /** 每一步的去处：密钥页带上要直接打开的弹窗，充值去「去充值」的选项卡（开着支付是充值，关着是兑换），使用记录直接进明细。 */
  function stepRoute(id: OnboardingStepId): string {
    switch (id) {
      case 'key': return '/keys?onboarding=create'
      case 'recharge': return rechargePath(appStore.cachedPublicSettings)
      case 'credits': return '/credits'
      case 'ccswitch': return '/keys?onboarding=ccswitch'
      case 'request': return '/usage?view=records'
    }
  }

  const funded = computed(() => {
    const user = authStore.user!
    if (isCustomer.value) return user.balance > 0
    return user.balance > 0 || user.total_recharged > 0 || subscriptionStore.activeSubscriptions.length > 0
  })

  const steps = computed(() => stats.value
    ? [
        { id: 'key' as OnboardingStepId, done: stats.value.total_api_keys > 0 },
        { id: (isCustomer.value ? 'credits' : 'recharge') as OnboardingStepId, done: funded.value },
        // A request already on record means a client is connected, whichever way it was set up.
        { id: 'ccswitch' as OnboardingStepId, done: ccswitchDone.value || stats.value.total_requests > 0 },
        { id: 'request' as OnboardingStepId, done: stats.value.total_requests > 0 }
      ]
    : [])
  const loaded = computed(() => stats.value !== null)
  const doneCount = computed(() => steps.value.filter(step => step.done).length)
  const allDone = computed(() => loaded.value && doneCount.value === steps.value.length)
  const hasKey = computed(() => stats.value !== null && stats.value.total_api_keys > 0)

  /** 仪表盘卡片收起。 */
  function dismiss() {
    localStorage.setItem(storageKey('dismissed'), '1')
    dismissed.value = true
  }

  /** 从头像菜单或 ⌘K 重新打开设置引导。 */
  function reopen() {
    localStorage.removeItem(storageKey('dismissed'))
    dismissed.value = false
  }

  return { refresh, steps, stepRoute, loaded, doneCount, allDone, hasKey, dismissed, dismiss, reopen }
}

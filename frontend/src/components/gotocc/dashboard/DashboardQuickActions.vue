<template>
  <div class="card overflow-hidden">
    <div class="flex min-h-[61px] items-center gap-2 border-b border-gray-100 px-5 py-3 dark:border-dark-700">
      <Icon name="bolt" size="md" class="shrink-0 text-primary-600 dark:text-primary-400" />
      <h2 class="truncate text-base font-semibold text-gray-900 dark:text-white">{{ t('dashboard.quickActions') }}</h2>
    </div>
    <div class="space-y-2 p-4">
      <button
        v-for="action in actions"
        :key="action.key"
        type="button"
        class="group flex w-full items-center gap-3 rounded-xl p-3 text-left transition-colors surface-inset hover:surface-hover"
        :data-tip="action.description"
        @click="router.push(action.to)"
      >
        <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg transition-transform group-hover:scale-105" :class="action.iconClass">
          <Icon :name="action.icon" size="md" />
        </span>
        <span class="min-w-0 flex-1">
          <span class="block truncate text-sm font-medium text-gray-900 dark:text-white">{{ action.title }}</span>
          <span class="block truncate text-xs text-gray-500 dark:text-dark-400">{{ action.description }}</span>
        </span>
        <Icon name="chevronRight" size="sm" class="quick-action-arrow shrink-0 text-gray-400 group-hover:translate-x-0.5 dark:text-dark-500" :class="action.arrowClass" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useUserNav } from '@/components/gotocc/nav/userNav'
import { rechargePath } from '@/router/walletRedirect'
import { useAppStore } from '@/stores/app'

// 仪表盘快捷入口：创建密钥、使用记录、签到中心、充值与订阅（站长客户是我的额度），最后一格有站长资格是站长中心、否则是代理返利。
// 哪些出现、页面名称取自与侧栏共用的页面清单；这里只配动作的说法和颜色。
// 紧凑样式参照 TokenRouter（LGPL-3.0）：36px 图标块、各自的图标底色，悬停时右侧箭头右移并换成该行的颜色。
const router = useRouter()
const { t } = useI18n()
const appStore = useAppStore()
const userNav = useUserNav()

type ActionIcon = 'key' | 'chart' | 'calendar' | 'gift' | 'creditCard' | 'userPlus'
interface ActionStyle { icon: ActionIcon; title?: string; description: string; to?: string; iconClass: string; arrowClass: string }

const styles = computed<Record<string, ActionStyle>>(() => ({
  keys: { icon: 'key', title: t('dashboard.createApiKey'), description: t('dashboard.generateNewKey'), iconClass: 'bg-primary-100 text-primary-600 dark:bg-primary-500/15 dark:text-primary-300', arrowClass: 'group-hover:text-primary-500 dark:group-hover:text-primary-400' },
  usage: { icon: 'chart', title: t('dashboard.viewUsage'), description: t('dashboard.checkDetailedLogs'), iconClass: 'bg-emerald-100 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-300', arrowClass: 'group-hover:text-emerald-500 dark:group-hover:text-emerald-400' },
  checkin: { icon: 'calendar', description: t('dashboardFocus.quick.checkin'), iconClass: 'bg-sky-100 text-sky-600 dark:bg-sky-500/15 dark:text-sky-300', arrowClass: 'group-hover:text-sky-500 dark:group-hover:text-sky-400' },
  credits: { icon: 'gift', description: t('consoleTips.nav.credits'), iconClass: 'bg-amber-100 text-amber-600 dark:bg-amber-500/15 dark:text-amber-300', arrowClass: 'group-hover:text-amber-500 dark:group-hover:text-amber-400' },
  // 去充值：落在充值与订阅排第一的选项卡（有小铺充值就是小铺）。
  wallet: { icon: 'creditCard', description: t('dashboardFocus.quick.wallet'), to: rechargePath(appStore.cachedPublicSettings), iconClass: 'bg-amber-100 text-amber-600 dark:bg-amber-500/15 dark:text-amber-300', arrowClass: 'group-hover:text-amber-500 dark:group-hover:text-amber-400' },
  reseller: { icon: 'userPlus', description: t('dashboardFocus.quick.reseller'), iconClass: 'bg-violet-100 text-violet-600 dark:bg-violet-500/15 dark:text-violet-300', arrowClass: 'group-hover:text-violet-500 dark:group-hover:text-violet-400' },
  affiliate: { icon: 'userPlus', description: t('dashboardFocus.quick.affiliate'), iconClass: 'bg-violet-100 text-violet-600 dark:bg-violet-500/15 dark:text-violet-300', arrowClass: 'group-hover:text-violet-500 dark:group-hover:text-violet-400' },
}))

const actions = computed(() => Object.entries(styles.value).flatMap(([key, style]) => {
  const entry = userNav.entries.value.get(key)
  // 推广返利只占一格：站长中心可见时不再放代理返利。
  if (!entry || (key === 'affiliate' && userNav.entries.value.has('reseller'))) return []
  return [{ key, ...style, title: style.title ?? entry.title, to: userNav.to(style.to ?? entry.path) }]
}))
</script>

<style scoped>
.quick-action-arrow {
  transition:
    transform var(--motion-fast) var(--motion-ease),
    color var(--motion-fast) var(--motion-ease);
}
</style>

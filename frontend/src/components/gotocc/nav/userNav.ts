import { computed, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CalendarCheckIcon, CanvasIcon, ChartIcon, CompassIcon, DashboardIcon, GiftIcon, KeyIcon, MCPIcon, ModelPlazaIcon,
  RechargeSubscriptionIcon, ResellerIcon, RocketIcon, SignalIcon, TaskCenterIcon, TeamIcon, UserIcon,
} from '@/components/gotocc/navIcons'
import { useResellerAccess } from '@/composables/useResellerAccess'
import { useResellerCustomer } from '@/composables/useResellerCustomer'
import { walletTabs, type WalletTab } from '@/router/walletRedirect'
import { useAppStore, useAuthStore } from '@/stores'
import { supportPathForPersonalPath } from '@/utils/adminSupport'
import { adminSupportContext } from '@/utils/adminSupportContext'
import { FeatureFlags, isFeatureFlagEnabled, type FeatureFlagDefinition } from '@/utils/featureFlags'
import navigationLinks from '../../../../../navigation-links.json'

// 用户端页面清单：侧栏、⌘K、头像菜单、仪表盘快捷入口都从这一份取页面、标题、图标、提示和显示条件。
// 站长客户、站长资格都按当前看的人判断：管理员代看时是被代看的用户，看到的入口与他本人一致。
// 一个入口显示要同时满足：功能开关（when）、站长客户能进（根目录 reseller-defaults.json）、
// 简易模式没隐藏，以及管理员代看时这一页有代看路径（没有的点了会回到管理员自己的页面，不显示）。

export interface UserNavEntry {
  key: string
  /** 个人路径（可带查询串），外链是完整地址。 */
  path: string
  /** 标题的文案键；管理员自定义菜单没有，直接用 title。 */
  titleKey?: string
  title: string
  tip: string
  icon?: Component
  iconSvg?: string
  external?: boolean
  hideInSimpleMode?: boolean
  when?: () => boolean
  /** 侧栏里只展开不跳转的分组。 */
  children?: UserNavEntry[]
  /** 页内选项卡，⌘K 里各占一条。 */
  tabs?: UserNavEntry[]
}

export interface UserNavSection {
  key: 'start' | 'use' | 'account'
  title: string
  entries: UserNavEntry[]
}

export function useUserNav() {
  const { t } = useI18n()
  const appStore = useAppStore()
  const authStore = useAuthStore()
  const resellerAccess = useResellerAccess()
  const resellerCustomer = useResellerCustomer()
  const flag = (definition: FeatureFlagDefinition) => () => isFeatureFlagEnabled(definition)
  const walletTab = (tab: WalletTab) => () => walletTabs(appStore.cachedPublicSettings).includes(tab)

  const page = (entry: Omit<UserNavEntry, 'title'> & { titleKey: string }): UserNavEntry => ({ ...entry, title: t(entry.titleKey) })

  // 侧栏三段：开始、使用、账户。
  const sections = computed<UserNavSection[]>(() => {
    const affiliate = flag(FeatureFlags.affiliate)
    // 站长中心含发展客户和邀请返利两部分，任一可用就显示；没有站长资格的人在这里只有邀请返利，入口就叫邀请返利。
    const reseller = resellerAccess.viewedEnabled.value
    const custom = (appStore.cachedPublicSettings?.custom_menu_items ?? [])
      .filter(item => item.visibility === 'user')
      .sort((a, b) => a.sort_order - b.sort_order)
    return [
      {
        key: 'start',
        title: t('nav.sectionStart'),
        entries: [
          page({ key: 'dashboard', path: '/dashboard', titleKey: 'nav.dashboard', icon: DashboardIcon, tip: t('consoleTips.nav.dashboard') }),
          page({
            key: 'start',
            path: '/getting-started',
            titleKey: 'nav.startGroup',
            icon: RocketIcon,
            tip: t('consoleTips.nav.startGroup'),
            children: [
              page({ key: 'guide', path: '/getting-started', titleKey: 'nav.guide', icon: CompassIcon, tip: t('consoleGuide.start.navDescription') }),
              page({ key: 'checkin', path: '/checkin', titleKey: 'nav.checkin', icon: CalendarCheckIcon, tip: t('consoleTips.nav.checkin') }),
            ],
          }),
        ],
      },
      {
        key: 'use',
        title: t('nav.sectionUse'),
        entries: [
          // 带 embedded=1 在后台布局内打开，与页眉入口一致。
          page({ key: 'plaza', path: '/model-plaza?embedded=1', titleKey: 'nav.modelPlaza', icon: ModelPlazaIcon, tip: t('consoleTips.nav.modelPlaza'), when: flag(FeatureFlags.modelPlaza) }),
          page({ key: 'keys', path: '/keys', titleKey: 'nav.apiKeys', icon: KeyIcon, tip: t('keys.description') }),
          page({ key: 'usage', path: '/usage', titleKey: 'nav.usage', icon: ChartIcon, tip: t('usage.description'), hideInSimpleMode: true }),
          page({ key: 'tasks', path: '/tasks', titleKey: 'gotocc.taskCenter.title', icon: TaskCenterIcon, tip: t('consoleTips.nav.tasks'), hideInSimpleMode: true }),
          page({ key: 'monitor', path: '/monitor', titleKey: 'nav.serviceStatus', icon: SignalIcon, tip: t('consoleTips.nav.serviceStatus') }),
          page({ key: 'canvas', path: navigationLinks.canvas_url, titleKey: 'nav.enterCanvas', icon: CanvasIcon, tip: t('consoleTips.nav.canvas'), external: true, hideInSimpleMode: true }),
        ],
      },
      {
        key: 'account',
        title: t('nav.sectionAccount'),
        entries: [
          // 站长客户的额度在「我的额度」，平台充值页对他隐藏。
          page({ key: 'credits', path: '/credits', titleKey: 'nav.customerCredits', icon: GiftIcon, tip: t('consoleTips.nav.credits'), hideInSimpleMode: true, when: () => resellerCustomer.isCustomer.value }),
          page({
            key: 'wallet',
            path: '/wallet',
            titleKey: 'nav.wallet',
            icon: RechargeSubscriptionIcon,
            tip: t('consoleTips.nav.wallet'),
            hideInSimpleMode: true,
            tabs: [
              page({ key: 'wallet-recharge', path: '/wallet?tab=recharge', titleKey: 'nav.recharge', icon: RechargeSubscriptionIcon, tip: t('walletCenter.tips.recharge'), when: walletTab('recharge') }),
              page({ key: 'wallet-subscription', path: '/wallet?tab=subscription', titleKey: 'nav.mySubscriptions', icon: RechargeSubscriptionIcon, tip: t('walletCenter.tips.subscription'), when: walletTab('subscription') }),
              page({ key: 'wallet-orders', path: '/wallet?tab=orders', titleKey: 'nav.myOrders', icon: RechargeSubscriptionIcon, tip: t('walletCenter.tips.orders'), when: walletTab('orders') }),
              page({ key: 'wallet-redeem', path: '/wallet?tab=redeem', titleKey: 'nav.redeem', icon: GiftIcon, tip: t('walletCenter.tips.redeem') }),
            ],
          }),
          page({
            key: 'reseller',
            path: '/reseller',
            titleKey: reseller ? 'nav.reseller' : 'nav.affiliate',
            icon: ResellerIcon,
            tip: reseller ? t('consoleTips.nav.reseller') : t('affiliate.description'),
            hideInSimpleMode: true,
            when: () => resellerAccess.viewedEnabled.value || affiliate(),
            tabs: [page({ key: 'reseller-affiliate', path: '/reseller?tab=affiliate', titleKey: 'nav.affiliate', icon: ResellerIcon, tip: t('affiliate.description'), when: affiliate })],
          }),
          page({ key: 'team', path: '/team', titleKey: 'nav.team', icon: TeamIcon, tip: t('team.description'), hideInSimpleMode: true, when: () => appStore.cachedPublicSettings?.team_enabled !== false }),
          page({ key: 'profile', path: '/profile', titleKey: 'nav.profile', icon: UserIcon, tip: t('profile.description') }),
          page({ key: 'mcp', path: '/settings/mcp', titleKey: 'mcp.title', icon: MCPIcon, tip: t('mcp.description'), when: flag(FeatureFlags.mcp) }),
          ...custom.map((item): UserNavEntry => ({
            key: `custom-${item.id}`,
            path: `/custom/${item.id}`,
            title: item.label,
            iconSvg: item.icon_svg,
            tip: t('consoleTips.nav.custom', { name: item.label }),
          })),
        ],
      },
    ]
  })

  function visible(entry: UserNavEntry): boolean {
    const support = adminSupportContext.value
    return (!entry.when || entry.when())
      && resellerCustomer.canVisit(entry.path)
      && !(authStore.isSimpleMode && entry.hideInSimpleMode)
      && (!support || supportPathForPersonalPath(support.userId, entry.path) !== null)
  }

  /** 去处：管理员代看时换成协助视图的路径。 */
  function to(path: string): string {
    const support = adminSupportContext.value
    return support ? supportPathForPersonalPath(support.userId, path)! : path
  }

  // 条件不满足的入口连同子项一起去掉；分组没有可见的子项时整组去掉。
  function filter(entries: UserNavEntry[]): UserNavEntry[] {
    return entries.flatMap((entry): UserNavEntry[] => {
      if (!entry.children) return visible(entry) ? [{ ...entry, tabs: entry.tabs?.filter(visible) }] : []
      const children = filter(entry.children)
      return children.length && (!entry.when || entry.when()) ? [{ ...entry, children }] : []
    })
  }

  const visibleSections = computed(() => sections.value
    .map(section => ({ ...section, entries: filter(section.entries) }))
    .filter(section => section.entries.length > 0))

  // 展开分组后的全部可见页面，按 key 查。
  const visibleEntries = computed(() => {
    const map = new Map<string, UserNavEntry>()
    const add = (entry: UserNavEntry) => {
      if (entry.children) entry.children.forEach(add)
      else map.set(entry.key, entry)
    }
    visibleSections.value.forEach(section => section.entries.forEach(add))
    return map
  })

  return { sections: visibleSections, entries: visibleEntries, to }
}

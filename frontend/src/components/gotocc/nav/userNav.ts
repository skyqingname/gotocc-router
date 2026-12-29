import { computed, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CalendarCheckIcon, CanvasIcon, ChartIcon, CreditCardIcon, DashboardIcon, DocsIcon, GiftIcon, InvoiceIcon, KeyIcon, MCPIcon, ModelPlazaIcon,
  RechargeSubscriptionIcon, ResellerIcon, RocketIcon, SignalIcon, TaskCenterIcon, TeamIcon, TicketIcon, UserIcon, UsersIcon,
} from '@/components/gotocc/navIcons'
import { useAnnualReportMeta } from '@/composables/useAnnualReportMeta'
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
  /** 侧栏里用暖色突出（年度报告）。 */
  highlight?: boolean
  when?: () => boolean
  /** 侧栏里只展开不跳转的分组。 */
  children?: UserNavEntry[]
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
  const annualReport = useAnnualReportMeta()
  const flag = (definition: FeatureFlagDefinition) => () => isFeatureFlagEnabled(definition)
  const walletTab = (tab: WalletTab) => () => walletTabs(appStore.cachedPublicSettings).includes(tab)

  const page = (entry: Omit<UserNavEntry, 'title'> & { titleKey: string }): UserNavEntry => ({ ...entry, title: t(entry.titleKey) })

  // 侧栏三段：开始、使用、账户。
  const sections = computed<UserNavSection[]>(() => {
    const custom = (appStore.cachedPublicSettings?.custom_menu_items ?? [])
      .filter(item => item.visibility === 'user')
      .sort((a, b) => a.sort_order - b.sort_order)
    return [
      {
        key: 'start',
        title: t('nav.sectionStart'),
        entries: [
          page({ key: 'dashboard', path: '/dashboard', titleKey: 'nav.dashboard', icon: DashboardIcon, tip: t('consoleTips.nav.dashboard') }),
          // 福利中心单独一项，排在开始使用上面；开始使用直达新手指引。
          page({ key: 'checkin', path: '/checkin', titleKey: 'nav.checkin', icon: CalendarCheckIcon, tip: t('consoleTips.nav.checkin') }),
          page({ key: 'start', path: '/getting-started', titleKey: 'nav.startGroup', icon: RocketIcon, tip: t('consoleGuide.start.navDescription') }),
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
          // 充值与订阅：和推广返利一样是展开的分组，子项是充值与订阅页的各个选项卡（地址带 ?tab=）。
          // 哪些选项卡存在见 router/walletRedirect.ts，兑换始终有。
          page({
            key: 'wallet',
            path: '/wallet',
            titleKey: 'nav.wallet',
            icon: RechargeSubscriptionIcon,
            tip: t('consoleTips.nav.wallet'),
            children: [
              page({ key: 'wallet-recharge', path: '/wallet?tab=recharge', titleKey: 'nav.recharge', icon: CreditCardIcon, tip: t('walletCenter.tips.recharge'), hideInSimpleMode: true, when: walletTab('recharge') }),
              page({ key: 'wallet-subscription', path: '/wallet?tab=subscription', titleKey: 'nav.mySubscriptions', icon: TicketIcon, tip: t('walletCenter.tips.subscription'), hideInSimpleMode: true, when: walletTab('subscription') }),
              page({ key: 'wallet-invoices', path: '/wallet?tab=invoices', titleKey: 'nav.invoiceCenter', icon: InvoiceIcon, tip: t('walletCenter.tips.invoices'), hideInSimpleMode: true, when: walletTab('invoices') }),
              page({ key: 'wallet-redeem', path: '/wallet?tab=redeem', titleKey: 'nav.redeem', icon: GiftIcon, tip: t('walletCenter.tips.redeem'), hideInSimpleMode: true }),
            ],
          }),
          // 推广返利：站长中心（有站长资格才有）和代理返利（开着邀请返利才有）两页，都不可见时整组不显示。
          page({
            key: 'promotion',
            path: '/reseller',
            titleKey: 'nav.promotionGroup',
            icon: ResellerIcon,
            tip: t('consoleTips.nav.promotionGroup'),
            children: [
              page({ key: 'reseller', path: '/reseller', titleKey: 'nav.reseller', icon: ResellerIcon, tip: t('consoleTips.nav.reseller'), hideInSimpleMode: true, when: () => resellerAccess.viewedEnabled.value }),
              page({ key: 'affiliate', path: '/affiliate', titleKey: 'nav.affiliate', icon: UsersIcon, tip: t('affiliate.description'), hideInSimpleMode: true, when: flag(FeatureFlags.affiliate) }),
            ],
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
          // 年度报告入口放在个人资料下方、侧栏最底部；站长客户和管理员代看时不可见。
          { key: 'annualReport', path: `/annual-report/${annualReport.activeYear.value}`, title: t('annualReport.nav.title', { year: annualReport.activeYear.value }), icon: DocsIcon, tip: t('annualReport.nav.tip'), highlight: true, when: () => annualReport.visible.value },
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
      if (!entry.children) return visible(entry) ? [entry] : []
      const children = filter(entry.children)
      return children.length && (!entry.when || entry.when()) ? [{ ...entry, children }] : []
    })
  }

  const visibleSections = computed(() => sections.value
    .map(section => ({ ...section, entries: filter(section.entries) }))
    .filter(section => section.entries.length > 0))

  // 全部可见的入口，按 key 查：分组本身和它的子项都在里面（分组带 children）。
  const visibleEntries = computed(() => {
    const map = new Map<string, UserNavEntry>()
    const add = (entry: UserNavEntry) => {
      map.set(entry.key, entry)
      entry.children?.forEach(add)
    }
    visibleSections.value.forEach(section => section.entries.forEach(add))
    return map
  })

  return { sections: visibleSections, entries: visibleEntries, to }
}

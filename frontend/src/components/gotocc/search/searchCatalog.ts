// Derived from TokenFlux/TokenRouter 38ca040de (v0.7.3) frontend/src/components/layout/search/searchCatalog.ts and recentSearches.ts.
// Copyright (c) 2026 Wesley Liddick & TokenFlux. LGPL-3.0-or-later. GoToCC adaptation.
import { computed, type Component, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { logoutWithTransition } from '@/components/gotocc/motion/routeTransition'
import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'
import {
  BellIcon, CalendarCheckIcon, ChartIcon, CogIcon, CreditCardIcon, DashboardIcon, FolderIcon, GiftIcon, GlobeIcon, InvoiceIcon, KeyIcon, MCPIcon, OrderIcon,
  PluginIcon, PriceTagIcon, ServerIcon, ShieldIcon, SignalIcon, TicketIcon, UserCheckIcon, UsersIcon,
} from '@/components/gotocc/navIcons'
import { useUserNav, type UserNavEntry } from '@/components/gotocc/nav/userNav'
import { vendorLabel } from '@/components/gotocc/plaza/vendors'
import { useOnboardingProgress } from '@/composables/useOnboardingProgress'
import { usePortalArea } from '@/composables/usePortalArea'
import { useTheme } from '@/composables/useTheme'
import { availableLocales, setLocale } from '@/i18n'
import { resolveRouteMetaKeys } from '@/router/title'
import { rechargePath, shopRechargeEnabled } from '@/router/walletRedirect'
import { useAdminSettingsStore, useAppStore, useAuthStore } from '@/stores'
import { parseAdminSupportTargetId, supportPathForPersonalPath } from '@/utils/adminSupport'
import { adminSupportContext } from '@/utils/adminSupportContext'
import { FeatureFlags, isFeatureFlagEnabled, type FeatureFlagDefinition } from '@/utils/featureFlags'
import { bestMatch, type FieldMatch } from './fuzzyMatch'
import config from '../../../../../global-search.json'

// 全局搜索能找到的三类条目：模型广场里的模型、当前账号能进的页面、几个现成的操作。
// 用户端页面与侧栏同取共用清单 components/gotocc/nav/userNav.ts（功能开关、简易模式、站长客户、管理员只读协助都在里面判断）；
// 管理端页面由下面一份自有规则决定，逐条照侧栏 AppSidebar.vue 的管理菜单。
// 充值与订阅的选项卡各占一条；推广返利分组展开成站长中心、代理返利两条。原来的独立页面仍能按名字搜到。
// 中英文标题都参与匹配，所以中文界面输入 keys、英文界面输入「密钥」都能找到 API 密钥页。

export type SearchKind = 'model' | 'page' | 'action'
export type SearchIcon = 'document' | 'externalLink' | 'key' | 'creditCard' | 'sun' | 'moon' | 'globe' | 'login'

export interface SearchItem {
  // model:<模型名>、page:<侧栏路径>、action:<名称>；最近访问只存这个键，打开时按当前可见条目重新解析。
  key: string
  kind: SearchKind
  title: string
  subtitle: string
  // 参与匹配的文字，第 0 个是可见标题，其后是各语言标题、模型 ID、路径等。
  fields: string[]
  icon: SearchIcon | null
  // 页面用侧栏同一个动效图标；自定义菜单用管理员上传的 SVG。
  navIcon?: Component
  iconSvg?: string
  model?: string
  run: () => unknown
}

export interface RankedItem {
  item: SearchItem
  match: FieldMatch | null
}

// 一条规则对应侧栏的一个入口。hideInSimpleMode、when 与侧栏 NavItem 的 hideInSimpleMode、featureFlag 同义；
// children 是侧栏里只展开不跳转的分组，分组本身不是页面，展开后的子项才是。
// 画布外链没有路由，用 titleKey 给标题；自定义菜单直接用管理员填写的名称。
interface PageRule {
  path: string
  icon?: Component
  iconSvg?: string
  hideInSimpleMode?: boolean
  when?: () => boolean
  titleKey?: string
  label?: string
  external?: boolean
  children?: PageRule[]
}

const storageKey = (owner: number) => `${config.recent_storage_prefix}${owner}`

export function readRecent(owner: number): string[] {
  return JSON.parse(localStorage.getItem(storageKey(owner)) ?? '[]')
}

export function recordRecent(owner: number, key: string): string[] {
  const next = [key, ...readRecent(owner).filter((value) => value !== key)].slice(0, config.recent_limit)
  localStorage.setItem(storageKey(owner), JSON.stringify(next))
  return next
}

// 命中的条目按分数从高到低；同分时最近访问过的在前，再按标题长短，「gpt-6」排在「gpt-6-luna」前面。
export function rankItems(query: string, items: readonly SearchItem[], recent: readonly string[]): RankedItem[] {
  const recentRank = (key: string) => (recent.includes(key) ? recent.indexOf(key) : recent.length)
  return items
    .flatMap((item) => {
      const match = bestMatch(query, item.fields)
      return match ? [{ item, match }] : []
    })
    .sort((left, right) => right.match.score - left.match.score || recentRank(left.item.key) - recentRank(right.item.key) || left.item.title.length - right.item.title.length)
}

export function useSearchCatalog(plazaGroups: Ref<ModelPlazaGroup[]>) {
  const { t, locale } = useI18n()
  const route = useRoute()
  const router = useRouter()
  const appStore = useAppStore()
  const authStore = useAuthStore()
  const adminSettingsStore = useAdminSettingsStore()
  const userNav = useUserNav()
  const { isDark, toggleTheme } = useTheme()
  const onboarding = useOnboardingProgress()
  const routes = new Map(router.getRoutes().map((record) => [record.path, record]))

  const flag = (definition: FeatureFlagDefinition) => () => isFeatureFlagEnabled(definition)
  const teamEnabled = () => appStore.cachedPublicSettings?.team_enabled !== false

  // 当前语言的文字作标题，所有语言的文字都进匹配字段。
  const texts = (render: (code: string) => string) => {
    const title = render(locale.value)
    return { title, fields: [title, ...availableLocales.map(({ code }) => render(code))] }
  }

  // 用户端页面取自共用清单（components/gotocc/nav/userNav.ts，显示条件已在里面判断），分组只列子项
  // （充值与订阅的各选项卡、站长中心与代理返利）；管理员个人区的仪表盘标为「个人仪表盘」。
  function selfPages(personal: boolean): PageRule[] {
    const rule = (entry: UserNavEntry): PageRule => ({
      path: entry.path,
      icon: entry.icon,
      iconSvg: entry.iconSvg,
      external: entry.external,
      titleKey: personal && entry.key === 'dashboard' ? 'nav.personalDashboard' : entry.titleKey,
      label: entry.title,
    })
    return [...userNav.entries.value.values()].filter((entry) => !entry.children).map(rule)
  }

  // 同 AppSidebar adminNavItems。
  function adminRules(): PageRule[] {
    return [
      { path: '/admin/dashboard', icon: DashboardIcon },
      { path: '/admin/ops', icon: ChartIcon, when: () => adminSettingsStore.opsMonitoringEnabled },
      { path: '/admin/users', icon: UsersIcon, hideInSimpleMode: true },
      { path: '/admin/teams', icon: UsersIcon, hideInSimpleMode: true, when: teamEnabled },
      { path: '/admin/groups', icon: FolderIcon },
      {
        path: '/admin/channels',
        hideInSimpleMode: true,
        children: [{ path: '/admin/channels/pricing', icon: PriceTagIcon }, { path: '/admin/channels/monitor', icon: SignalIcon, when: flag(FeatureFlags.channelMonitor) }],
      },
      { path: '/admin/subscriptions', icon: CreditCardIcon, hideInSimpleMode: true, when: flag(FeatureFlags.subscription) },
      { path: '/admin/accounts', icon: GlobeIcon },
      { path: '/admin/quality-inspection', icon: ShieldIcon, when: flag(FeatureFlags.qualityInspection) },
      { path: '/admin/plugins', icon: PluginIcon, when: flag(FeatureFlags.pluginManagement) },
      { path: '/admin/announcements', icon: BellIcon },
      { path: '/admin/proxies', icon: ServerIcon },
      {
        path: '/admin/security-audit',
        children: [
          { path: '/admin/risk-control', icon: ShieldIcon, when: flag(FeatureFlags.riskControl) },
          { path: '/admin/ip-access-control', icon: ShieldIcon, when: flag(FeatureFlags.globalIpAccessControl) },
        ],
      },
      { path: '/admin/redeem', icon: TicketIcon, hideInSimpleMode: true },
      { path: '/admin/promo-codes', icon: GiftIcon, hideInSimpleMode: true },
      { path: '/admin/checkin', icon: CalendarCheckIcon },
      { path: '/admin/reusable-invitation-codes', icon: TicketIcon, hideInSimpleMode: true },
      {
        path: '/admin/affiliates',
        hideInSimpleMode: true,
        when: flag(FeatureFlags.affiliate),
        children: [{ path: '/admin/agents', icon: UserCheckIcon }, { path: '/admin/affiliates/invites', icon: UsersIcon }, { path: '/admin/affiliates/rebates', icon: OrderIcon }, { path: '/admin/affiliates/transfers', icon: CreditCardIcon }],
      },
      {
        path: '/admin/orders',
        hideInSimpleMode: true,
        when: () => adminSettingsStore.paymentEnabled,
        children: [{ path: '/admin/orders/dashboard', icon: ChartIcon }, { path: '/admin/orders', icon: OrderIcon }, { path: '/admin/orders/plans', icon: CreditCardIcon }, { path: '/admin/orders/invoices', icon: InvoiceIcon }],
      },
      { path: '/admin/orders/invoices', icon: InvoiceIcon, hideInSimpleMode: true, when: () => !adminSettingsStore.paymentEnabled && shopRechargeEnabled(appStore.cachedPublicSettings) },
      { path: '/admin/usage', icon: ChartIcon },
      { path: '/admin/audit-logs', icon: ShieldIcon, hideInSimpleMode: true },
    ]
  }

  // 同侧栏 applyFeatureFlags：条件不满足的入口连同子项一起隐藏，分组展开成子项。
  const flatten = (rules: PageRule[]): PageRule[] =>
    rules.flatMap((rule) => (rule.when && !rule.when() ? [] : rule.children ? flatten(rule.children) : [rule]))

  // 简易模式下管理员菜单去掉标记的入口，补上 API 密钥与 MCP；系统设置和管理员自定义菜单排在最后。
  function adminPages(): PageRule[] {
    const simple = authStore.isSimpleMode
    const custom = adminSettingsStore.customMenuItems
      .filter((item) => item.visibility === 'admin')
      .sort((a, b) => a.sort_order - b.sort_order)
      .map((item) => ({ path: `/custom/${item.id}`, label: item.label, iconSvg: item.icon_svg }))
    const simpleExtras = simple ? [{ path: '/keys', icon: KeyIcon }, { path: '/settings/mcp', icon: MCPIcon, when: flag(FeatureFlags.mcp) }] : []
    return flatten([...adminRules().filter((rule) => !(simple && rule.hideInSimpleMode)), ...simpleExtras, { path: '/admin/settings', icon: CogIcon }, ...custom])
  }

  // 侧栏的分支：管理员本人看管理菜单加个人区（简易模式没有个人区）；普通用户在未开启后端模式或管理员只读协助时看用户菜单。
  const portalArea = usePortalArea()
  const supportTargetId = computed(() => parseAdminSupportTargetId(route.params.user_id))
  const isAdminSupportMode = computed(() => supportTargetId.value !== null && supportTargetId.value !== authStore.user?.id)
  const visibleRules = computed<PageRule[]>(() => {
    if (authStore.isAdmin && !adminSupportContext.value) {
      if (authStore.isSimpleMode) return adminPages()
      return portalArea.value === 'admin'
        ? [...adminPages(), ...selfPages(true)]
        : [...selfPages(true), ...adminPages()]
    }
    if (!appStore.backendModeEnabled || isAdminSupportMode.value) return selfPages(false)
    return []
  })

  const pages = computed<SearchItem[]>(() => {
    const supportUser = adminSupportContext.value?.userId
    return visibleRules.value.map((rule): SearchItem => {
      const to = rule.external || !supportUser ? rule.path : supportPathForPersonalPath(supportUser, rule.path)!
      const record = routes.get(rule.path.split('?')[0])
      const titleKey = rule.titleKey ?? (record && resolveRouteMetaKeys(record).titleKey)
      const { title, fields } = titleKey ? texts((code) => t(titleKey, {}, { locale: code })) : { title: rule.label!, fields: [rule.label!] }
      return {
        key: `page:${rule.path}`,
        kind: 'page',
        title,
        subtitle: to,
        fields: [...fields, ...(typeof record?.meta.title === 'string' ? [record.meta.title] : []), rule.path],
        icon: rule.icon || rule.iconSvg ? null : 'document',
        navIcon: rule.icon,
        iconSvg: rule.iconSvg,
        run: () => (rule.external ? window.open(to, '_blank', 'noopener,noreferrer') : router.push(to)),
      }
    })
  })

  // 动作只放站内现成的入口：创建 API 密钥、前往充值与侧栏页面同条件；主题、语言、退出登录与用户菜单相同。
  const actions = computed<SearchItem[]>(() => {
    const visible = new Set(visibleRules.value.map((rule) => rule.path.split('?')[0]))
    const action = (name: string, text: { title: string; fields: string[] }, icon: SearchIcon, run: () => unknown): SearchItem => ({
      key: `action:${name}`,
      kind: 'action',
      title: text.title,
      subtitle: '',
      fields: text.fields,
      icon,
      run,
    })
    return [
      // 新手导览：重新打开设置引导并进入「开始使用」；密钥页导览：在密钥页从头讲一遍。
      ...(visible.has('/getting-started')
        ? [
            action('guide', texts((code) => t('consoleGuide.menu.guide', {}, { locale: code })), 'document', () => {
              onboarding.reopen()
              return router.push('/getting-started')
            }),
            action('keys-tour', texts((code) => t('consoleGuide.menu.keysTour', {}, { locale: code })), 'key', () => router.push({ path: '/keys', query: { tour: '1' } })),
          ]
        : []),
      ...(visible.has('/keys') ? [action('create-key', texts((code) => t('dashboard.createApiKey', {}, { locale: code })), 'key', () => router.push('/keys'))] : []),
      // 前往充值：与余额提醒、仪表盘一样落到「去充值」的选项卡（充值与订阅排第一的那个）。
      ...(visible.has('/wallet')
        ? [action('wallet', texts((code) => t('gotocc.search.actions.goTo', { page: t('nav.wallet', {}, { locale: code }) }, { locale: code })), 'creditCard', () => router.push(userNav.to(rechargePath(appStore.cachedPublicSettings))))]
        : []),
      action(
        'theme',
        texts((code) => t('gotocc.search.actions.switchTheme', { mode: t(isDark.value ? 'nav.lightMode' : 'nav.darkMode', {}, { locale: code }) }, { locale: code })),
        isDark.value ? 'sun' : 'moon',
        () => toggleTheme(),
      ),
      ...availableLocales
        .filter((option) => option.code !== locale.value)
        .map((option) => {
          const text = texts((code) => t('gotocc.search.actions.switchLanguage', { name: option.name }, { locale: code }))
          return action(`locale-${option.code}`, { ...text, fields: [...text.fields, option.code] }, 'globe', () => setLocale(option.code))
        }),
      action('logout', texts((code) => t('nav.logout', {}, { locale: code })), 'login', async () => {
        await logoutWithTransition(router, authStore)
      }),
    ]
  })

  // 同一模型可能出现在多个分组里，搜索结果每个模型只出一行；选中后进入模型广场。
  const uniqueModels = computed<PlazaModel[]>(() => {
    const unique = new Map<string, PlazaModel>()
    for (const group of plazaGroups.value) {
      for (const model of group.models) {
        if (!unique.has(model.name)) unique.set(model.name, model)
      }
    }
    return [...unique.values()]
  })

  const modelItem = (model: PlazaModel): SearchItem => {
    const title = model.info?.display_name || model.name
    const vendor = model.info ? vendorLabel(model.info.vendor) : ''
    return {
      key: `model:${model.name}`,
      kind: 'model',
      title,
      subtitle: vendor ? `${model.name} · ${vendor}` : model.name,
      fields: [title, model.name, vendor],
      icon: null,
      model: model.name,
      run: () => router.push('/model-plaza?embedded=1'),
    }
  }

  const models = computed<SearchItem[]>(() => uniqueModels.value.map(modelItem))

  // 没输入时的推荐：按厂商分组，每家按官方上线日期从新到旧，同名展示的变体只留一个；厂商按各自最新一款的上线日期排列。
  // 没有官方上线日期的模型不进推荐，搜索时照常能找到。
  const latestByVendor = computed<SearchItem[][]>(() => {
    const byVendor = new Map<string, PlazaModel[]>()
    for (const model of uniqueModels.value) {
      if (!model.info?.release_date) continue
      const list = byVendor.get(model.info.vendor)
      if (list) list.push(model)
      else byVendor.set(model.info.vendor, [model])
    }
    const newestFirst = (left: PlazaModel, right: PlazaModel) =>
      right.info!.release_date.localeCompare(left.info!.release_date) || left.name.length - right.name.length
    return [...byVendor.values()]
      .map((list) => {
        const seen = new Set<string>()
        return list.sort(newestFirst).filter((model) => !seen.has(model.info!.display_name) && seen.add(model.info!.display_name))
      })
      .sort((left, right) => newestFirst(left[0], right[0]))
      .map((list) => list.map(modelItem))
  })

  return { models, latestByVendor, pages, actions }
}

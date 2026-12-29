<template>
  <aside
    id="app-navigation"
    ref="sidebarRef"
    class="sidebar"
    :class="{ 'sidebar-collapsed': sidebarCollapsed, 'sidebar-mobile-open': mobileVisible }"
    :inert="!isDesktop && !mobileVisible || undefined"
    :aria-hidden="!isDesktop && !mobileVisible || undefined"
    :role="mobileVisible ? 'dialog' : 'complementary'"
    :aria-modal="mobileVisible || undefined"
    :aria-label="t('common.toggleMenu')"
    tabindex="-1"
  >
    <!-- Logo/Brand -->
    <div class="sidebar-header shell-surface" :class="{ 'sidebar-header-collapsed': sidebarCollapsed }">
      <!-- Custom Logo or Default Logo -->
      <router-link
        :to="homePath"
        class="sidebar-logo flex h-9 w-9 items-center justify-center overflow-hidden rounded-lg shadow-glow transition-opacity hover:opacity-80"
        @click="handleMenuItemClick(homePath)"
      >
        <img v-if="settingsLoaded" :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
      </router-link>
      <div class="sidebar-brand" :class="{ 'sidebar-brand-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'" :inert="sidebarCollapsed || undefined">
        <router-link
          :to="homePath"
          class="sidebar-brand-title text-lg font-bold text-gray-900 transition-colors hover:text-primary-600 dark:text-white dark:hover:text-primary-400"
          @click="handleMenuItemClick(homePath)"
        >
          {{ siteName }}
        </router-link>
        <VersionBadge v-if="isAdmin" />
      </div>
    <button v-if="mobileVisible" type="button" class="sidebar-mobile-close btn-ghost btn-icon surface-control" :aria-label="t('common.close')" @click="closeMobile"><Icon name="x" size="md" /></button>
    </div>

    <div class="sidebar-panel shell-surface">
    <!-- Navigation -->
    <nav ref="sidebarNavRef" v-hover-slide="'.sidebar-link'" class="sidebar-nav scrollbar-hide">
      <!-- Admin console: management menu only -->
      <template v-if="isAdmin">
        <!-- Admin Section -->
        <div class="sidebar-section">
          <template v-for="item in adminNavItems" :key="item.path">
            <!-- Collapsible group (has children) -->
            <template v-if="item.children?.length">
              <button
                type="button"
                class="sidebar-link mb-1 w-full surface-control"
                :class="{
                  'sidebar-link-active': isGroupActive(item) && (sidebarCollapsed || !isGroupExpanded(item)),
                  'sidebar-link-collapsed': sidebarCollapsed
                }"
                :aria-expanded="sidebarCollapsed ? flyout?.item.path === item.path : isGroupExpanded(item)"
                :data-tip="sidebarCollapsed ? undefined : t('consoleTips.nav.groupToggle')"
                data-tip-side="right"
                data-flyout-group
                @click="handleGroupClick(item, $event)"
                @mouseenter="openFlyout(item, $event)"
                @mouseleave="leaveFlyout"
              >
                <component :is="item.icon" class="h-5 w-5 flex-shrink-0" />
                <span
                  class="sidebar-label sidebar-label-flex"
                  :class="{ 'sidebar-label-collapsed': sidebarCollapsed }"
                  :aria-hidden="sidebarCollapsed ? 'true' : 'false'"
                >
                  <span class="min-w-0 truncate">{{ item.label }}</span>
                  <ChevronDownIcon
                    class="h-4 w-4 flex-shrink-0 transition-transform duration-200"
                    :class="isGroupExpanded(item) ? 'rotate-180' : ''"
                  />
                </span>
              </button>
              <!-- Children -->
              <div v-if="!sidebarCollapsed && isGroupExpanded(item)" class="mb-1 ml-4 border-l border-gray-200 pl-2 dark:border-dark-600">
                <router-link
                  v-for="child in item.children"
                  :key="child.path"
                  :to="child.path"
                  class="sidebar-link mb-0.5 py-1.5 text-sm"
                  :class="{ 'sidebar-link-active': route.path === child.path }"
                  :data-tip="child.tip"
                  data-tip-side="right"
                  @click="handleMenuItemClick(child.path)"
                >
                  <component :is="child.icon" class="h-4 w-4 flex-shrink-0" />
                  <span>{{ child.label }}</span>
                </router-link>
              </div>
            </template>
            <!-- Normal item (no children) -->
            <router-link
              v-else
              :to="item.path"
              class="sidebar-link mb-1"
              :class="{ 'sidebar-link-active': isActive(item.path), 'sidebar-link-collapsed': sidebarCollapsed }"
              :data-tip="sidebarCollapsed ? item.label : item.tip"
              data-tip-side="right"
              :id="
                item.path === '/admin/accounts'
                  ? 'sidebar-channel-manage'
                  : item.path === '/admin/groups'
                    ? 'sidebar-group-manage'
                    : item.path === '/admin/redeem'
                      ? 'sidebar-wallet'
                      : undefined
              "
              @click="handleMenuItemClick(item.path)"
            >
              <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
              <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
              <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ item.label }}</span>
            </router-link>
          </template>
        </div>

      </template>

      <!-- Personal / assistance view (also used by administrators in the user portal) -->
      <template v-else>
        <div v-if="isAdminUserPortal" class="mb-2" :class="sidebarCollapsed ? 'px-1' : 'px-2'">
          <AdminSupportUserSelector :collapsed="sidebarCollapsed" />
        </div>
        <!-- 用户端分三段：开始、使用、账户；段标题在侧栏收起时变成一条细分隔线。 -->
        <div v-for="section in userNavSections" :key="section.key" class="sidebar-section user-nav-section">
          <div
            class="sidebar-section-title user-nav-section-title"
            :class="{ 'sidebar-section-title-collapsed': sidebarCollapsed }"
            :aria-hidden="sidebarCollapsed ? 'true' : undefined"
          >
            <span class="sidebar-section-title-text" :class="{ 'sidebar-section-title-text-collapsed': sidebarCollapsed }">{{ section.title }}</span>
          </div>
          <template v-for="item in section.items" :key="item.path">
            <!-- 可展开的组（充值与订阅、推广返利）：当前页在组内时自动展开；侧栏收起时悬停或点击在右侧弹出子项。 -->
            <template v-if="item.children?.length">
              <button
                type="button"
                class="sidebar-link mb-1 w-full surface-control"
                :class="{
                  'sidebar-link-active': isGroupActive(item) && (sidebarCollapsed || !isGroupExpanded(item)),
                  'sidebar-link-collapsed': sidebarCollapsed
                }"
                :aria-expanded="sidebarCollapsed ? flyout?.item.path === item.path : isGroupExpanded(item)"
                :data-tip="sidebarCollapsed ? undefined : item.tip"
                data-tip-side="right"
                data-flyout-group
                @click="handleGroupClick(item, $event)"
                @mouseenter="openFlyout(item, $event)"
                @mouseleave="leaveFlyout"
              >
                <component :is="item.icon" class="h-5 w-5 flex-shrink-0" />
                <span
                  class="sidebar-label sidebar-label-flex"
                  :class="{ 'sidebar-label-collapsed': sidebarCollapsed }"
                  :aria-hidden="sidebarCollapsed ? 'true' : 'false'"
                >
                  <span class="min-w-0 truncate">{{ item.label }}</span>
                  <ChevronDownIcon
                    class="h-4 w-4 flex-shrink-0 transition-transform duration-200"
                    :class="isGroupExpanded(item) ? 'rotate-180' : ''"
                  />
                </span>
              </button>
              <div v-if="!sidebarCollapsed && isGroupExpanded(item)" class="user-nav-children mb-1 ml-4 border-l border-gray-200 pl-2 dark:border-dark-600">
                <router-link
                  v-for="child in item.children"
                  :key="child.path"
                  :to="child.path"
                  class="sidebar-link mb-0.5 py-1.5 text-sm"
                  :class="{ 'sidebar-link-active': isChildActive(child.path) }"
                  :data-tip="child.tip"
                  data-tip-side="right"
                  @click="handleMenuItemClick(child.path)"
                >
                  <component :is="child.icon" class="h-4 w-4 flex-shrink-0" />
                  <span>{{ child.label }}</span>
                </router-link>
              </div>
            </template>
            <component
              v-else
              :is="item.external ? 'a' : RouterLink"
              v-bind="item.external ? { href: item.path, target: '_blank', rel: 'noopener noreferrer' } : { to: item.path }"
              class="sidebar-link mb-1"
              :class="{ 'sidebar-link-active': !item.external && isActive(item.path), 'sidebar-link-collapsed': sidebarCollapsed, 'sidebar-link-warm': item.highlight }"
              :data-tip="sidebarCollapsed ? item.label : item.tip"
              data-tip-side="right"
              :data-tour="item.path === '/keys' ? 'sidebar-my-keys' : item.path === '/usage' ? 'sidebar-usage' : undefined"
              @click="handleMenuItemClick(item.path)"
            >
              <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
              <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
              <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ item.label }}</span>
            </component>
          </template>
        </div>
      </template>
    </nav>

    <!-- Bottom Section -->
    <div v-hover-slide="'.sidebar-link'" class="sidebar-footer mt-auto border-t border-gray-100 p-3 dark:border-dark-800">
      <!-- The portal switch sits directly above the theme toggle. -->
      <button
        v-if="isAdmin"
        id="sidebar-user-portal"
        type="button"
        @click="enterUserPortal"
        class="sidebar-link mb-2 w-full surface-control"
        :class="{ 'sidebar-link-collapsed': sidebarCollapsed }"
        :data-tip="sidebarCollapsed ? t('nav.userPortal') : t('consoleTips.nav.userPortal')"
        data-tip-side="right"
        :aria-label="t('nav.userPortal')"
      >
        <Icon name="user" size="md" class="flex-shrink-0" />
        <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ t('nav.userPortal') }}</span>
      </button>
      <button
        v-else-if="isAdminUserPortal"
        id="sidebar-back-to-admin"
        type="button"
        @click="exitToAdmin"
        class="sidebar-link mb-2 w-full surface-control"
        :class="{ 'sidebar-link-collapsed': sidebarCollapsed }"
        :data-tip="sidebarCollapsed ? t('nav.backToAdmin') : t('consoleTips.nav.backToAdmin')"
        data-tip-side="right"
        :aria-label="t('nav.backToAdmin')"
      >
        <Icon name="arrowLeft" size="md" class="flex-shrink-0" />
        <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ t('nav.backToAdmin') }}</span>
      </button>

      <!-- Theme Toggle -->
      <button
        @click="toggleTheme"
        class="sidebar-link theme-toggle mb-2 w-full surface-control"
        :class="{ 'sidebar-link-collapsed': sidebarCollapsed }"
        :data-tip="sidebarCollapsed ? (isDark ? t('nav.lightMode') : t('nav.darkMode')) : t(isDark ? 'consoleTips.nav.lightMode' : 'consoleTips.nav.darkMode')"
        data-tip-side="right"
      >
        <SunIcon v-if="isDark" class="h-5 w-5 flex-shrink-0" />
        <MoonIcon v-else class="h-5 w-5 flex-shrink-0" />
        <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{
          isDark ? t('nav.lightMode') : t('nav.darkMode')
        }}</span>
      </button>

      <!-- Collapse Button -->
      <button v-if="isDesktop"
        @click="toggleSidebar"
        class="sidebar-link w-full surface-control"
        :class="{ 'sidebar-link-collapsed': sidebarCollapsed }"
        :data-tip="sidebarCollapsed ? t('consoleTips.nav.expand') : t('consoleTips.nav.collapse')"
        data-tip-side="right"
      >
        <ChevronDoubleLeftIcon v-if="!sidebarCollapsed" class="h-5 w-5 flex-shrink-0" />
        <ChevronDoubleRightIcon v-else class="h-5 w-5 flex-shrink-0" />
        <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ t('nav.collapse') }}</span>
      </button>
    </div>
    </div>
  </aside>

  <!-- 侧栏收起时分组的子项 -->
  <Teleport to="body">
    <div
      v-if="flyout"
      ref="flyoutRef"
      class="sidebar-flyout"
      role="menu"
      :aria-label="flyout.item.label"
      :style="{ top: `${flyout.top}px`, left: `${flyout.left}px` }"
      @mouseleave="leaveFlyout"
    >
      <div class="sidebar-flyout-panel">
        <p class="sidebar-flyout-title">{{ flyout.item.label }}</p>
        <router-link
          v-for="child in flyout.item.children"
          :key="child.path"
          :to="child.path"
          role="menuitem"
          class="sidebar-link py-1.5 text-sm"
          :class="{ 'sidebar-link-active': isChildActive(child.path) }"
          @click="handleMenuItemClick(child.path); closeFlyout()"
        >
          <component :is="child.icon" class="h-4 w-4 flex-shrink-0" />
          <span>{{ child.label }}</span>
        </router-link>
      </div>
    </div>
  </Teleport>

  <!-- Mobile Overlay -->
  <transition name="fade">
    <div
      v-if="mobileVisible"
      class="sidebar-backdrop fixed inset-0 z-[35] lg:hidden surface-overlay"
      aria-hidden="true"
      @click="closeMobile"
    ></div>
  </transition>
</template>

<script setup lang="ts">
import { computed, h, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useMediaQuery } from '@vueuse/core'
import { useDialogFocus } from '@/composables/useDialogFocus'
import { useI18n } from 'vue-i18n'
import { useResellerAccess } from '@/composables/useResellerAccess'
import { useTheme } from '@/composables/useTheme'
// 侧栏图标用 GoToCC 的 Lucide 图形，悬停时播放动效。
import {
  BellIcon, CalendarCheckIcon, ChannelIcon, ChartIcon, ChevronDoubleLeftIcon, ChevronDoubleRightIcon, CogIcon, CreditCardIcon, DashboardIcon,
  FolderIcon, GiftIcon, GlobeIcon, InvoiceIcon, MoonIcon, OrderIcon, PluginIcon, PriceTagIcon, ServerIcon, ShieldIcon, SignalIcon,
  SunIcon, TicketIcon, UserCheckIcon, UsersIcon,
} from '@/components/gotocc/navIcons'
import { shopRechargeEnabled } from '@/router/walletRedirect'
import { useAdminSettingsStore, useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import VersionBadge from '@/components/common/VersionBadge.vue'
import AdminSupportUserSelector from '@/components/layout/AdminSupportUserSelector.vue'
import { sanitizeSvg } from '@/utils/sanitize'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, makeSidebarFlag } from '@/utils/featureFlags'
import Icon from '@/components/icons/Icon.vue'
import { usePortalArea } from '@/composables/usePortalArea'
import { useUserNav, type UserNavEntry } from '@/components/gotocc/nav/userNav'
import {
  adminSupportContext,
  beginSupportTransition,
  endSupportTransition,
  setAdminSupportContext
} from '@/utils/adminSupportContext'
import { ADMIN_PORTAL_HOME, USER_PORTAL_HOME } from '@/utils/portalArea'
import { vHoverSlide } from '@/components/gotocc/vHoverSlide'

interface NavItem {
  path: string
  label: string
  icon: unknown
  iconSvg?: string
  external?: boolean
  /** 暖色突出的入口（年度报告）。 */
  highlight?: boolean
  /** 悬停提示：展开时说明这一页做什么；收起时提示显示名称。 */
  tip?: string
  hideInSimpleMode?: boolean
  children?: NavItem[]
  /**
   * When true, the parent item only toggles the expand/collapse state and
   * does NOT navigate to its `path`. The `path` is purely a stable key.
   */
  expandOnly?: boolean
  /**
   * 可选的功能开关 getter。返回 false 时菜单项被隐藏；返回 undefined/true 时显示。
   * 宽容策略（undefined → 显示）避免 public settings 未加载完成时菜单闪烁消失。
   * Getter 里访问的 reactive 来源（store / composable）会被 computed 自动追踪，
   * 开关切换时菜单自动更新。
   */
  featureFlag?: () => boolean | undefined
}

// applyFeatureFlags 递归过滤掉 featureFlag() === false 的节点（含子节点）。
// 使用 `!== false` 宽容语义：undefined（设置未加载）或 true 都视为显示。
function applyFeatureFlags(items: NavItem[]): NavItem[] {
  const out: NavItem[] = []
  for (const item of items) {
    if (item.featureFlag && item.featureFlag() === false) continue
    if (item.children) {
      const children = applyFeatureFlags(item.children)
      if (item.expandOnly && children.length === 0) continue
      out.push({ ...item, children })
    } else {
      out.push(item)
    }
  }
  return out
}

const { t } = useI18n()

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()
const resellerAccess = useResellerAccess()
// 站长资格：自己的页面读自己的；管理员代看时读被代看用户的（不碰管理员自己的登录信息）。
watch(() => [authStore.user?.id, adminSupportContext.value?.userId] as const, ([, supportUser]) => {
  if (supportUser) void resellerAccess.loadViewed(supportUser).catch(() => undefined)
  else void resellerAccess.load(true).catch(() => { resellerAccess.enabled.value = false })
}, { immediate: true })
const onboardingStore = useOnboardingStore()
const adminSettingsStore = useAdminSettingsStore()

const portalArea = usePortalArea()
const isDesktop = useMediaQuery('(min-width: 1024px)')
const sidebarCollapsed = computed(() => isDesktop.value && appStore.sidebarCollapsed)
const mobileOpen = computed(() => appStore.mobileOpen)
const mobileVisible = computed(() => !isDesktop.value && mobileOpen.value)
const sidebarRef = ref<HTMLElement | null>(null)
useDialogFocus(() => mobileVisible.value, sidebarRef, closeMobile)
watch(isDesktop, desktop => { if (desktop) closeMobile() })
const isAdmin = computed(() => authStore.isAdmin && portalArea.value === 'admin')
const isAdminUserPortal = computed(() => authStore.isAdmin && portalArea.value === 'user')
watch(() => route.fullPath, () => {
  closeMobile()
})
const sidebarNavRef = ref<HTMLElement | null>(null)
const { isDark, toggleTheme } = useTheme()

const homePath = computed(() => (isAdmin.value ? ADMIN_PORTAL_HOME : USER_PORTAL_HOME))

// Per-group expand/collapse overrides. A group with no entry follows the
// automatic behavior (expanded while the active route is one of its children);
// a chevron click records the user's choice, which wins over the automatic
// state so an active group can still be collapsed manually.
const groupExpandOverrides = ref<Map<string, boolean>>(new Map())

// Site settings from appStore (cached, no flicker)
const siteName = computed(() => appStore.siteName)
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

// SVG Icon Components
const ChevronDownIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'm19.5 8.25-7.5 7.5-7.5-7.5'
        })
      ]
    )
}

// Public-settings flags go through the registry in utils/featureFlags.ts,
// which handles the opt-in vs opt-out fallback when settings haven't loaded
// yet. Admin-only flags (not in public settings) stay inline below.
const flagChannelMonitor = makeSidebarFlag(FeatureFlags.channelMonitor)
const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)
const flagAffiliate = makeSidebarFlag(FeatureFlags.affiliate)
const flagPromoCode = makeSidebarFlag(FeatureFlags.promoCode)
const flagRiskControl = makeSidebarFlag(FeatureFlags.riskControl)
const flagQualityInspection = makeSidebarFlag(FeatureFlags.qualityInspection)
const flagGlobalIpAccessControl = makeSidebarFlag(FeatureFlags.globalIpAccessControl)
const flagPluginManagement = makeSidebarFlag(FeatureFlags.pluginManagement)
const flagOpsMonitoring = () => adminSettingsStore.opsMonitoringEnabled
const flagAdminPayment = () => adminSettingsStore.paymentEnabled
const flagTeam = () => appStore.cachedPublicSettings?.team_enabled !== false

interface NavSection {
  key: string
  title: string
  items: NavItem[]
}

// 用户端的个人导航取自共用页面清单（components/gotocc/nav/userNav.ts），分开始、使用、账户三段；
// 显示条件（功能开关、站长客户、简易模式、管理员代看）都在清单里判断，代看时路径换成协助视图。
const userNav = useUserNav()
function toNavItem(entry: UserNavEntry): NavItem {
  return {
    path: entry.external ? entry.path : userNav.to(entry.path),
    label: entry.title,
    icon: entry.icon ?? null,
    iconSvg: entry.iconSvg,
    external: entry.external,
    highlight: entry.highlight,
    tip: entry.tip,
    expandOnly: entry.children ? true : undefined,
    children: entry.children?.map(toNavItem),
  }
}

// User navigation sections (regular users and administrators in the user portal).
const userNavSections = computed((): NavSection[] => userNav.sections.value.map(section => ({
  key: section.key,
  title: section.title,
  items: section.entries.map(toNavItem),
})))

const customMenuItemsForAdmin = computed(() => {
  return adminSettingsStore.customMenuItems
    .filter((item) => item.visibility === 'admin')
    .sort((a, b) => a.sort_order - b.sort_order)
})

// Admin navigation items
const adminNavItems = computed((): NavItem[] => {
  const monitor: NavItem = {
    path: '/admin/channels/monitor', label: t('nav.channelMonitor'), icon: SignalIcon, tip: t('admin.channelMonitor.description'), featureFlag: flagChannelMonitor
  }
  const invoice: NavItem = { path: '/admin/orders/invoices', label: t('nav.invoiceManagement'), icon: InvoiceIcon, tip: t('consoleTips.nav.invoiceManagement') }
  const baseItems: NavItem[] = [
    { path: '/admin/dashboard', label: t('nav.dashboard'), icon: DashboardIcon, tip: t('admin.dashboard.description') },
    { path: '/admin/ops', label: t('nav.ops'), icon: ChartIcon, tip: t('admin.ops.description'), featureFlag: flagOpsMonitoring },
    { path: '/admin/users', label: t('nav.users'), icon: UsersIcon, tip: t('admin.users.description'), hideInSimpleMode: true },
    { path: '/admin/teams', label: t('nav.teams'), icon: UsersIcon, tip: t('team.adminDescription'), hideInSimpleMode: true, featureFlag: flagTeam },
    { path: '/admin/groups', label: t('nav.groups'), icon: FolderIcon, tip: t('admin.groups.description') },
    {
      path: '/admin/channels',
      label: t('nav.channelManagement'),
      icon: ChannelIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      children: [
        { path: '/admin/channels/pricing', label: t('nav.channelPricing'), icon: PriceTagIcon, tip: t('admin.channels.description') },
        monitor,
      ],
    },
    // 「仅充值」站点连管理端的「订阅管理」入口也一并收起（路由本身不拦截）。
    { path: '/admin/subscriptions', label: t('nav.subscriptions'), icon: CreditCardIcon, tip: t('admin.subscriptions.description'), hideInSimpleMode: true, featureFlag: flagSubscription },
    { path: '/admin/accounts', label: t('nav.accounts'), icon: GlobeIcon, tip: t('admin.accounts.description') },
    { path: '/admin/quality-inspection', label: t('nav.qualityInspection'), icon: ShieldIcon, tip: t('admin.qualityInspection.subtitle'), featureFlag: flagQualityInspection },
    { path: '/admin/plugins', label: t('nav.plugins'), icon: PluginIcon, tip: t('admin.plugins.description'), featureFlag: flagPluginManagement },
    { path: '/admin/announcements', label: t('nav.announcements'), icon: BellIcon, tip: t('admin.announcements.description') },
    { path: '/admin/proxies', label: t('nav.proxies'), icon: ServerIcon, tip: t('admin.proxies.description') },
    {
      path: '/admin/security-audit',
      label: t('nav.securityAudit'),
      icon: ShieldIcon,
      expandOnly: true,
      children: [
        { path: '/admin/risk-control', label: t('nav.contentModeration'), icon: ShieldIcon, tip: t('admin.riskControl.description'), featureFlag: flagRiskControl },
        { path: '/admin/ip-access-control', label: t('nav.ipAccessControl'), icon: ShieldIcon, tip: t('admin.ipAccessControl.description'), featureFlag: flagGlobalIpAccessControl },
      ],
    },
    { path: '/admin/redeem', label: t('nav.redeemCodes'), icon: TicketIcon, tip: t('admin.redeem.description'), hideInSimpleMode: true },
    { path: '/admin/promo-codes', label: t('nav.promoCodes'), icon: GiftIcon, tip: t('admin.promo.description'), hideInSimpleMode: true, featureFlag: flagPromoCode },
    { path: '/admin/checkin', label: t('nav.checkin'), icon: CalendarCheckIcon, tip: t('checkin.admin.description') },
    { path: '/admin/reusable-invitation-codes', label: t('nav.reusableInvitationCodes'), icon: TicketIcon, tip: t('admin.reusableInvitationCodes.description'), hideInSimpleMode: true },
    {
      path: '/admin/affiliates',
      label: t('nav.affiliateManagement'),
      icon: UsersIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAffiliate,
      children: [
        { path: '/admin/agents', label: t('nav.agentApplications'), icon: UserCheckIcon, tip: t('admin.agents.description') },
        { path: '/admin/affiliates/invites', label: t('nav.affiliateInviteRecords'), icon: UsersIcon, tip: t('admin.affiliates.invitesDescription') },
        { path: '/admin/affiliates/rebates', label: t('nav.affiliateRebateRecords'), icon: OrderIcon, tip: t('admin.affiliates.rebatesDescription') },
        { path: '/admin/affiliates/transfers', label: t('nav.affiliateTransferRecords'), icon: CreditCardIcon, tip: t('admin.affiliates.transfersDescription') },
      ],
    },
    {
      path: '/admin/orders',
      label: t('nav.orderManagement'),
      icon: OrderIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAdminPayment,
      children: [
        { path: '/admin/orders/dashboard', label: t('nav.paymentDashboard'), icon: ChartIcon, tip: t('consoleTips.nav.paymentDashboard') },
        { path: '/admin/orders', label: t('nav.orderManagement'), icon: OrderIcon, tip: t('consoleTips.nav.orderManagement') },
        { path: '/admin/orders/plans', label: t('nav.paymentPlans'), icon: CreditCardIcon, tip: t('consoleTips.nav.paymentPlans') },
        invoice,
      ],
    },
    ...(!flagAdminPayment() && shopRechargeEnabled(appStore.cachedPublicSettings) ? [{ ...invoice, hideInSimpleMode: true }] : []),
    { path: '/admin/usage', label: t('nav.usage'), icon: ChartIcon, tip: t('admin.usage.description') },
    { path: '/admin/audit-logs', label: t('nav.auditLogs'), icon: ShieldIcon, tip: t('admin.audit.description'), hideInSimpleMode: true }
  ]

  const visible = applyFeatureFlags(baseItems)

  // 简易模式保留监控配置，不展开渠道定价、订阅等完整管理菜单。
  if (authStore.isSimpleMode) {
    const filtered = visible.filter(item => !item.hideInSimpleMode)
    if (flagChannelMonitor()) filtered.push(monitor)
    filtered.push({ path: '/admin/settings', label: t('nav.settings'), icon: CogIcon, tip: t('admin.settings.description') })
    for (const cm of customMenuItemsForAdmin.value) {
      filtered.push({ path: `/custom/${cm.id}`, label: cm.label, icon: null, iconSvg: cm.icon_svg })
    }
    return filtered
  }

  visible.push({ path: '/admin/settings', label: t('nav.settings'), icon: CogIcon, tip: t('admin.settings.description') })
  for (const cm of customMenuItemsForAdmin.value) {
    visible.push({ path: `/custom/${cm.id}`, label: cm.label, icon: null, iconSvg: cm.icon_svg })
  }
  return visible
})

function toggleSidebar() {
  appStore.toggleSidebar()
}

function closeMobile() {
  appStore.setMobileOpen(false)
}

// The console entry always starts from the administrator's own dashboard, even
// after a previous assistance session. Clearing the target here also drops any
// stale context that could redirect the personal route back to another account.
function enterUserPortal() {
  closeMobile()
  setAdminSupportContext(null)
  void router.push(USER_PORTAL_HOME)
}

async function exitToAdmin() {
  closeMobile()
  beginSupportTransition()
  try {
    await router.push(ADMIN_PORTAL_HOME)
  } finally {
    endSupportTransition()
  }
}

function handleMenuItemClick(itemPath: string) {
  if (mobileOpen.value) {
    closeMobile()
  }

  // Map paths to tour selectors
  const pathToSelector: Record<string, string> = {
    '/admin/groups': '#sidebar-group-manage',
    '/admin/accounts': '#sidebar-channel-manage',
    '/keys': '[data-tour="sidebar-my-keys"]'
  }

  const selector = pathToSelector[itemPath]
  if (selector && onboardingStore.isCurrentStep(selector)) {
    onboardingStore.nextStep(500)
  }
}

// 导航 path 可带查询串（模型广场），选中态只比较路径部分。
function routePathOf(path: string): string {
  return path.split('?')[0]
}

function isActive(path: string): boolean {
  const target = routePathOf(path)
  return route.path === target || route.path.startsWith(target + '/')
}

// 分组的子项：path 带查询串时（充值与订阅的各选项卡是 /wallet?tab=…），查询参数也对上才算选中。
function isChildActive(path: string): boolean {
  const query = path.split('?')[1]
  return isActive(path) && (!query || [...new URLSearchParams(query)].every(([key, value]) => route.query[key] === value))
}

function isGroupActive(item: NavItem): boolean {
  if (!item.children) return false
  return item.children.some(child => isActive(child.path))
}

function isGroupExpanded(item: NavItem): boolean {
  const override = groupExpandOverrides.value.get(item.path)
  if (override !== undefined) return override
  return isGroupActive(item)
}

function toggleGroup(item: NavItem) {
  groupExpandOverrides.value.set(item.path, !isGroupExpanded(item))
}

// 侧栏收起时，分组的子项在右侧弹出：悬停或点击分组打开，指针移出分组和弹出层、点别处或按 Esc 收起。
const flyout = ref<{ item: NavItem; top: number; left: number } | null>(null)
const flyoutRef = ref<HTMLElement | null>(null)
function openFlyout(item: NavItem, event: Event) {
  if (!sidebarCollapsed.value) return
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
  flyout.value = { item, top: rect.top, left: rect.right }
}
function leaveFlyout(event: MouseEvent) {
  const next = event.relatedTarget as Node | null
  if (next && (flyoutRef.value?.contains(next) || (next as Element).closest?.('[data-flyout-group]'))) return
  flyout.value = null
}
function closeFlyout() {
  flyout.value = null
}
watch(sidebarCollapsed, closeFlyout)
watch(() => route.fullPath, closeFlyout)
function onFlyoutOutside(event: PointerEvent) {
  const target = event.target as Element
  if (flyout.value && !flyoutRef.value?.contains(target) && !target.closest('[data-flyout-group]')) closeFlyout()
}
function onFlyoutKey(event: KeyboardEvent) {
  if (event.key === 'Escape') closeFlyout()
}

/**
 * Click handler for collapsible parent items.
 * - When sidebar is collapsed: open the flyout with the children.
 * - When `expandOnly` is true: only toggle expand state.
 * - Otherwise (default, e.g. /admin/orders): navigate to the parent path
 *   (router-link semantics) and ensure the group is expanded.
 */
function handleGroupClick(item: NavItem, event: Event) {
  if (sidebarCollapsed.value) {
    if (flyout.value?.item.path === item.path) closeFlyout()
    else openFlyout(item, event)
    return
  }
  if (item.expandOnly) {
    toggleGroup(item)
    return
  }
  // Push to path and ensure expanded
  if (route.path !== item.path) {
    router.push(item.path)
  }
  groupExpandOverrides.value.set(item.path, true)
}

// Fetch admin settings (for feature-gated nav items like Ops).
watch(
  () => authStore.isAdmin,
  (v) => {
    if (v) {
      adminSettingsStore.fetch()
    }
  },
  { immediate: true }
)

onMounted(() => {
  document.addEventListener('pointerdown', onFlyoutOutside, true)
  document.addEventListener('keydown', onFlyoutKey)
  if (authStore.isAdmin) {
    adminSettingsStore.fetch()
  }
  // Restore sidebar scroll position after route change re-mounts the component
  if (appStore.sidebarScrollTop > 0 && sidebarNavRef.value) {
    void nextTick(() => {
      if (sidebarNavRef.value) {
        sidebarNavRef.value.scrollTop = appStore.sidebarScrollTop
      }
    })
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onFlyoutOutside, true)
  document.removeEventListener('keydown', onFlyoutKey)
  if (sidebarNavRef.value) {
    appStore.sidebarScrollTop = sidebarNavRef.value.scrollTop
  }
})
</script>

<style scoped>
.sidebar-logo {
  flex: 0 0 2.25rem;
  min-width: 2.25rem;
}

.sidebar-header-collapsed {
  gap: 0;
  padding-left: 1.125rem;
  padding-right: 1.125rem;
}

.sidebar-brand {
  min-width: 0;
  flex: 1 1 auto;
  white-space: nowrap;
  transition:
    max-width 0.22s ease,
    opacity 0.14s ease,
    transform 0.14s ease;
  max-width: 12rem;
}

.sidebar-brand-collapsed {
  max-width: 0;
  overflow: hidden;
  opacity: 0;
  transform: translateX(-4px);
  pointer-events: none;
}

.sidebar-brand-title {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sidebar-link-collapsed {
  gap: 0;
  padding-left: 0.875rem;
  padding-right: 0.875rem;
}

.sidebar-section-title {
  position: relative;
  display: flex;
  align-items: center;
  min-height: 1.25rem;
  overflow: hidden;
  white-space: nowrap;
}

.sidebar-section-title-text {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition:
    opacity 0.16s ease,
    transform 0.16s ease;
}

.sidebar-section-title::after {
  content: '';
  position: absolute;
  left: 0.75rem;
  right: 0.75rem;
  top: 50%;
  height: 1px;
  background: rgb(229 231 235);
  opacity: 0;
  transform: translateY(-50%);
  transition: opacity 0.18s ease;
}

.dark .sidebar-section-title::after {
  background: rgb(55 65 81);
}

.sidebar-section-title-text-collapsed {
  opacity: 0;
  transform: translateX(-4px);
}

.sidebar-section-title-collapsed::after {
  opacity: 1;
  transition-delay: 0.08s;
}

/* 用户端段标题：小号字、宽字距；第一段之外上方留出段间距。 */
.user-nav-section + .user-nav-section {
  margin-top: 0.75rem;
}

.user-nav-section-title {
  margin-bottom: 0.25rem;
  padding: 0 0.75rem;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
  color: var(--surface-muted);
}

.sidebar-label {
  display: block;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition:
    max-width 0.2s ease,
    opacity 0.12s ease,
    transform 0.12s ease;
  max-width: 12rem;
}

.sidebar-label-flex {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.sidebar-label-collapsed {
  max-width: 0;
  opacity: 0;
  transform: translateX(-4px);
  pointer-events: none;
}

/* 年度报告入口：清新淡紫到青绿的柔和渐变。 */
.sidebar-link-warm {
  font-weight: 600;
  color: #4a3ea6;
  background-image: linear-gradient(96deg, rgb(186 176 250 / 38%), rgb(148 232 218 / 38%));
}
.sidebar-link-warm:hover { color: #382c8c; }
.dark .sidebar-link-warm {
  color: #d6ceff;
  background-image: linear-gradient(96deg, rgb(124 106 230 / 32%), rgb(42 179 157 / 30%));
}
.dark .sidebar-link-warm:hover { color: #eef2ff; }

/* Custom SVG icon in sidebar: constrain size without overriding uploaded SVG colors */
.sidebar-svg-icon {
  color: currentColor;
}

.sidebar-svg-icon :deep(svg) {
  display: block;
  width: 1.25rem;
  height: 1.25rem;
}

/* 收起侧栏时分组的弹出子项：贴着分组右边，左侧留一段透明边，指针从分组移过来不会断开。 */
.sidebar-flyout {
  position: fixed;
  z-index: 60;
  padding-left: 8px;
}
.sidebar-flyout-panel {
  display: flex;
  min-width: 11rem;
  flex-direction: column;
  gap: 2px;
  padding: 6px;
  border: 1px solid var(--surface-edge);
  border-radius: var(--surface-radius-card);
  background-color: var(--surface-panel);
  box-shadow: var(--surface-shadow);
}
.sidebar-flyout-title {
  padding: 4px 10px 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--surface-muted);
}
.sidebar-flyout .sidebar-link {
  min-height: 36px;
  border-radius: var(--surface-radius-control);
  color: var(--surface-muted);
}
.sidebar-flyout .sidebar-link:is(:hover, :focus-visible),
.sidebar-flyout .sidebar-link-active {
  background-color: var(--surface-hover);
  color: var(--surface-text);
}
.sidebar-flyout .sidebar-link-active {
  font-weight: 600;
}
</style>

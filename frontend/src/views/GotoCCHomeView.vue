<template>
  <!-- Custom Home Content: Full Page Mode -->
  <div v-if="homeContent" class="min-h-screen">
    <!-- iframe mode -->
    <iframe
      v-if="isHomeContentUrl"
      :src="homeContent.trim()"
      class="h-screen w-full border-0"
      allowfullscreen
    ></iframe>
    <!-- HTML mode - SECURITY: homeContent is admin-only setting, XSS risk is acceptable -->
    <div v-else v-html="homeContent"></div>
  </div>

  <!-- 默认首页：与控制台共用流动背景、实底加框顶栏、暖色半透明纸面与卡片柔光 -->
  <div v-else v-glow data-testid="gotocc-home" class="gc-scene-root min-h-screen">
    <SceneBackdrop />

    <div class="gc-home-stage relative z-10 flex min-h-screen flex-col gap-[var(--frame-gap)] p-[var(--frame-gap)]">
      <!-- 顶部悬浮框：与控制台顶栏一致的材质与动效图标入口 -->
      <header class="gc-home-header gc-floating-bar sticky top-[var(--frame-gap)] z-30 mx-auto w-full max-w-7xl px-3 py-2 sm:px-5">
        <nav class="flex min-h-[44px] items-center justify-between gap-2 sm:gap-4">
          <router-link to="/home" class="flex min-w-0 items-center gap-2.5">
            <span
              data-vt-role="brand-logo"
              class="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-lg shadow-glow"
            >
              <img :src="siteLogo || '/logo.png'" alt="Logo" class="h-full w-full object-contain" />
            </span>
            <span
              data-vt-role="brand-name"
              class="truncate text-sm font-semibold tracking-tight text-gray-900 dark:text-white sm:text-base"
            >
              {{ siteName }}
            </span>
          </router-link>

          <div class="gc-header-responsive flex shrink-0 items-center gap-0.5 sm:gap-1.5">
            <router-link
              v-if="showModelPlazaEntry"
              to="/model-plaza"
              class="header-nav-link gc-hide-below-lg"
              :data-tip="t('home.nav.models')"
              data-tip-side="bottom"
            >
              <ModelPlazaIcon />
              <span class="header-nav-label">{{ t('home.nav.models') }}</span>
            </router-link>
            <a
              v-if="docUrl"
              :href="docUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="header-nav-link gc-hide-below-sm"
              :data-tip="t('home.docs')"
              data-tip-side="bottom"
            >
              <DocsIcon />
              <span class="header-nav-label">{{ t('home.docs') }}</span>
            </a>

            <GotoCCLocaleMenu />

            <button
              type="button"
              class="header-nav-link"
              :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
              :aria-label="isDark ? t('home.switchToLight') : t('home.switchToDark')"
              :data-tip="isDark ? t('home.switchToLight') : t('home.switchToDark')"
              data-tip-side="bottom"
              @click="toggleTheme"
            >
              <SunIcon v-if="isDark" />
              <MoonIcon v-else />
            </button>

            <router-link
              v-if="isAuthenticated"
              :to="dashboardPath"
              data-vt-cta="header"
              class="gc-brand-btn ml-1 inline-flex h-9 shrink-0 items-center gap-1.5 whitespace-nowrap px-3 text-xs font-semibold sm:text-sm"
              @click="onCtaClick"
            >
              <span class="flex h-5 w-5 items-center justify-center rounded-full bg-white/20 text-[10px] font-semibold text-white">
                {{ userInitial }}
              </span>
              {{ t('home.dashboard') }}
            </router-link>
            <template v-else>
              <router-link
                v-if="registrationEnabled"
                to="/register"
                data-vt-cta="header-register"
                class="gc-bar-link gc-hide-below-md shrink-0 whitespace-nowrap"
                @click="onCtaClick"
              >
                {{ t('auth.signUp') }}
              </router-link>
              <router-link
                to="/login"
                data-vt-cta="header"
                class="gc-brand-btn ml-1 inline-flex h-9 shrink-0 items-center justify-center whitespace-nowrap px-4 text-xs font-semibold sm:text-sm"
                @click="onCtaClick"
              >
                {{ t('home.login') }}
              </router-link>
            </template>
          </div>
        </nav>
      </header>

      <!-- 主内容纸面：与控制台 .app-main 同一套圆角、暖色半透明底与投影 -->
      <main ref="homeMainRef" class="gc-home-paper mx-auto w-full max-w-7xl flex-1 px-4 py-10 sm:px-8 sm:py-14 lg:px-12 lg:py-16">
        <!-- 英雄区与指标卡：背后铺设实时点阵地球与全球请求光弧 -->
        <div class="gc-hero-band -mx-4 -mt-10 px-4 pb-4 pt-10 sm:-mx-8 sm:-mt-14 sm:px-8 sm:pt-14 lg:-mx-12 lg:-mt-16 lg:px-12 lg:pt-16">
          <HeroWorldCanvas :is-dark="isDark" />

          <section class="relative z-10 mx-auto max-w-4xl text-center">
            <h1 class="mx-auto flex max-w-4xl flex-wrap items-baseline justify-center gap-x-[0.22em] text-3xl font-bold leading-[1.18] tracking-tight text-gray-950 dark:text-white sm:text-5xl md:text-6xl">
              <span>{{ t('home.heroTitlePrefix') }}</span>
              <HeroModelWordmark />
            </h1>
            <p class="mx-auto mt-5 max-w-2xl text-base leading-7 surface-muted sm:text-lg sm:leading-8">
              {{ homeHeroSubtitle }}
            </p>

            <div class="mt-8 flex flex-col items-center justify-center gap-3 sm:flex-row">
              <router-link
                :to="isAuthenticated ? dashboardPath : '/login'"
                data-vt-cta="hero"
                class="gc-brand-btn inline-flex min-h-[44px] w-full min-w-[184px] items-center justify-center gap-2 whitespace-nowrap px-6 py-2.5 text-sm font-semibold sm:w-auto"
                @click="onCtaClick"
              >
                {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}
                <Icon name="arrowRight" size="sm" :stroke-width="2" />
              </router-link>
              <router-link
                v-if="showModelPlazaEntry"
                to="/model-plaza"
                class="btn btn-secondary inline-flex min-h-[44px] w-full min-w-[184px] items-center justify-center gap-2 whitespace-nowrap px-6 py-2.5 text-sm font-semibold sm:w-auto"
              >
                {{ t('home.exploreMarketplace') }}
                <span class="relative flex h-5 w-5 items-center justify-center overflow-hidden">
                  <Transition name="home-marketplace-icon" mode="out-in">
                    <ProviderIcon
                      v-if="homeMarketplaceButtonBrand"
                      :key="homeMarketplaceButtonBrand"
                      :brand="homeMarketplaceButtonBrand"
                      size="18px"
                    />
                    <Icon v-else key="marketplace-fallback" name="sparkles" size="sm" class="text-primary-500" />
                  </Transition>
                </span>
              </router-link>
            </div>
          </section>

          <!-- 数据统计卡：实底指标卡 + 滚轮数字，入场与悬停时各位数字从左到右错峰滚动 -->
          <section class="relative z-10 mx-auto mt-10 grid max-w-5xl grid-cols-2 gap-3 sm:gap-4 lg:mt-14 lg:grid-cols-4">
            <div
              v-for="(card, idx) in homeStatsCards"
              :key="card.key"
              data-glow
              class="gc-home-stat min-w-0 p-3.5 text-left sm:p-5"
              @mouseenter="triggerStatFlip(card.key)"
            >
              <div class="flex items-center gap-2">
                <span class="flex h-7 w-7 shrink-0 items-center justify-center rounded-md" :class="card.iconWrapClass">
                  <Icon :name="card.icon" size="xs" :class="card.iconClass" />
                </span>
                <p class="truncate text-xs font-medium surface-muted">{{ card.label }}</p>
              </div>
              <div class="mt-3 flex min-h-[34px] items-center sm:min-h-[40px]">
                <RollingStatValue
                  :value="card.value"
                  :loading="card.loading"
                  :card-index="idx"
                  :trigger-key="statHoverCounts[card.key]"
                />
              </div>
            </div>
          </section>
          <p v-if="homeStatsError" class="relative z-10 mt-3 text-center text-xs surface-muted">
            {{ t('home.stats.unavailable') }}
          </p>
        </div>

        <!-- 特性卡：实底加框 + 跟随柔光 + 四组克制实时动态插图，整张卡通过 .home-feature-link::after 可点 -->
        <section class="mt-10 grid gap-4 sm:grid-cols-2 sm:gap-5 xl:grid-cols-4">
          <article
            data-glow
            data-reveal
            :style="{ '--gc-home-reveal-delay': `${0 * cardStaggerMs}ms` }"
            class="gc-home-reveal home-feature-card gc-home-card gc-home-card-lift group relative isolate flex flex-col overflow-hidden"
            @pointerenter="orbitHovered = true"
            @pointerleave="orbitHovered = false"
          >
            <div class="gc-home-inset relative h-44 shrink-0 overflow-hidden border-b">
              <FeatureOrbitArt :site-logo="siteLogo" :hovered="orbitHovered" />
            </div>
            <div class="flex flex-1 flex-col p-5">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('home.features.unifiedGateway') }}
              </h2>
              <p class="mt-2 text-sm leading-6 surface-muted">
                {{ t('home.features.unifiedGatewayDesc') }}
              </p>
              <router-link v-if="showModelPlazaEntry" to="/model-plaza" class="home-feature-link text-link mt-auto inline-flex items-center gap-1 self-start pt-4 text-sm font-medium">
                {{ t('home.features.browseAll') }}
                <Icon name="arrowRight" size="xs" />
              </router-link>
            </div>
          </article>

          <article
            data-glow
            data-reveal
            :style="{ '--gc-home-reveal-delay': `${1 * cardStaggerMs}ms` }"
            class="gc-home-reveal home-feature-card gc-home-card gc-home-card-lift group relative isolate flex flex-col overflow-hidden"
          >
            <div class="gc-home-inset relative h-44 shrink-0 overflow-hidden border-b">
              <FeatureRoutingArt />
            </div>
            <div class="flex flex-1 flex-col p-5">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('home.features.multiAccount') }}
              </h2>
              <p class="mt-2 text-sm leading-6 surface-muted">
                {{ t('home.features.multiAccountDesc') }}
              </p>
              <router-link
                :to="isAuthenticated ? dashboardPath : '/login'"
                class="home-feature-link text-link mt-auto inline-flex items-center gap-1 self-start pt-4 text-sm font-medium"
                @click="onCtaClick"
              >
                {{ t('home.features.learnMore') }}
                <Icon name="arrowRight" size="xs" />
              </router-link>
            </div>
          </article>

          <article
            data-glow
            data-reveal
            :style="{ '--gc-home-reveal-delay': `${2 * cardStaggerMs}ms` }"
            class="gc-home-reveal home-feature-card gc-home-card gc-home-card-lift group relative isolate flex flex-col overflow-hidden"
          >
            <div class="gc-home-inset relative h-44 shrink-0 overflow-hidden border-b">
              <FeatureBillingArt />
            </div>
            <div class="flex flex-1 flex-col p-5">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('home.features.balanceQuota') }}
              </h2>
              <p class="mt-2 text-sm leading-6 surface-muted">
                {{ t('home.features.balanceQuotaDesc') }}
              </p>
              <router-link
                :to="isAuthenticated ? dashboardPath : '/login'"
                class="home-feature-link text-link mt-auto inline-flex items-center gap-1 self-start pt-4 text-sm font-medium"
                @click="onCtaClick"
              >
                {{ t('home.features.viewUsage') }}
                <Icon name="arrowRight" size="xs" />
              </router-link>
            </div>
          </article>

          <article
            data-glow
            data-reveal
            :style="{ '--gc-home-reveal-delay': `${3 * cardStaggerMs}ms` }"
            class="gc-home-reveal home-feature-card gc-home-card gc-home-card-lift group relative isolate flex flex-col overflow-hidden"
          >
            <div class="gc-home-inset relative h-44 shrink-0 overflow-hidden border-b">
              <FeatureProtocolArt />
            </div>
            <div class="flex flex-1 flex-col p-5">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('home.features.dataPolicies') }}
              </h2>
              <p class="mt-2 text-sm leading-6 surface-muted">
                {{ t('home.features.dataPoliciesDesc') }}
              </p>
              <a
                v-if="docUrl"
                :href="docUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="home-feature-link text-link mt-auto inline-flex items-center gap-1 self-start pt-4 text-sm font-medium"
              >
                {{ t('home.docs') }}
                <Icon name="externalLink" size="xs" />
              </a>
            </div>
          </article>
        </section>

        <!-- 模型环带：浅色长带斜贴在纸面上、两头到纸面边缘，上面滚动各家模型的原色 logo 和名字 -->
        <div class="-mx-4 mt-10 sm:-mx-8 lg:-mx-12">
          <ModelRibbon />
        </div>

        <!-- 底部行动召唤区：不加框，直接放在纸面上 -->
        <section data-reveal class="gc-home-reveal mx-auto mt-12 px-2 pb-4 pt-6 text-center sm:mt-14">
          <h2 class="text-2xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-3xl">
            {{ t('home.cta.title') }}
          </h2>
          <p class="mx-auto mt-3 max-w-xl text-sm leading-7 surface-muted sm:text-base">
            {{ t('home.cta.description') }}
          </p>
          <div class="mt-7 flex flex-col items-center justify-center gap-3 sm:flex-row">
            <router-link
              :to="isAuthenticated ? dashboardPath : '/login'"
              data-vt-cta="bottom"
              class="gc-brand-btn inline-flex min-h-[44px] w-full min-w-[184px] items-center justify-center gap-2 whitespace-nowrap px-8 py-2.5 text-sm font-semibold sm:w-auto"
              @click="onCtaClick"
            >
              {{ isAuthenticated ? t('home.goToDashboard') : t('home.cta.button') }}
              <Icon name="arrowRight" size="sm" :stroke-width="2" />
            </router-link>
          </div>
        </section>
      </main>

      <!-- 底部悬浮框 -->
      <footer class="gc-home-footer gc-floating-bar mx-auto w-full max-w-7xl px-5 py-8 sm:px-8">
        <div class="grid grid-cols-2 gap-x-8 gap-y-8 sm:grid-cols-3 lg:flex lg:justify-between lg:gap-8">
          <!-- Brand -->
          <div class="col-span-2 sm:col-span-3 lg:col-auto lg:max-w-[260px] lg:shrink-0">
            <div class="flex items-center gap-2.5">
              <span class="flex h-8 w-8 shrink-0 items-center justify-center overflow-hidden rounded-lg shadow-sm">
                <img :src="siteLogo || '/logo.png'" alt="Logo" class="h-full w-full object-contain" />
              </span>
              <span class="text-sm font-semibold text-gray-950 dark:text-white">{{ siteName }}</span>
            </div>
            <p class="mt-3 text-xs surface-muted">
              &copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}
            </p>
            <p
              v-for="(line, index) in footerTextLines"
              :key="index"
              class="mt-1 text-xs surface-muted"
            >
              {{ line }}
            </p>
          </div>

          <!-- Link columns -->
          <div v-for="column in footerColumns" :key="column.title" class="lg:min-w-[140px]">
            <h3 class="text-sm font-semibold text-gray-950 dark:text-white">{{ column.title }}</h3>
            <ul class="mt-3 space-y-2">
              <li v-for="link in column.links" :key="link.label">
                <router-link
                  v-if="link.url.startsWith('/')"
                  :to="link.url"
                  class="text-link text-sm surface-muted"
                >
                  {{ link.label }}
                </router-link>
                <a
                  v-else
                  :href="link.url"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-link text-sm surface-muted"
                >
                  {{ link.label }}
                </a>
              </li>
            </ul>
          </div>
        </div>
      </footer>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import GotoCCLocaleMenu from '@/components/gotocc/GotoCCLocaleMenu.vue'
import { DocsIcon, ModelPlazaIcon, MoonIcon, SunIcon } from '@/components/gotocc/navIcons'
import SceneBackdrop from '@/components/gotocc/motion/SceneBackdrop.vue'
import HeroWorldCanvas from '@/components/gotocc/home/HeroWorldCanvas.vue'
import HeroModelWordmark from '@/components/gotocc/home/HeroModelWordmark.vue'
import RollingStatValue from '@/components/gotocc/home/RollingStatValue.vue'
import FeatureOrbitArt from '@/components/gotocc/home/FeatureOrbitArt.vue'
import FeatureRoutingArt from '@/components/gotocc/home/FeatureRoutingArt.vue'
import FeatureBillingArt from '@/components/gotocc/home/FeatureBillingArt.vue'
import FeatureProtocolArt from '@/components/gotocc/home/FeatureProtocolArt.vue'
import ModelRibbon from '@/components/gotocc/home/ModelRibbon.vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'
import { markHomeCtaTrigger } from '@/components/gotocc/motion/routeTransition'
import { vGlow } from '@/components/gotocc/vGlow'
import ProviderIcon from '@/components/common/ProviderIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { useProductAppearance } from '@/composables/useProductAppearance'
import { useTheme } from '@/composables/useTheme'
import { getHomepageModelPlaza, getHomepageStats, type HomepageStats } from '@/api/home'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import { sanitizeUrl } from '@/utils/url'
import navigationLinks from '../../../navigation-links.json'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import {
  providerBrandDisplayName,
  providerBrandFilterKey,
  resolveProviderBrandKey,
} from '@/utils/providerBrand'

type HomeStatsKey = 'today-tokens' | 'total-tokens' | 'total-users' | 'supported-models'
type HomeStatsIcon = 'bolt' | 'database' | 'users' | 'grid'
type HomeStatFormat = 'compact' | 'number'

interface HomeProviderCategory {
  key: string
  label: string
  iconBrand: string
}

interface HomeProviderSummary extends HomeProviderCategory {
  sortOrder: number
  firstIndex: number
}

interface HomeStatsCard {
  key: HomeStatsKey
  label: string
  value: string
  loading: boolean
  icon: HomeStatsIcon
  iconWrapClass: string
  iconClass: string
}

interface HomeMarketplaceModel {
  id: string
  display_name: string
}

interface HomeMarketplaceGroup {
  id: number
  name: string
  display_brand?: string
  platform: string
  sort_order?: number
  models: HomeMarketplaceModel[]
}

function adaptPlazaGroup(group: ModelPlazaGroup): HomeMarketplaceGroup {
  return {
    id: group.id,
    name: group.name,
    display_brand: group.name,
    platform: group.platform,
    sort_order: group.id,
    models: group.models.map((model) => ({ id: model.name, display_name: model.name })),
  }
}

const { t, locale } = useI18n()

const authStore = useAuthStore()
const appStore = useAppStore()

// 站点设置直接读取已注入或已缓存的公开配置。
const siteName = computed(() => {
  const configuredName = (appStore.cachedPublicSettings?.site_name || appStore.siteName || '').trim()
  return configuredName && configuredName !== 'Sub2API Plus' ? configuredName : 'GotoCC'
})
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const registrationEnabled = computed(() => appStore.cachedPublicSettings?.registration_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const currentLanguage = computed(() => String(locale.value).toLowerCase().startsWith('zh') ? 'zh' : 'en')
const numberLocale = computed(() => currentLanguage.value === 'zh' ? 'zh-CN' : 'en-US')
const homeHeroSubtitle = computed(() =>
  appStore.cachedPublicSettings?.site_subtitle || t('home.heroDescription')
)

// 自定义首页模式下不启用控制台外观令牌，保留管理员自定义页面原样。
useProductAppearance(() => !homeContent.value)

// 自定义首页支持 URL iframe 和 HTML 两种模式。
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

const { isDark, toggleTheme } = useTheme()

const isAuthenticated = computed(() => authStore.isAuthenticated)
const modelPlazaRequiresAuth = computed(
  () => appStore.cachedPublicSettings?.model_plaza_require_auth === true,
)
const showModelPlazaEntry = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value),
)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => isAdmin.value ? '/admin/dashboard' : '/dashboard')
const userInitial = computed(() => {
  const user = authStore.user
  if (!user || !user.email) return ''
  return user.email.charAt(0).toUpperCase()
})

const currentYear = computed(() => new Date().getFullYear())

// 记录访客点击的主按钮，切去登录页或控制台时从这个按钮展开。
function onCtaClick(event: MouseEvent) {
  markHomeCtaTrigger(event.currentTarget)
}

// 底栏：产品、资源、友情链接三列；附加文本按行渲染
const footerTextLines = computed<string[]>(() => [])

const isCustomerSite = computed(() => appStore.cachedPublicSettings?.reseller_invitation_required === true)
const legalDocuments = computed(() =>
  appStore.cachedPublicSettings?.login_agreement_enabled ? appStore.cachedPublicSettings?.login_agreement_documents ?? [] : [],
)

const footerColumns = computed(() => {
  const product: Array<{ label: string; url: string }> = []
  if (showModelPlazaEntry.value) {
    product.push({ label: t('home.nav.models'), url: '/model-plaza' })
  }
  product.push({ label: isAuthenticated.value ? t('home.goToDashboard') : t('home.login'), url: isAuthenticated.value ? dashboardPath.value : '/login' })
  product.push({ label: t('keyUsage.title'), url: '/key-usage' })

  const resources: Array<{ label: string; url: string }> = []
  if (docUrl.value) {
    resources.push({ label: t('home.docs'), url: docUrl.value })
  }
  legalDocuments.value.forEach(doc => resources.push({ label: doc.title, url: `/legal/${doc.id}` }))

  const friends = isCustomerSite.value ? [] : [{ label: t('home.footer.canvasSite'), url: navigationLinks.canvas_url }]

  return [
    { title: t('home.footer.product'), links: product },
    { title: t('home.footer.resources'), links: resources },
    { title: t('home.footer.friends'), links: friends },
  ].filter(column => column.links.length > 0)
})

const plazaGroups = ref<ModelPlazaGroup[]>([])
const marketplaceGroups = computed(() => plazaGroups.value.map(adaptPlazaGroup))
const homeStats = ref<HomepageStats | null>(null)
const homeMarketplaceLoading = ref(true)
const homeStatsLoading = ref(true)
const homeMarketplaceError = ref(false)
const homeStatsError = ref(false)
const homeMarketplaceButtonIconIndex = ref(0)
let homeMarketplaceButtonIconTimer: number | null = null
const homeMainRef = ref<HTMLElement | null>(null)
const orbitHovered = ref(false)
const cardStaggerMs = homeLoginMotion.home_stage.card_stagger_ms
const statHoverCounts = ref<Record<HomeStatsKey, number>>({
  'today-tokens': 0,
  'total-tokens': 0,
  'total-users': 0,
  'supported-models': 0,
})
let revealObserver: IntersectionObserver | null = null

function triggerStatFlip(key: HomeStatsKey) {
  statHoverCounts.value = {
    ...statHoverCounts.value,
    [key]: statHoverCounts.value[key] + 1,
  }
}

const totalModelCount = computed(() =>
  marketplaceGroups.value.reduce((total, group) => total + group.models.length, 0)
)

const supportedModelsTarget = computed<number | null>(() => {
  const fromStats = normalizedHomeStatTarget(homeStats.value?.supported_models)
  if (fromStats !== null) return fromStats
  if (homeMarketplaceLoading.value || !showModelPlazaEntry.value) return null
  return normalizedHomeStatTarget(totalModelCount.value)
})

const supportedModelsLoading = computed(
  () => homeStatsLoading.value || (homeStats.value?.supported_models === undefined && showModelPlazaEntry.value && homeMarketplaceLoading.value),
)

const homeStatTargets = computed<Record<HomeStatsKey, number | null>>(() => ({
  'today-tokens': homeStatsLoading.value ? null : normalizedHomeStatTarget(homeStats.value?.today_tokens),
  'total-tokens': homeStatsLoading.value ? null : normalizedHomeStatTarget(homeStats.value?.total_tokens),
  'total-users': homeStatsLoading.value ? null : normalizedHomeStatTarget(homeStats.value?.total_users),
  'supported-models': supportedModelsTarget.value,
}))

const supportedProviders = computed<HomeProviderSummary[]>(() => {
  const summaries = new Map<string, HomeProviderSummary>()
  const sortedGroups = [...marketplaceGroups.value].sort((left, right) => {
    const sortDiff = (left.sort_order ?? 0) - (right.sort_order ?? 0)
    if (sortDiff !== 0) {
      return sortDiff
    }
    return left.id - right.id
  })

  sortedGroups.forEach((group, index) => {
    if (group.models.length === 0) {
      return
    }

    const category = homeProviderCategory(group)
    const existing = summaries.get(category.key)
    if (!existing) {
      summaries.set(category.key, {
        ...category,
        sortOrder: group.sort_order ?? 0,
        firstIndex: index,
      })
      return
    }

    existing.sortOrder = Math.min(existing.sortOrder, group.sort_order ?? 0)
    existing.firstIndex = Math.min(existing.firstIndex, index)
  })

  return [...summaries.values()].sort((left, right) => {
    const priorityDiff = homeProviderPriority(left.key) - homeProviderPriority(right.key)
    if (priorityDiff !== 0) {
      return priorityDiff
    }
    const sortDiff = left.sortOrder - right.sortOrder
    if (sortDiff !== 0) {
      return sortDiff
    }
    return left.firstIndex - right.firstIndex
  })
})

const homeStatsCards = computed<HomeStatsCard[]>(() => [
  {
    key: 'today-tokens',
    label: t('home.stats.todayTokens'),
    value: formatHomeStatValue(homeStatTargets.value['today-tokens'], homeStatsLoading.value),
    loading: homeStatsLoading.value,
    icon: 'bolt',
    iconWrapClass: 'bg-primary-100 dark:bg-primary-500/15',
    iconClass: 'text-primary-600 dark:text-primary-300',
  },
  {
    key: 'total-tokens',
    label: t('home.stats.totalTokens'),
    value: formatHomeStatValue(homeStatTargets.value['total-tokens'], homeStatsLoading.value),
    loading: homeStatsLoading.value,
    icon: 'database',
    iconWrapClass: 'bg-emerald-100 dark:bg-emerald-500/15',
    iconClass: 'text-emerald-600 dark:text-emerald-300',
  },
  {
    key: 'total-users',
    label: t('home.stats.totalUsers'),
    value: formatHomeStatValue(homeStatTargets.value['total-users'], homeStatsLoading.value, 'number'),
    loading: homeStatsLoading.value,
    icon: 'users',
    iconWrapClass: 'bg-accent-100 dark:bg-accent-500/15',
    iconClass: 'text-accent-600 dark:text-accent-300',
  },
  {
    key: 'supported-models',
    label: t('home.stats.supportedModels'),
    value: formatHomeStatValue(homeStatTargets.value['supported-models'], supportedModelsLoading.value, 'number'),
    loading: supportedModelsLoading.value,
    icon: 'grid',
    iconWrapClass: 'bg-primary-100 dark:bg-primary-500/15',
    iconClass: 'text-primary-600 dark:text-primary-300',
  },
])

const homeMarketplaceButtonBrands = computed(() => supportedProviders.value.map(provider => provider.iconBrand))

const homeMarketplaceButtonBrand = computed(() => {
  const brands = homeMarketplaceButtonBrands.value
  if (brands.length === 0) {
    return ''
  }
  return brands[homeMarketplaceButtonIconIndex.value % brands.length]
})

function homeProviderCategory(group: HomeMarketplaceGroup): HomeProviderCategory {
  const brandSource = group.display_brand?.trim() || group.name.trim()
  const brandKey = resolveProviderBrandKey(brandSource)
  if (brandKey && brandKey !== 'unknown') {
    return homeProviderCategoryFromBrand(brandKey, brandSource)
  }

  switch (group.platform) {
    case 'anthropic':
      return { key: 'claude', label: t('home.providers.claude'), iconBrand: 'Claude' }
    case 'openai':
      return { key: 'gpt', label: t('home.providers.gpt'), iconBrand: 'OpenAI' }
    case 'gemini':
      return { key: 'gemini', label: t('home.providers.gemini'), iconBrand: 'Gemini' }
    case 'antigravity':
      return { key: 'antigravity', label: t('home.providers.antigravity'), iconBrand: 'Antigravity' }
  }

  const fallbackLabel = brandSource || group.platform
  return {
    key: providerBrandFilterKey(fallbackLabel),
    label: fallbackLabel,
    iconBrand: fallbackLabel,
  }
}

function homeProviderCategoryFromBrand(brandKey: string, source: string): HomeProviderCategory {
  switch (brandKey) {
    case 'anthropic':
      return { key: 'claude', label: t('home.providers.claude'), iconBrand: 'Claude' }
    case 'openai':
      return { key: 'gpt', label: t('home.providers.gpt'), iconBrand: 'OpenAI' }
    case 'google':
      return { key: 'gemini', label: t('home.providers.gemini'), iconBrand: 'Gemini' }
    default: {
      const label = providerBrandDisplayName(source)
      return { key: brandKey || providerBrandFilterKey(source), label, iconBrand: label }
    }
  }
}

function homeProviderPriority(key: string): number {
  const priorities = ['claude', 'gpt', 'deepseek', 'gemini', 'antigravity']
  const index = priorities.indexOf(key)
  return index === -1 ? priorities.length : index
}

function formatHomeStatValue(
  target: number | null,
  loading: boolean,
  format: HomeStatFormat = 'compact',
): string {
  if (loading) {
    return '...'
  }
  if (target === null) {
    return '—'
  }
  const formatted = format === 'compact' ? formatCompactNumber(target) : formatWholeNumber(target)
  return `${formatted}+`
}

function formatCompactNumber(target: number): string {
  return new Intl.NumberFormat(numberLocale.value, {
    notation: 'compact',
    maximumFractionDigits: 1,
    useGrouping: false,
  }).format(target)
}

function formatWholeNumber(value: number): string {
  return new Intl.NumberFormat(numberLocale.value, {
    maximumFractionDigits: 0,
    useGrouping: false,
  }).format(Math.round(value))
}

function normalizedHomeStatTarget(value?: number): number | null {
  return typeof value === 'number' && Number.isFinite(value) ? Math.max(0, value) : null
}

function setupScrollReveal() {
  const root = homeMainRef.value
  if (!root) return
  const targets = Array.from(root.querySelectorAll<HTMLElement>('[data-reveal]'))
  const reduceMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
  if (reduceMotion || typeof IntersectionObserver === 'undefined') {
    targets.forEach((el) => el.classList.add('gc-home-reveal-in'))
    return
  }

  revealObserver = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          entry.target.classList.add('gc-home-reveal-in')
          revealObserver?.unobserve(entry.target)
        }
      }
    },
    { threshold: 0.08, rootMargin: '0px 0px -24px 0px' },
  )

  targets.forEach((el) => {
    const rect = el.getBoundingClientRect()
    if (rect.top < window.innerHeight * 0.96) {
      el.classList.add('gc-home-reveal-in')
    } else {
      revealObserver?.observe(el)
    }
  })
}

watch(
  homeMarketplaceButtonBrands,
  (brands) => {
    if (brands.length === 0) {
      homeMarketplaceButtonIconIndex.value = 0
      return
    }
    homeMarketplaceButtonIconIndex.value %= brands.length
  },
  { immediate: true }
)

async function fetchHomeMarketplace() {
  homeMarketplaceLoading.value = true
  homeMarketplaceError.value = false

  try {
    const plaza = await getHomepageModelPlaza()
    plazaGroups.value = plaza.groups
  } catch (error) {
    console.error('Failed to load home model plaza:', error)
    plazaGroups.value = []
    homeMarketplaceError.value = true
  } finally {
    homeMarketplaceLoading.value = false
  }
}

async function fetchHomeStats() {
  homeStatsLoading.value = true
  homeStatsError.value = false

  try {
    homeStats.value = await getHomepageStats()
  } catch (error) {
    console.error('Failed to load home public stats:', error)
    homeStats.value = null
    homeStatsError.value = true
  } finally {
    homeStatsLoading.value = false
  }
}

onMounted(async () => {
  authStore.checkAuth()
  setupScrollReveal()
  homeMarketplaceButtonIconTimer = window.setInterval(() => {
    if (
      document.hidden ||
      document.documentElement.hasAttribute('data-gc-vt') ||
      homeMarketplaceButtonBrands.value.length <= 1
    ) {
      return
    }
    homeMarketplaceButtonIconIndex.value += 1
  }, 1800)

  if (!appStore.publicSettingsLoaded) {
    try {
      await appStore.fetchPublicSettings()
    } catch (error) {
      console.error('Failed to load public settings:', error)
    }
  }

  if (!homeContent.value) {
    const requests: Array<Promise<void>> = [fetchHomeStats()]
    if (showModelPlazaEntry.value) {
      requests.push(fetchHomeMarketplace())
    } else {
      homeMarketplaceLoading.value = false
    }
    await Promise.all(requests)
  }
})

onUnmounted(() => {
  revealObserver?.disconnect()
  revealObserver = null
  if (homeMarketplaceButtonIconTimer) {
    window.clearInterval(homeMarketplaceButtonIconTimer)
    homeMarketplaceButtonIconTimer = null
  }
})
</script>

<style scoped>
.home-marketplace-icon-enter-active,
.home-marketplace-icon-leave-active {
  transition: opacity 220ms var(--motion-ease-fluid), transform 220ms var(--motion-ease-fluid);
}

.home-marketplace-icon-enter-from {
  opacity: 0;
  transform: translateY(-70%);
}

.home-marketplace-icon-leave-to {
  opacity: 0;
  transform: translateY(70%);
}



/* 卡内链接的 ::after 铺满整卡，整张卡都可点；文字仍是链接的可读名称。键盘聚焦时在卡内画焦点框。 */
.home-feature-link::after {
  content: '';
  position: absolute;
  inset: 0;
  z-index: 20;
  border-radius: var(--surface-radius-card);
}

.home-feature-link:focus-visible {
  outline: none;
}

.home-feature-link:focus-visible::after {
  box-shadow: inset 0 0 0 2px theme('colors.primary.600');
}

.dark .home-feature-link:focus-visible::after {
  box-shadow: inset 0 0 0 2px theme('colors.primary.400');
}

/* 精选模型卡的输入输出能力标签，配色按模态区分。 */
</style>

<template>
  <div v-glow class="auth-layout gc-scene-root min-h-screen">
    <SceneBackdrop />

    <div class="gc-auth-stage relative z-10 flex min-h-screen flex-col p-[var(--frame-gap)]">
      <!-- 顶部悬浮工具栏：与访客首页顶栏、控制台顶栏同一套实底加框质感 -->
      <header class="gc-auth-header gc-floating-bar mx-auto flex w-full max-w-7xl items-center justify-between gap-2 px-3 py-2 sm:px-4">
        <router-link
          v-if="!backendModeEnabled"
          to="/home"
          class="gc-bar-link shrink-0 whitespace-nowrap"
        >
          <Icon name="arrowLeft" size="sm" />
          <span>{{ t('errors.backToHome') }}</span>
        </router-link>
        <span v-else></span>

        <div class="flex shrink-0 items-center gap-0.5 sm:gap-1">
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
        </div>
      </header>

      <!-- 认证主体卡片 -->
      <main class="mx-auto my-auto flex w-full max-w-[440px] flex-col gap-4 py-6 sm:py-8">
        <div class="card auth-card p-6 sm:p-8" data-glow>
          <!-- 品牌标识区：与首页、控制台侧栏共用 View Transition 锚点 -->
          <div v-if="settingsLoaded" class="auth-brand mb-6 flex flex-col items-center pb-5 text-center">
            <div
              data-vt-role="brand-logo"
              class="auth-brand-mark mb-3 inline-flex h-12 w-12 items-center justify-center overflow-hidden rounded-xl shadow-glow"
            >
              <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
            </div>
            <h1
              data-vt-role="brand-name"
              class="max-w-full break-words text-lg font-semibold tracking-tight text-gray-900 dark:text-white"
            >
              {{ siteName }}
            </h1>
            <p class="mt-1 text-xs leading-5 surface-muted">
              {{ siteSubtitle }}
            </p>
          </div>

          <!-- 表单内容与底部链接：登录/注册/忘记密码切换时平滑横移 -->
          <div data-vt-role="auth-content">
            <slot />

            <div
              v-if="$slots.footer"
              class="auth-card-footer mt-6 pt-5 text-center text-sm surface-muted"
            >
              <slot name="footer" />
            </div>
          </div>
        </div>

        <!-- 版权信息 -->
        <p class="text-center text-xs surface-muted">
          &copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}
        </p>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import { useProductAppearance } from '@/composables/useProductAppearance'
import { useTheme } from '@/composables/useTheme'
import Icon from '@/components/icons/Icon.vue'
import GotoCCLocaleMenu from '@/components/gotocc/GotoCCLocaleMenu.vue'
import { MoonIcon, SunIcon } from '@/components/gotocc/navIcons'
import SceneBackdrop from '@/components/gotocc/motion/SceneBackdrop.vue'
import { vGlow } from '@/components/gotocc/vGlow'

useProductAppearance()

const { t } = useI18n()
const { isDark, toggleTheme } = useTheme()
const appStore = useAppStore()

const siteName = computed(() => appStore.siteName || 'Sub2API Plus')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform')
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)
const backendModeEnabled = computed(() => appStore.backendModeEnabled)

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

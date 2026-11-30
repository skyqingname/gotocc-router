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
      <main class="gc-home-paper mx-auto w-full max-w-7xl flex-1 px-4 py-10 sm:px-8 sm:py-14 lg:px-12 lg:py-16">
        <!-- Hero -->
        <section class="mx-auto max-w-4xl text-center">
          <h1 class="mx-auto max-w-4xl text-3xl font-bold leading-[1.12] tracking-tight text-gray-950 dark:text-white sm:text-5xl md:text-6xl">
            {{ homeHeroTitle }}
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

        <!-- 数据统计卡：采用控制台同款实底指标卡（手机两列、桌面四列） -->
        <section class="mx-auto mt-10 grid max-w-5xl grid-cols-2 gap-3 sm:gap-4 lg:mt-14 lg:grid-cols-4">
          <div
            v-for="card in homeStatsCards"
            :key="card.key"
            data-glow
            class="gc-home-stat min-w-0 p-4 text-left sm:p-5"
          >
            <div class="flex items-center gap-2">
              <span class="flex h-7 w-7 shrink-0 items-center justify-center rounded-md" :class="card.iconWrapClass">
                <Icon :name="card.icon" size="xs" :class="card.iconClass" />
              </span>
              <p class="truncate text-xs font-medium surface-muted">{{ card.label }}</p>
            </div>
            <p class="gc-num mt-3 min-h-[1.2em] break-words text-xl font-bold leading-tight tracking-tight text-gray-950 dark:text-white sm:text-2xl md:text-3xl">
              {{ card.value }}
            </p>
          </div>
        </section>
        <p v-if="homeStatsError" class="mt-3 text-center text-xs surface-muted">
          {{ t('home.stats.unavailable') }}
        </p>

        <!-- 特性卡：实底加框 + 跟随柔光，整张卡通过 .home-feature-link::after 可点 -->
        <section class="mt-12 grid gap-4 sm:grid-cols-2 sm:gap-5 xl:grid-cols-4">
          <article data-glow class="home-feature-card gc-home-card gc-home-card-lift group relative isolate flex flex-col overflow-hidden">
            <div class="gc-home-inset relative h-44 shrink-0 overflow-hidden border-b">
              <div class="home-feature-art absolute inset-0">
                <span
                  v-for="(icon, index) in homeProviderCloudIcons"
                  :key="`${icon.brand}-${index}`"
                  class="absolute flex h-7 w-7 items-center justify-center rounded-full border border-[var(--surface-edge)] bg-[var(--surface-solid)] text-gray-700 shadow-sm dark:text-dark-100"
                  :style="{
                    left: icon.left,
                    top: icon.top,
                    opacity: icon.opacity,
                    transform: `translate(-50%, -50%) scale(${icon.scale})`,
                  }"
                >
                  <ProviderIcon :brand="icon.brand" size="14px" />
                </span>
              </div>
              <span class="home-cloud-fade pointer-events-none absolute inset-x-0 bottom-0 h-8"></span>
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

          <article data-glow class="home-feature-card gc-home-card gc-home-card-lift group relative isolate flex flex-col overflow-hidden">
            <div class="gc-home-inset relative flex h-44 shrink-0 items-center justify-center overflow-hidden border-b">
              <div class="home-feature-art relative h-full w-full">
                <div class="absolute left-1/2 top-7 z-10 max-w-[82%] -translate-x-1/2 truncate rounded-lg border border-[var(--surface-edge)] bg-[var(--surface-solid)] px-3.5 py-1.5 text-xs font-medium text-gray-800 shadow-sm dark:text-dark-100">
                  {{ homeRouteLabel }}
                </div>
                <svg
                  class="absolute left-1/2 top-12 h-24 w-[220px] -translate-x-1/2 text-primary-300 dark:text-primary-500/40"
                  viewBox="0 0 220 110"
                  fill="none"
                  aria-hidden="true"
                >
                  <path
                    d="M110 0V30"
                    stroke="currentColor"
                    stroke-width="1.35"
                    stroke-linecap="round"
                  />
                  <path
                    d="M110 30C110 60 28 52 28 84M110 30C110 55 110 64 110 84M110 30C110 60 192 52 192 84"
                    stroke="currentColor"
                    stroke-width="1.35"
                    stroke-linecap="round"
                  />
                </svg>
                <div class="absolute bottom-6 left-1/2 flex w-[190px] -translate-x-1/2 justify-between">
                  <span
                    v-for="brand in homeRouteProviderBrands"
                    :key="brand"
                    class="flex h-9 w-9 items-center justify-center rounded-lg border border-[var(--surface-edge)] bg-[var(--surface-solid)] text-gray-700 shadow-sm dark:text-dark-100"
                  >
                    <ProviderIcon :brand="brand" size="17px" />
                  </span>
                </div>
              </div>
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

          <article data-glow class="home-feature-card gc-home-card gc-home-card-lift group relative isolate flex flex-col overflow-hidden">
            <div class="gc-home-inset flex h-44 shrink-0 items-center justify-center overflow-hidden border-b p-6">
              <div class="home-feature-art w-full max-w-[200px] rounded-lg border border-[var(--surface-edge)] bg-[var(--surface-solid)] p-4 shadow-sm">
                <div class="mb-4 flex items-center justify-between text-xs surface-muted">
                  <span>{{ t('home.features.usageChart') }}</span>
                  <Icon name="chart" size="sm" />
                </div>
                <div class="space-y-3">
                  <div class="h-2 w-11/12 rounded-full bg-primary-400"></div>
                  <div class="h-2 w-2/3 rounded-full bg-amber-400"></div>
                  <div class="h-2 w-5/6 rounded-full bg-emerald-400"></div>
                  <div class="h-2 w-1/2 rounded-full bg-accent-400"></div>
                </div>
              </div>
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

          <article data-glow class="home-feature-card gc-home-card gc-home-card-lift group relative isolate flex flex-col overflow-hidden">
            <div class="gc-home-inset flex h-44 shrink-0 items-center justify-center overflow-hidden border-b">
              <div class="home-feature-art relative flex h-24 w-24 items-center justify-center rounded-full border border-[var(--surface-edge)] bg-[var(--surface-solid)] shadow-sm">
                <Icon name="shield" size="xl" class="text-primary-500/75 dark:text-primary-300/80" />
                <span class="absolute -right-1 -top-1 flex h-9 w-9 items-center justify-center rounded-full bg-emerald-100 text-emerald-600 shadow-sm dark:bg-emerald-500/20 dark:text-emerald-300">
                  <Icon name="check" size="md" :stroke-width="2" />
                </span>
              </div>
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

        <!-- 精选模型卡：清单来自产品根目录 home-featured-models.json，只渲染模型广场里实际存在的模型 -->
        <section class="mt-16">
          <div class="mb-6 flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            <div>
              <router-link
                v-if="showModelPlazaEntry"
                to="/model-plaza"
                class="inline-flex items-center gap-2 text-2xl font-bold tracking-tight text-gray-950 transition-colors hover:text-primary-600 dark:text-white dark:hover:text-primary-300"
              >
                {{ t('home.providers.title') }}
                <Icon name="chevronRight" size="md" />
              </router-link>
              <h2
                v-else
                class="text-2xl font-bold tracking-tight text-gray-950 dark:text-white"
              >
                {{ t('home.providers.title') }}
              </h2>
              <p v-if="showModelPlazaEntry" class="mt-1.5 text-sm surface-muted">
                {{ formatMarketplaceStat(totalModelCount) }} {{ t('home.stats.modelsStat') }}
                ·
                {{ formatMarketplaceStat(supportedProviders.length) }} {{ t('home.stats.providerTypes') }}
              </p>
              <p v-else class="mt-1.5 text-sm surface-muted">
                {{ t('home.providers.description') }}
              </p>
            </div>
            <router-link
              v-if="showModelPlazaEntry"
              to="/model-plaza"
              class="text-link inline-flex shrink-0 items-center gap-1 self-start whitespace-nowrap text-sm font-medium sm:self-auto"
            >
              {{ t('home.viewAll') }}
              <Icon name="arrowRight" size="xs" />
            </router-link>
          </div>

          <div class="grid gap-4 sm:grid-cols-2 sm:gap-5 lg:grid-cols-4">
            <div
              v-if="homeMarketplaceLoading"
              class="gc-home-card px-5 py-6 text-center text-sm surface-muted sm:col-span-2 lg:col-span-4"
            >
              {{ t('common.loading') }}
            </div>

            <div
              v-else-if="featuredModels.length === 0"
              class="gc-home-card flex flex-col items-center justify-between gap-3 px-6 py-6 text-center sm:col-span-2 sm:flex-row sm:text-left lg:col-span-4"
            >
              <p class="text-sm surface-muted">
                {{ homeMarketplaceError ? t('home.providers.unavailable') : t('home.providers.empty') }}
              </p>
              <router-link
                v-if="!isAuthenticated"
                to="/login"
                data-vt-cta="models-login"
                class="text-link inline-flex shrink-0 items-center gap-1 whitespace-nowrap text-sm font-medium"
                @click="onCtaClick"
              >
                {{ t('home.login') }}
                <Icon name="arrowRight" size="xs" />
              </router-link>
            </div>

            <template v-else>
              <article
                v-for="featured in featuredModels"
                :key="featured.name"
                data-glow
                class="gc-home-card gc-home-card-lift flex flex-col p-5"
              >
                <div class="flex items-start gap-3.5">
                  <span class="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl border border-[var(--surface-edge)] bg-[var(--surface-soft)] shadow-sm">
                    <ModelIcon :model="featured.name" size="28px" />
                  </span>
                  <div class="min-w-0 flex-1">
                    <h3 class="truncate text-base font-semibold text-gray-950 dark:text-white" :title="featured.name">
                      {{ featured.displayName }}
                    </h3>
                    <p class="truncate text-xs surface-muted">
                      {{ t('gotocc.home.featured.byAuthor', { author: featured.author }) }}
                    </p>
                  </div>
                </div>
                <dl class="mt-5 flex flex-1 items-start justify-between gap-4 border-t border-[var(--frame-divider)] pt-4 text-sm">
                  <div class="min-w-0">
                    <dt class="text-xs surface-muted">{{ t('gotocc.home.featured.modalities') }}</dt>
                    <dd class="mt-1.5 flex flex-wrap items-center gap-1">
                      <template v-if="featured.input.length > 0">
                        <span v-for="modality in featured.input" :key="`in-${modality}`" class="home-modality" :class="MODALITY_CLASSES[modality]">{{ modalityLabel(modality) }}</span>
                        <Icon name="arrowRight" size="xs" class="text-gray-400 dark:text-dark-500" />
                        <span v-for="modality in featured.output" :key="`out-${modality}`" class="home-modality" :class="MODALITY_CLASSES[modality]">{{ modalityLabel(modality) }}</span>
                      </template>
                      <span v-else class="surface-muted">—</span>
                    </dd>
                  </div>
                  <div class="shrink-0 text-right">
                    <dt class="text-xs surface-muted">{{ t('gotocc.home.featured.maxDiscount') }}</dt>
                    <dd
                      class="gc-num mt-1 text-lg font-semibold"
                      :class="featured.discountOff ? 'text-emerald-600 dark:text-emerald-300' : 'surface-muted'"
                    >
                      {{ featured.discountOff ?? '—' }}
                    </dd>
                  </div>
                </dl>
              </article>
            </template>
          </div>
        </section>

        <!-- 上手三步：卡片化承载，与控制台视觉秩序一致 -->
        <section class="mt-16">
          <div class="grid gap-4 sm:gap-5 md:grid-cols-3">
            <article
              v-for="step in homeSteps"
              :key="step.key"
              data-glow
              class="gc-home-card flex flex-col p-6"
            >
              <div class="flex items-center gap-3">
                <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-gradient-primary text-sm font-semibold text-white shadow-sm">
                  {{ step.index }}
                </span>
                <h2 class="text-base font-semibold tracking-tight text-gray-950 dark:text-white">{{ step.title }}</h2>
              </div>
              <p class="mt-3.5 text-sm leading-6 surface-muted md:min-h-12">{{ step.description }}</p>

              <!-- 示意插图：沿用柔和占位块 + 小圆角，贴合控制台暖色卡片内嵌质感 -->
              <div class="mt-auto pt-5" aria-hidden="true">
                <div class="gc-home-inset flex w-full flex-col gap-3 rounded-lg border p-3.5">
                  <div class="flex items-center gap-2 text-primary-500 dark:text-primary-400">
                    <Icon :name="step.icon" size="md" :stroke-width="1.6" class="shrink-0" />
                    <span v-if="step.key === 'api-key'" class="home-step-sample flex h-6 min-w-0 flex-1 items-center px-2 font-mono text-xs tracking-wide">
                      <span class="truncate">GOTOCC_API_KEY</span>
                    </span>
                    <template v-else>
                      <span class="home-step-lines w-8"></span>
                      <span class="home-step-lines w-20"></span>
                    </template>
                  </div>

                  <div v-if="step.key === 'signup'" class="flex gap-2">
                    <span class="home-step-sample flex h-10 w-10 items-center justify-center">
                      <ProviderIcon brand="Google" size="20px" />
                    </span>
                    <span class="home-step-sample flex h-10 w-10 items-center justify-center text-gray-800 dark:text-gray-100">
                      <GitHubMark class="h-5 w-5" />
                    </span>
                    <span class="home-step-sample flex h-10 w-10 items-center justify-center text-primary-500 dark:text-primary-400">
                      <Icon name="mail" size="md" :stroke-width="1.6" />
                    </span>
                  </div>

                  <div v-else-if="step.key === 'browse'" class="flex flex-col gap-2">
                    <div v-for="name in ['Claude', 'GPT']" :key="name" class="home-step-sample flex h-6 items-center gap-2 px-2">
                      <span class="w-12 shrink-0 text-xs font-medium">{{ name }}</span>
                      <span class="home-step-bar h-1.5 min-w-0 flex-1"></span>
                      <span class="home-step-bar h-1.5 w-10 shrink-0"></span>
                    </div>
                  </div>

                  <div v-else class="home-step-sample flex h-6 items-center px-2 text-xs tracking-wider">
                    ••••••••••••••••
                  </div>
                </div>
              </div>
            </article>
          </div>
        </section>

        <!-- 底部行动召唤区 -->
        <section class="gc-home-cta-frame mx-auto mt-16 px-6 py-10 text-center sm:px-10 sm:py-12">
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
import GitHubMark from '@/components/auth/GitHubMark.vue'
import GotoCCLocaleMenu from '@/components/gotocc/GotoCCLocaleMenu.vue'
import { DocsIcon, ModelPlazaIcon, MoonIcon, SunIcon } from '@/components/gotocc/navIcons'
import SceneBackdrop from '@/components/gotocc/motion/SceneBackdrop.vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'
import { markHomeCtaTrigger } from '@/components/gotocc/motion/routeTransition'
import { vGlow } from '@/components/gotocc/vGlow'
import ModelIcon from '@/components/common/ModelIcon.vue'
import ProviderIcon from '@/components/common/ProviderIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { isTokenModel, modelRate } from '@/components/gotocc/plaza/plazaPricing'
import { useProductAppearance } from '@/composables/useProductAppearance'
import { useTheme } from '@/composables/useTheme'
import { getHomepageModelPlaza, getHomepageStats, type HomepageStats } from '@/api/home'
import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import {
  providerBrandDisplayName,
  providerBrandFilterKey,
  resolveProviderBrandKey,
} from '@/utils/providerBrand'
import featuredConfig from '../../../home-featured-models.json'

type HomeStatsKey = 'today-tokens' | 'total-tokens' | 'total-users' | 'supported-models'
type HomeStatsIcon = 'bolt' | 'database' | 'users' | 'grid'
type HomeStepIcon = 'userPlus' | 'grid' | 'key'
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

// 首页精选模型卡：模型名与开发者署名来自参数文件，显示名、输入输出能力与折扣来自模型广场接口。
interface HomeFeaturedModel {
  name: string
  displayName: string
  author: string
  input: string[]
  output: string[]
  // 相对官方价省下的比例，已按界面语言格式化；没有折扣或无法比较时为 null。
  discountOff: string | null
}

interface HomeStatsCard {
  key: HomeStatsKey
  label: string
  value: string
  icon: HomeStatsIcon
  iconWrapClass: string
  iconClass: string
}

interface HomeStep {
  key: string
  index: number
  title: string
  description: string
  icon: HomeStepIcon
}

interface HomeProviderCloudIcon {
  brand: string
  left: string
  top: string
  opacity: number
  scale: number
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

// 输入输出能力标签配色，类名写成完整字符串，保证 Tailwind 能扫描到。
const MODALITY_CLASSES: Record<string, string> = {
  text: 'bg-blue-500/10 text-blue-600 dark:bg-blue-400/10 dark:text-blue-300',
  image: 'bg-green-500/10 text-green-600 dark:bg-green-400/10 dark:text-green-300',
  audio: 'bg-amber-500/10 text-amber-600 dark:bg-amber-400/10 dark:text-amber-300',
  video: 'bg-rose-500/10 text-rose-600 dark:bg-rose-400/10 dark:text-rose-300',
  pdf: 'bg-violet-500/10 text-violet-600 dark:bg-violet-400/10 dark:text-violet-300',
}

// 实付价与官方价之比，口径同模型广场卡片和计费：实付 = 渠道单价 × 该分组对这个模型的生效倍率（含用户专属倍率），
// 取标准时段的基础档。输入、输出各算一次取较大者，表示两项都至少便宜这么多。非 token 计费或缺官方价时无法比较。
function paidToOfficialRatio(group: ModelPlazaGroup, model: PlazaModel): number | null {
  const pricing = model.pricing
  const official = model.official_pricing
  if (!isTokenModel(model) || !pricing || !official) return null
  const rate = modelRate(group, model)
  const ratios = (['input_price', 'output_price'] as const).flatMap((field) => {
    const paid = pricing[field]
    const reference = official[field]
    return paid != null && reference ? [(paid * rate) / reference] : []
  })
  return ratios.length > 0 ? Math.max(...ratios) : null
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
const homeHeroTitle = computed(() => t('home.heroTitle'))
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

// 底栏:管理员配置的链接分组 + 内置"快速链接"列;附加文本按行渲染
const footerTextLines = computed<string[]>(() => [])

const footerColumns = computed(() => {
  const quickLinks: Array<{ label: string; url: string }> = []
  if (showModelPlazaEntry.value) {
    quickLinks.push({ label: t('home.nav.models'), url: '/model-plaza' })
  }
  quickLinks.push({ label: t('keyUsage.title'), url: '/key-usage' })
  if (docUrl.value) {
    quickLinks.push({ label: t('home.docs'), url: docUrl.value })
  }
  return [{ title: t('home.footer.quickLinks'), links: quickLinks }]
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
const homeAnimatedStats = ref<Record<HomeStatsKey, number>>({
  'today-tokens': 0,
  'total-tokens': 0,
  'total-users': 0,
  'supported-models': 0,
})
const homeAnimatedStatKeys = new Set<HomeStatsKey>()
const homeStatAnimationFrames = new Map<HomeStatsKey, number>()
const homeStatAnimationDurationMs = homeLoginMotion.stat_counter.duration_ms

const providerVisualFallbacks = [
  'Google',
  'Meta',
  'Gemini',
  'OpenAI',
  'Qwen',
  'DeepSeek',
  'Mistral',
  'Moonshot',
  'Claude',
  'xAI',
  'Antigravity',
  'Zhipu',
  'Cohere',
  'Perplexity',
  'Minimax',
  'Doubao',
  'Baidu',
  'Tencent',
  'Cloudflare',
  'OpenRouter',
]

const providerCloudLayout = [
  { left: '7%', top: '13%', opacity: 0.72, scale: 0.94 },
  { left: '25%', top: '13%', opacity: 0.8, scale: 0.94 },
  { left: '43%', top: '13%', opacity: 0.9, scale: 1 },
  { left: '62%', top: '13%', opacity: 0.8, scale: 0.94 },
  { left: '81%', top: '13%', opacity: 0.72, scale: 0.94 },
  { left: '17%', top: '35%', opacity: 0.86, scale: 0.98 },
  { left: '35%', top: '35%', opacity: 0.92, scale: 1 },
  { left: '53%', top: '35%', opacity: 0.96, scale: 1.04 },
  { left: '72%', top: '35%', opacity: 0.9, scale: 0.98 },
  { left: '91%', top: '35%', opacity: 0.76, scale: 0.94 },
  { left: '7%', top: '57%', opacity: 0.82, scale: 0.94 },
  { left: '25%', top: '57%', opacity: 0.9, scale: 0.98 },
  { left: '43%', top: '57%', opacity: 1, scale: 1.06 },
  { left: '62%', top: '57%', opacity: 0.9, scale: 0.98 },
  { left: '81%', top: '57%', opacity: 0.82, scale: 0.94 },
  { left: '17%', top: '79%', opacity: 0.72, scale: 0.94 },
  { left: '35%', top: '79%', opacity: 0.78, scale: 0.96 },
  { left: '53%', top: '79%', opacity: 0.82, scale: 0.98 },
  { left: '72%', top: '79%', opacity: 0.78, scale: 0.96 },
  { left: '91%', top: '79%', opacity: 0.66, scale: 0.92 },
  { left: '7%', top: '98%', opacity: 0.6, scale: 0.9 },
  { left: '25%', top: '98%', opacity: 0.66, scale: 0.92 },
  { left: '43%', top: '98%', opacity: 0.7, scale: 0.94 },
  { left: '62%', top: '98%', opacity: 0.66, scale: 0.92 },
  { left: '81%', top: '98%', opacity: 0.6, scale: 0.9 },
  { left: '99%', top: '98%', opacity: 0.48, scale: 0.86 },
] as const

const totalModelCount = computed(() =>
  marketplaceGroups.value.reduce((total, group) => total + group.models.length, 0)
)

const homeStatAnimationTargets = computed<Record<HomeStatsKey, number | null>>(() => ({
  'today-tokens': homeStatsLoading.value ? null : normalizedHomeStatTarget(homeStats.value?.today_tokens),
  'total-tokens': homeStatsLoading.value ? null : normalizedHomeStatTarget(homeStats.value?.total_tokens),
  'total-users': homeStatsLoading.value ? null : normalizedHomeStatTarget(homeStats.value?.total_users),
  'supported-models': homeMarketplaceLoading.value || !showModelPlazaEntry.value ? null : normalizedHomeStatTarget(totalModelCount.value),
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

// 精选模型按参数文件顺序排列；模型广场里没有的模型不出卡片。同一模型在多个分组出现时，折扣取当前访客能用的分组中最大的一个。
const featuredModels = computed<HomeFeaturedModel[]>(() => featuredConfig.models.flatMap(({ model: name, author }) => {
  const offers = plazaGroups.value.flatMap((group) => group.models.filter((model) => model.name === name).map((model) => ({ group, model })))
  if (offers.length === 0) return []
  const info = offers[0].model.info
  const ratios = offers.map(({ group, model }) => paidToOfficialRatio(group, model)).filter((ratio): ratio is number => ratio !== null)
  const best = ratios.length > 0 ? Math.min(...ratios) : null
  return [{
    name,
    displayName: info?.display_name || name,
    author,
    input: info?.input_modalities ?? [],
    output: info?.output_modalities ?? [],
    discountOff: best !== null && best < 1 ? formatDiscountOff(1 - best) : null,
  }]
}))

const homeStatsCards = computed<HomeStatsCard[]>(() => [
  {
    key: 'today-tokens',
    label: t('home.stats.todayTokens'),
    value: formatAnimatedHomeStat('today-tokens', homeStatAnimationTargets.value['today-tokens'], homeStatsLoading.value),
    icon: 'bolt',
    iconWrapClass: 'bg-primary-100 dark:bg-primary-500/15',
    iconClass: 'text-primary-600 dark:text-primary-300',
  },
  {
    key: 'total-tokens',
    label: t('home.stats.totalTokens'),
    value: formatAnimatedHomeStat('total-tokens', homeStatAnimationTargets.value['total-tokens'], homeStatsLoading.value),
    icon: 'database',
    iconWrapClass: 'bg-emerald-100 dark:bg-emerald-500/15',
    iconClass: 'text-emerald-600 dark:text-emerald-300',
  },
  {
    key: 'total-users',
    label: t('home.stats.totalUsers'),
    value: formatAnimatedHomeStat('total-users', homeStatAnimationTargets.value['total-users'], homeStatsLoading.value, 'number'),
    icon: 'users',
    iconWrapClass: 'bg-accent-100 dark:bg-accent-500/15',
    iconClass: 'text-accent-600 dark:text-accent-300',
  },
  {
    key: 'supported-models',
    label: t('home.stats.supportedModels'),
    value: formatAnimatedHomeStat('supported-models', homeStatAnimationTargets.value['supported-models'], homeMarketplaceLoading.value, 'number'),
    icon: 'grid',
    iconWrapClass: 'bg-primary-100 dark:bg-primary-500/15',
    iconClass: 'text-primary-600 dark:text-primary-300',
  },
])

const homeProviderVisuals = computed(() => {
  const brands = supportedProviders.value.map(provider => provider.iconBrand)
  return mergeProviderVisualBrands(brands)
})

const homeMarketplaceButtonBrands = computed(() => supportedProviders.value.map(provider => provider.iconBrand))

const homeMarketplaceButtonBrand = computed(() => {
  const brands = homeMarketplaceButtonBrands.value
  if (brands.length === 0) {
    return ''
  }
  return brands[homeMarketplaceButtonIconIndex.value % brands.length]
})

const homeProviderCloudIcons = computed<HomeProviderCloudIcon[]>(() => {
  const brands = homeProviderVisuals.value
  return providerCloudLayout.map((layout, index) => ({
    brand: brands[index % brands.length],
    ...layout,
  }))
})

const homeRouteProviderBrands = computed(() => homeProviderVisuals.value.slice(0, 3))

const homeRouteLabel = computed(() => {
  for (const group of marketplaceGroups.value) {
    const model = group.models.find(item => /gpt/i.test(item.display_name || item.id))
    if (model) {
      return `${group.display_brand || group.name}/${model.display_name || model.id}`
    }
  }
  return 'OpenAI/GPT'
})

const homeSteps = computed<HomeStep[]>(() => [
  {
    key: 'signup',
    index: 1,
    title: t('home.steps.signup.title'),
    description: t('home.steps.signup.description'),
    icon: 'userPlus',
  },
  {
    key: 'browse',
    index: 2,
    title: t('home.steps.browse.title'),
    description: t('home.steps.browse.description'),
    icon: 'grid',
  },
  {
    key: 'api-key',
    index: 3,
    title: t('home.steps.apiKey.title'),
    description: t('home.steps.apiKey.description'),
    icon: 'key',
  },
])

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

function formatDiscountOff(value: number): string {
  return new Intl.NumberFormat(numberLocale.value, { style: 'percent', maximumFractionDigits: 1 }).format(value)
}

const modalityLabel = (modality: string) => t(`gotocc.plaza.modalities.${modality}`)

function formatAnimatedHomeStat(
  key: HomeStatsKey,
  target: number | null,
  loading: boolean,
  format: HomeStatFormat = 'compact'
): string {
  if (loading) {
    return '...'
  }
  if (target === null) {
    return '—'
  }

  const value = homeAnimatedStats.value[key]
  const formatted = format === 'compact'
    ? formatAnimatedCompactNumber(value, target)
    : formatWholeNumber(value)
  return `${formatted}+`
}

function formatMarketplaceStat(value: number): string {
  if (homeMarketplaceLoading.value) {
    return '...'
  }
  return new Intl.NumberFormat(numberLocale.value).format(value)
}

function formatAnimatedCompactNumber(value: number, target: number): string {
  const targetParts = new Intl.NumberFormat(numberLocale.value, {
    notation: 'compact',
    maximumFractionDigits: 1,
  }).formatToParts(target)
  const compactPart = targetParts.find(part => part.type === 'compact')?.value ?? ''
  const scaledValue = compactPart ? scaleCompactValue(value, target) : value
  const decimalDigits = compactPart && targetParts.some(part => part.type === 'fraction') ? 1 : 0
  const numberText = new Intl.NumberFormat(numberLocale.value, {
    minimumFractionDigits: decimalDigits,
    maximumFractionDigits: decimalDigits,
    useGrouping: false,
  }).format(scaledValue)

  return `${numberText}${compactPart}`
}

function scaleCompactValue(value: number, target: number): number {
  const compactTargetNumber = Number(new Intl.NumberFormat(numberLocale.value, {
    notation: 'compact',
    maximumFractionDigits: 1,
  }).formatToParts(target)
    .filter(part => part.type === 'integer' || part.type === 'decimal' || part.type === 'fraction')
    .map(part => part.value)
    .join(''))
  if (!Number.isFinite(compactTargetNumber) || compactTargetNumber <= 0) {
    return value
  }

  return value / (target / compactTargetNumber)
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

function startHomeStatAnimation(key: HomeStatsKey, target: number) {
  homeAnimatedStatKeys.add(key)
  if (homeStatAnimationFrames.has(key)) {
    cancelAnimationFrame(homeStatAnimationFrames.get(key)!)
    homeStatAnimationFrames.delete(key)
  }

  const reduceMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
  if (reduceMotion || target === 0) {
    homeAnimatedStats.value = { ...homeAnimatedStats.value, [key]: target }
    return
  }

  const startTime = performance.now()
  const tick = (now: number) => {
    const progress = Math.min((now - startTime) / homeStatAnimationDurationMs, 1)
    const easedProgress = 1 - Math.pow(1 - progress, 4)
    homeAnimatedStats.value = {
      ...homeAnimatedStats.value,
      [key]: target * easedProgress,
    }

    if (progress < 1) {
      homeStatAnimationFrames.set(key, requestAnimationFrame(tick))
      return
    }

    homeAnimatedStats.value = { ...homeAnimatedStats.value, [key]: target }
    homeStatAnimationFrames.delete(key)
  }

  homeStatAnimationFrames.set(key, requestAnimationFrame(tick))
}

watch(
  homeStatAnimationTargets,
  (targets) => {
    const statEntries = Object.entries(targets) as Array<[HomeStatsKey, number | null]>
    statEntries.forEach(([key, target]) => {
      if (target === null || homeAnimatedStatKeys.has(key)) {
        return
      }
      startHomeStatAnimation(key, target)
    })
  },
  { immediate: true }
)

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

function mergeProviderVisualBrands(brands: string[]): string[] {
  const seen = new Set<string>()
  const merged: string[] = []

  ;[...brands, ...providerVisualFallbacks].forEach((brand) => {
    const normalizedBrand = brand.trim()
    if (!normalizedBrand || seen.has(normalizedBrand)) {
      return
    }
    seen.add(normalizedBrand)
    merged.push(normalizedBrand)
  })

  return merged
}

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
  homeMarketplaceButtonIconTimer = window.setInterval(() => {
    if (homeMarketplaceButtonBrands.value.length <= 1) {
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
  homeStatAnimationFrames.forEach(frameId => cancelAnimationFrame(frameId))
  homeStatAnimationFrames.clear()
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

.home-cloud-fade {
  background: linear-gradient(to top, var(--surface-soft), transparent);
}

.home-feature-art {
  transition: transform var(--motion-normal) var(--motion-ease-fluid);
}

@media (prefers-reduced-motion: no-preference) {
  .home-feature-card:hover .home-feature-art {
    transform: scale(1.04);
  }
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
.home-modality {
  @apply inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium;
}

/* 上手三步的示意插图：浅色占位与 4px 小圆角，贴合控制台内嵌表面。 */
.home-step-sample,
.home-step-bar,
.home-step-lines::before,
.home-step-lines::after {
  border-radius: var(--surface-radius-xs);
}

.home-step-sample {
  background-color: theme('colors.primary.950 / 5%');
  color: var(--surface-text);
}

.home-step-bar {
  background-color: theme('colors.primary.950 / 10%');
}

.dark .home-step-sample {
  background-color: theme('colors.white / 6%');
  color: theme('colors.white / 78%');
}

.dark .home-step-bar {
  background-color: theme('colors.white / 10%');
}

/* 占位线：上粗下细两道。 */
.home-step-lines {
  display: flex;
  height: 1rem;
  flex-direction: column;
  justify-content: center;
  gap: 2px;
}

.home-step-lines::before,
.home-step-lines::after {
  content: '';
}

.home-step-lines::before {
  height: 4px;
  background-color: theme('colors.primary.950 / 18%');
}

.home-step-lines::after {
  height: 2px;
  background-color: theme('colors.primary.950 / 8%');
}

.dark .home-step-lines::before {
  background-color: theme('colors.white / 22%');
}

.dark .home-step-lines::after {
  background-color: theme('colors.white / 10%');
}
</style>

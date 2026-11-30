import { nextTick, ref, type Ref } from 'vue'
import type { RouteLocationNormalized, Router } from 'vue-router'
import { authAPI } from '@/api/auth'

export type SceneKind = 'home' | 'auth' | 'console' | 'other'
export type SceneTransitionKind =
  | 'home-to-auth'
  | 'auth-to-home'
  | 'auth-to-console'
  | 'console-to-auth'
  | 'auth-switch'
  | 'home-to-console'
  | 'console-to-home'

type TransitionDirection = 'forward' | 'backward'

interface ViewTransitionLike {
  finished: Promise<void>
  ready: Promise<void>
  updateCallbackDone: Promise<void>
  skipTransition: () => void
}

interface LogoutStoreLike {
  clearAuth: () => void
}

const AUTH_ORDER: Record<string, number> = {
  '/login': 0,
  '/register': 1,
  '/forgot-password': 1,
  '/email-verify': 2,
  '/reset-password': 2,
}

const SCENE_PREFETCH_MAP: Record<string, string[]> = {
  '/home': ['/login', '/register'],
  '/login': ['/dashboard', '/admin/dashboard', '/register', '/forgot-password', '/home'],
  '/register': ['/login', '/email-verify', '/home'],
  '/forgot-password': ['/login', '/home'],
  '/reset-password': ['/login'],
  '/email-verify': ['/dashboard', '/login'],
  '/dashboard': ['/login', '/home'],
  '/admin/dashboard': ['/login', '/home'],
}

const prefetchedPaths = new Set<string>()
let activeTransition: ViewTransitionLike | null = null
let activeTransitionToken = 0
let finishDomUpdate: (() => void) | null = null
let manualTransitionActive = false
let loggingOut = false
let seamlessConsoleEntry = false
let clickedHomeCta: HTMLElement | null = null
let identityCommitHandler: (() => void) | null = null
let routerInstalled = false

const fallbackTransitionName = ref<string>('')

export function isLoggingOut(): boolean {
  return loggingOut
}

export function isViewTransitionActive(): boolean {
  return activeTransition !== null
}

export function prefersReducedMotion(): boolean {
  return typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

export function supportsViewTransition(): boolean {
  return typeof document !== 'undefined' && typeof (document as Document & { startViewTransition?: unknown }).startViewTransition === 'function'
}

function startDocumentViewTransition(callback: () => Promise<void> | void): ViewTransitionLike {
  const doc = document as Document & {
    startViewTransition: (cb: () => Promise<void> | void) => ViewTransitionLike
  }
  return doc.startViewTransition(callback)
}

export function classifyScene(route: RouteLocationNormalized): SceneKind {
  if (route.matched.length === 0) return 'other'
  if (route.path === '/home') return 'home'
  if (route.path in AUTH_ORDER) return 'auth'
  if (route.path === '/setup') return 'other'
  if (route.meta.requiresAuth !== false) return 'console'
  if (route.path === '/model-plaza' && route.query.embedded === '1') return 'console'
  return 'other'
}

function resolveTransition(
  from: RouteLocationNormalized,
  to: RouteLocationNormalized
): { kind: SceneTransitionKind; direction: TransitionDirection } | null {
  const fromScene = classifyScene(from)
  const toScene = classifyScene(to)
  if (fromScene === 'other' || toScene === 'other') return null

  if (fromScene === 'home' && toScene === 'auth') return { kind: 'home-to-auth', direction: 'forward' }
  if (fromScene === 'auth' && toScene === 'home') return { kind: 'auth-to-home', direction: 'backward' }
  if (fromScene === 'auth' && toScene === 'console') return { kind: 'auth-to-console', direction: 'forward' }
  if (fromScene === 'console' && toScene === 'auth') return { kind: 'console-to-auth', direction: 'backward' }
  if (fromScene === 'home' && toScene === 'console') return { kind: 'home-to-console', direction: 'forward' }
  if (fromScene === 'console' && toScene === 'home') return { kind: 'console-to-home', direction: 'backward' }
  if (fromScene === 'auth' && toScene === 'auth' && from.path !== to.path) {
    const fromRank = AUTH_ORDER[from.path] ?? 0
    const toRank = AUTH_ORDER[to.path] ?? 0
    return { kind: 'auth-switch', direction: toRank < fromRank ? 'backward' : 'forward' }
  }
  return null
}

export function markHomeCtaTrigger(element: EventTarget | null): void {
  if (!(element instanceof Element)) return
  const trigger = element.closest<HTMLElement>('[data-vt-cta]')
  if (trigger) clickedHomeCta = trigger
}

function isInViewport(el: HTMLElement): boolean {
  const rect = el.getBoundingClientRect()
  return rect.width > 0 && rect.height > 0 && rect.bottom > 0 && rect.top < window.innerHeight
}

function clearActiveCtaMarkers(): void {
  if (typeof document === 'undefined') return
  document.querySelectorAll<HTMLElement>('[data-vt-cta-active]').forEach((el) => {
    delete el.dataset.vtCtaActive
  })
}

function markBestHomeCta(): void {
  clearActiveCtaMarkers()
  if (clickedHomeCta && clickedHomeCta.isConnected && isInViewport(clickedHomeCta)) {
    clickedHomeCta.dataset.vtCtaActive = 'true'
    clickedHomeCta = null
    return
  }
  clickedHomeCta = null
  const hero = document.querySelector<HTMLElement>('[data-vt-cta="hero"]')
  if (hero && isInViewport(hero)) {
    hero.dataset.vtCtaActive = 'true'
    return
  }
  const header = document.querySelector<HTMLElement>('[data-vt-cta="header"]')
  if (header && isInViewport(header)) {
    header.dataset.vtCtaActive = 'true'
  }
}

function applyTransitionDataset(kind: SceneTransitionKind, direction: TransitionDirection): void {
  const root = document.documentElement
  root.dataset.gcVt = kind
  root.dataset.gcVtDir = direction
}

function cleanupTransitionDataset(token: number): void {
  if (token !== activeTransitionToken) return
  const root = document.documentElement
  delete root.dataset.gcVt
  delete root.dataset.gcVtDir
  clearActiveCtaMarkers()
  activeTransition = null
}

export function consumeSeamlessConsoleEntry(): boolean {
  if (!seamlessConsoleEntry) return false
  seamlessConsoleEntry = false
  return true
}

export function registerIdentityCommitter(handler: () => void): () => void {
  identityCommitHandler = handler
  return () => {
    if (identityCommitHandler === handler) identityCommitHandler = null
  }
}

export function useSceneFallbackTransition(): Ref<string> {
  return fallbackTransitionName
}

function prefetchRoutePaths(router: Router, paths: string[]): Promise<void> {
  const routes = router.getRoutes()
  const jobs = paths.flatMap((path) => {
    if (prefetchedPaths.has(path)) return []
    const record = routes.find((item) => item.path === path)
    const component = record?.components?.default
    if (typeof component !== 'function') return []
    prefetchedPaths.add(path)
    return [(component as () => Promise<unknown>)().catch(() => {
      prefetchedPaths.delete(path)
    })]
  })
  return Promise.all(jobs).then(() => undefined)
}

function scheduleIdlePrefetch(router: Router, route: RouteLocationNormalized): void {
  const targets = SCENE_PREFETCH_MAP[route.path]
  if (!targets || targets.length === 0) return
  const run = () => {
    void prefetchRoutePaths(router, targets)
  }
  if (typeof window.requestIdleCallback === 'function') {
    window.requestIdleCallback(run, { timeout: 1000 })
  } else {
    window.setTimeout(run, 250)
  }
}

function installProactivePrefetch(router: Router): void {
  const handleIntent = (event: Event) => {
    const target = event.target
    if (!(target instanceof Element)) return

    // 悬停或聚焦任意站内路由链接时，立即预拉目标路由分包，避免点击瞬间才编译/解析 chunk。
    const anchor = target.closest<HTMLAnchorElement>('a[href]')
    if (anchor) {
      const href = anchor.getAttribute('href')
      if (href && href.startsWith('/')) {
        const cleanPath = href.split(/[?#]/)[0]
        if (cleanPath && !prefetchedPaths.has(cleanPath)) {
          void prefetchRoutePaths(router, [cleanPath])
        }
      }
      return
    }

    // 聚焦登录/注册表单输入或提交按钮时，提前预热控制台主包。
    if (target.closest('.auth-card input, .auth-card button[type="submit"]')) {
      void prefetchRoutePaths(router, ['/dashboard', '/admin/dashboard'])
    }
  }

  document.addEventListener('pointerover', handleIntent, { passive: true, capture: true })
  document.addEventListener('focusin', handleIntent, { passive: true, capture: true })
}

/**
 * 退出登录并衔接「控制台 → 登录页」过渡动画：先在控制台完整可见时完成登出接口并预加载登录页，
 * 再在同一个 View Transition 更新回调里清空本地会话并跳转，避免顶栏与侧栏在截图前闪空。
 */
export async function logoutWithTransition(router: Router, authStore: LogoutStoreLike): Promise<void> {
  const preloadLogin = prefetchRoutePaths(router, ['/login'])
  try {
    await authAPI.logout()
  } catch (err) {
    console.warn('Logout API call failed, clearing local session anyway', err)
  }
  await preloadLogin

  if (prefersReducedMotion() || !supportsViewTransition()) {
    fallbackTransitionName.value = !prefersReducedMotion() ? 'gc-scene-fade' : ''
    loggingOut = true
    try {
      await router.push('/login')
      authStore.clearAuth()
      identityCommitHandler?.()
    } finally {
      loggingOut = false
    }
    return
  }

  if (activeTransition) {
    activeTransition.skipTransition()
  }
  if (finishDomUpdate) {
    const flush = finishDomUpdate
    finishDomUpdate = null
    flush()
  }

  const token = ++activeTransitionToken
  manualTransitionActive = true
  fallbackTransitionName.value = ''
  applyTransitionDataset('console-to-auth', 'backward')

  const vt = startDocumentViewTransition(async () => {
    loggingOut = true
    try {
      await router.push('/login')
      authStore.clearAuth()
      identityCommitHandler?.()
      await nextTick()
    } finally {
      loggingOut = false
      manualTransitionActive = false
    }
  })

  activeTransition = vt
  vt.finished.finally(() => {
    cleanupTransitionDataset(token)
  })
  await vt.updateCallbackDone.catch(() => undefined)
}

/**
 * 安装跨场景 View Transitions 编排器（首页 ↔ 登录注册 ↔ 控制台）。
 */
export function installSceneTransitions(router: Router): void {
  if (routerInstalled || typeof document === 'undefined') return
  routerInstalled = true
  installProactivePrefetch(router)

  router.beforeResolve((to, from) => {
    if (manualTransitionActive) return

    const resolved = resolveTransition(from, to)
    if (!resolved) {
      fallbackTransitionName.value = ''
      identityCommitHandler?.()
      return
    }

    const { kind, direction } = resolved
    if (kind === 'auth-to-console' || kind === 'home-to-console') {
      seamlessConsoleEntry = true
    }

    if (prefersReducedMotion()) {
      fallbackTransitionName.value = ''
      identityCommitHandler?.()
      return
    }

    if (!supportsViewTransition()) {
      fallbackTransitionName.value = 'gc-scene-fade'
      identityCommitHandler?.()
      return
    }

    fallbackTransitionName.value = ''

    // 取消仍在进行的上一场过渡，保证快速连续切换不卡顿。
    if (activeTransition) {
      activeTransition.skipTransition()
    }
    if (finishDomUpdate) {
      const flush = finishDomUpdate
      finishDomUpdate = null
      flush()
    }

    const token = ++activeTransitionToken
    if (kind === 'home-to-auth' || kind === 'home-to-console') {
      markBestHomeCta()
    } else {
      clearActiveCtaMarkers()
    }
    applyTransitionDataset(kind, direction)

    return new Promise<void>((resolveGuard) => {
      let domReadyResolve!: () => void
      const domReady = new Promise<void>((resolve) => {
        domReadyResolve = resolve
      })
      finishDomUpdate = domReadyResolve

      const vt = startDocumentViewTransition(async () => {
        identityCommitHandler?.()
        resolveGuard()
        await domReady
        if (kind === 'auth-to-home' || kind === 'console-to-home') {
          markBestHomeCta()
        }
      })

      activeTransition = vt
      vt.finished.finally(() => {
        cleanupTransitionDataset(token)
      })
    })
  })

  router.afterEach(async (to) => {
    scheduleIdlePrefetch(router, to)
    if (!finishDomUpdate) {
      identityCommitHandler?.()
      return
    }
    const done = finishDomUpdate
    finishDomUpdate = null
    await nextTick()
    done()
  })

  router.onError(() => {
    if (finishDomUpdate) {
      const done = finishDomUpdate
      finishDomUpdate = null
      done()
    }
    cleanupTransitionDataset(activeTransitionToken)
  })
}

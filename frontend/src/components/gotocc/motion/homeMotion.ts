import motionConfig from '../../../../../home-login-motion.json'

export const homeLoginMotion = motionConfig

let installed = false

/**
 * 写入首页、登录页与跨场景 View Transitions 的 CSS 令牌，参数统一来自根目录 home-login-motion.json。
 */
export function installHomeLoginMotionVars(): void {
  if (installed || typeof document === 'undefined') return
  installed = true

  const root = document.documentElement.style
  const {
    easing,
    view_transition: vt,
    console_panels: panels,
    auth_card: auth,
    home_stage: home,
    hero_title: heroTitle,
    split_flap: splitFlap,
  } = motionConfig

  root.setProperty('--vt-ease-fluid', easing.fluid)
  root.setProperty('--vt-ease-enter', easing.enter)
  root.setProperty('--vt-ease-exit', easing.exit)
  root.setProperty('--vt-ease-spring', easing.spring)
  root.setProperty('--vt-ease-flap-down', easing.flap_down)
  root.setProperty('--vt-ease-flap-settle', easing.flap_settle)

  root.setProperty('--vt-home-to-auth-ms', `${vt.home_to_auth_ms}ms`)
  root.setProperty('--vt-auth-to-home-ms', `${vt.auth_to_home_ms}ms`)
  root.setProperty('--vt-auth-to-console-ms', `${vt.auth_to_console_ms}ms`)
  root.setProperty('--vt-console-to-auth-ms', `${vt.console_to_auth_ms}ms`)
  root.setProperty('--vt-auth-switch-ms', `${vt.auth_switch_ms}ms`)
  root.setProperty('--vt-home-to-console-ms', `${vt.home_to_console_ms}ms`)
  root.setProperty('--vt-console-to-home-ms', `${vt.console_to_home_ms}ms`)
  root.setProperty('--vt-fade-fallback-ms', `${vt.fade_fallback_ms}ms`)
  root.setProperty('--vt-old-exit-ratio', String(vt.old_exit_ratio))
  root.setProperty('--vt-new-enter-delay-ratio', String(vt.new_enter_delay_ratio))

  root.setProperty('--vt-console-sidebar-delay', `${panels.sidebar_delay_ms}ms`)
  root.setProperty('--vt-console-header-delay', `${panels.header_delay_ms}ms`)
  root.setProperty('--vt-console-main-delay', `${panels.main_delay_ms}ms`)
  root.setProperty('--vt-console-panel-ms', `${panels.panel_duration_ms}ms`)
  root.setProperty('--vt-console-sidebar-shift', `${panels.sidebar_shift_px}px`)
  root.setProperty('--vt-console-header-shift', `${panels.header_shift_px}px`)
  root.setProperty('--vt-console-main-shift', `${panels.main_shift_px}px`)
  root.setProperty('--vt-console-main-scale', String(panels.main_scale_from))

  root.setProperty('--vt-auth-enter-shift', `${auth.enter_shift_px}px`)
  root.setProperty('--vt-auth-exit-shift', `${auth.exit_shift_px}px`)
  root.setProperty('--vt-auth-switch-shift', `${auth.switch_shift_px}px`)
  root.setProperty('--vt-auth-morph-scale', String(auth.morph_scale_from))

  root.setProperty('--vt-home-enter-shift', `${home.enter_shift_px}px`)
  root.setProperty('--vt-home-exit-shift', `${home.exit_shift_px}px`)
  root.setProperty('--vt-home-card-stagger', `${home.card_stagger_ms}ms`)
  root.setProperty('--vt-home-card-enter-ms', `${home.card_enter_ms}ms`)
  root.setProperty('--vt-home-hover-ms', `${home.hover_ms}ms`)
  root.setProperty('--vt-home-press-ms', `${home.press_ms}ms`)
  root.setProperty('--vt-home-popover-ms', `${home.popover_ms}ms`)

  root.setProperty('--vt-hero-flip-ms', `${heroTitle.flip_ms}ms`)
  root.setProperty('--vt-flap-ms', `${splitFlap.flip_ms}ms`)
}

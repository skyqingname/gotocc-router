import type { ObjectDirective } from 'vue'

// 选项卡的选中指示条：容器底部一条主色细条，切换选项时从旧选项滑到新选项下面。
// 按 [aria-selected="true"] 的子项实际位置写入容器上的 --mark-x / --mark-w；
// 样式见 styles/console-hover.css 的 [data-slide-mark]。

interface SlideMarkState {
  observer: ResizeObserver
  lastSelected: HTMLElement | null
  lastX: number | null
  lastW: number | null
  frame: number
}

const states = new WeakMap<HTMLElement, SlideMarkState>()

function sync(container: HTMLElement) {
  const state = states.get(container)
  if (!state) return
  const selected = container.querySelector<HTMLElement>(':scope > [aria-selected="true"]')
  state.lastSelected = selected
  if (!selected || !selected.offsetWidth) {
    if (state.lastX !== null || state.lastW !== null) {
      state.lastX = null
      state.lastW = null
      container.removeAttribute('data-mark-ready')
    }
    return
  }
  const nextX = selected.offsetLeft
  const nextW = selected.offsetWidth
  if (state.lastX === nextX && state.lastW === nextW) return
  state.lastX = nextX
  state.lastW = nextW
  container.style.setProperty('--mark-x', `${nextX}px`)
  container.style.setProperty('--mark-w', `${nextW}px`)
  if (!container.hasAttribute('data-mark-ready')) {
    container.setAttribute('data-mark-ready', '')
  }
}

function scheduleSync(container: HTMLElement) {
  const state = states.get(container)
  if (!state || state.frame) return
  state.frame = requestAnimationFrame(() => {
    state.frame = 0
    sync(container)
  })
}

export const vSlideMark: ObjectDirective<HTMLElement> = {
  mounted(container) {
    container.setAttribute('data-slide-mark', '')
    const observer = new ResizeObserver(() => scheduleSync(container))
    states.set(container, {
      observer,
      lastSelected: null,
      lastX: null,
      lastW: null,
      frame: 0,
    })
    observer.observe(container)
    sync(container)
  },
  updated(container) {
    const state = states.get(container)
    if (!state) return
    const selected = container.querySelector<HTMLElement>(':scope > [aria-selected="true"]')
    if (selected === state.lastSelected) return
    scheduleSync(container)
  },
  beforeUnmount(container) {
    const state = states.get(container)
    if (!state) return
    if (state.frame) cancelAnimationFrame(state.frame)
    state.observer.disconnect()
    states.delete(container)
  },
}

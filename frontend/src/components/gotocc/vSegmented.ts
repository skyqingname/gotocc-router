import type { ObjectDirective } from 'vue'

// 分段控件的滑动底板：按选中项的实际位置设置 .segmented 上的 --segmented-* 变量，
// 样式见 styles/gotocc.css。移植自 TokenRouter（LGPL-3.0）。

interface SegmentedState {
  observer: ResizeObserver
  items: Set<HTMLElement>
  lastActive: HTMLElement | null
  lastValues: [number, number, number, number] | null
  frame: number
}

const states = new WeakMap<HTMLElement, SegmentedState>()
const properties = ['x', 'y', 'width', 'height'] as const

function collectItems(element: HTMLElement): { items: Set<HTMLElement>; active: HTMLElement | null } {
  const items = new Set<HTMLElement>()
  let active: HTMLElement | null = null
  for (let i = 0; i < element.children.length; i++) {
    const child = element.children[i]
    if (child instanceof HTMLElement && child.classList.contains('segmented-item')) {
      items.add(child)
      if (!active && child.classList.contains('segmented-item-active')) {
        active = child
      }
    }
  }
  return { items, active }
}

function syncObservedItems(state: SegmentedState, items: Set<HTMLElement>): boolean {
  let changed = items.size !== state.items.size
  for (const item of state.items) {
    if (!items.has(item)) {
      state.observer.unobserve(item)
      changed = true
    }
  }
  for (const item of items) {
    if (!state.items.has(item)) {
      state.observer.observe(item)
      changed = true
    }
  }
  state.items = items
  return changed
}

function applyIndicator(element: HTMLElement, state: SegmentedState, active: HTMLElement | null) {
  state.lastActive = active
  if (!active || !active.offsetWidth) {
    if (state.lastValues !== null) {
      state.lastValues = null
      element.removeAttribute('data-segmented-ready')
    }
    return
  }

  // offset 几何不受面板进场位移影响，坐标相对于轨道内边框。
  const nextValues: [number, number, number, number] = [
    active.offsetLeft,
    active.offsetTop,
    active.offsetWidth,
    active.offsetHeight,
  ]
  const prev = state.lastValues
  if (
    prev &&
    prev[0] === nextValues[0] &&
    prev[1] === nextValues[1] &&
    prev[2] === nextValues[2] &&
    prev[3] === nextValues[3]
  ) {
    return
  }

  state.lastValues = nextValues
  properties.forEach((property, index) => {
    element.style.setProperty(`--segmented-${property}`, `${nextValues[index]}px`)
  })
  if (!element.hasAttribute('data-segmented-ready')) {
    element.setAttribute('data-segmented-ready', '')
  }
}

function syncIndicator(element: HTMLElement) {
  const state = states.get(element)
  if (!state) return
  const { items, active } = collectItems(element)
  syncObservedItems(state, items)
  applyIndicator(element, state, active)
}

function scheduleSync(element: HTMLElement) {
  const state = states.get(element)
  if (!state || state.frame) return
  state.frame = requestAnimationFrame(() => {
    state.frame = 0
    syncIndicator(element)
  })
}

export const vSegmented: ObjectDirective<HTMLElement> = {
  mounted(element) {
    const observer = new ResizeObserver(() => scheduleSync(element))
    states.set(element, {
      observer,
      items: new Set(),
      lastActive: null,
      lastValues: null,
      frame: 0,
    })
    observer.observe(element)
    syncIndicator(element)
  },
  updated(element) {
    const state = states.get(element)
    if (!state) return
    const { items, active } = collectItems(element)
    const itemsChanged = syncObservedItems(state, items)
    // 父组件无关状态更新（如数字滚动）时，选中项与子项均未变化，绝不强制同步回流。
    if (!itemsChanged && active === state.lastActive) return
    scheduleSync(element)
  },
  beforeUnmount(element) {
    const state = states.get(element)
    if (!state) return
    if (state.frame) cancelAnimationFrame(state.frame)
    state.observer.disconnect()
    states.delete(element)
  },
}

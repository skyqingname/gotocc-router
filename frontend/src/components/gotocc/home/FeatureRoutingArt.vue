<template>
  <div ref="stageRef" class="gc-routing-stage">
    <svg class="gc-routing-svg" viewBox="0 0 280 176" preserveAspectRatio="none" fill="none" aria-hidden="true">
      <!-- 三条从网关分流到账号池节点的贝塞尔曲线 -->
      <path
        v-for="(lane, idx) in LANES"
        :key="`lane-${idx}`"
        :d="lane.d"
        class="gc-route-lane"
        :class="{
          'gc-route-lane-error': faultyIndex === idx,
          'gc-route-lane-boost': faultyIndex !== -1 && faultyIndex !== idx,
        }"
      />
    </svg>

    <!-- 纯 HTML GPU 合成层光点：完全规避 SVG 变换引发布局，每帧零 Layout -->
    <span
      v-for="idx in PULSE_COUNT"
      :key="`pulse-${idx}`"
      :ref="(el) => setPulseRef(el, idx - 1)"
      class="gc-route-pulse-dot console-data-mark"
      aria-hidden="true"
    ></span>

    <!-- 左侧统一网关入口 -->
    <div class="gc-route-gateway" :class="{ 'gc-route-gateway-rerouting': faultyIndex !== -1 }">
      <span class="gc-route-gw-dot console-data-mark"></span>
      <span class="gc-route-gw-label">API</span>
    </div>

    <!-- 右侧多账号池节点 -->
    <div class="gc-route-nodes">
      <div
        v-for="(node, idx) in nodes"
        :key="node.id"
        class="gc-route-node"
        :class="{
          'gc-route-node-error': faultyIndex === idx,
          'gc-route-node-boost': faultyIndex !== -1 && faultyIndex !== idx,
        }"
      >
        <span class="gc-route-node-icon">
          <ProviderIcon :brand="node.brand" size="12px" />
        </span>
        <span class="gc-route-node-name">{{ node.label }}</span>
        <span class="gc-route-node-status">
          {{ faultyIndex === idx ? '429' : 'OK' }}
        </span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch, type ComponentPublicInstance } from 'vue'
import ProviderIcon from '@/components/common/ProviderIcon.vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'
import { useViewportActive } from './useViewportActive'

interface BezierLane {
  d: string
  p0: [number, number]
  p1: [number, number]
  p2: [number, number]
  p3: [number, number]
}

const cfg = homeLoginMotion.feature_animations.routing
const nodes = cfg.nodes

const VIEW_W = 280
const VIEW_H = 176

const LANES: BezierLane[] = [
  { d: 'M 66 88 C 110 88, 122 40, 166 40', p0: [66, 88], p1: [110, 88], p2: [122, 40], p3: [166, 40] },
  { d: 'M 66 88 C 110 88, 124 88, 166 88', p0: [66, 88], p1: [110, 88], p2: [124, 88], p3: [166, 88] },
  { d: 'M 66 88 C 110 88, 122 136, 166 136', p0: [66, 88], p1: [110, 88], p2: [122, 136], p3: [166, 136] },
]

const PULSE_COUNT = 6

interface PulseState {
  lane: number
  t: number
}

const stageRef = ref<HTMLElement | null>(null)
const faultyIndex = ref(-1)
const pulseEls: Array<HTMLElement | null> = []

const { active, reducedMotion } = useViewportActive(stageRef, 0.05)

function setPulseRef(el: Element | ComponentPublicInstance | null, idx: number) {
  pulseEls[idx] = el instanceof HTMLElement ? el : null
}

const pulses: PulseState[] = Array.from({ length: PULSE_COUNT }, (_, idx) => ({
  lane: idx % 3,
  t: (idx / PULSE_COUNT) % 1,
}))

let scaleX = 1
let scaleY = 1
let resizeObserver: ResizeObserver | null = null
let frameId = 0
let lastTime = 0
let cycleElapsed = 0
let rrCursor = 0

function measureStage() {
  const stage = stageRef.value
  if (!stage) return
  const rect = stage.getBoundingClientRect()
  if (rect.width > 0 && rect.height > 0) {
    scaleX = rect.width / VIEW_W
    scaleY = rect.height / VIEW_H
  }
}

function cubicAt(lane: BezierLane, t: number): [number, number] {
  const u = 1 - t
  const tt = t * t
  const uu = u * u
  const uuu = uu * u
  const ttt = tt * t
  const x = uuu * lane.p0[0] + 3 * uu * t * lane.p1[0] + 3 * u * tt * lane.p2[0] + ttt * lane.p3[0]
  const y = uuu * lane.p0[1] + 3 * uu * t * lane.p1[1] + 3 * u * tt * lane.p2[1] + ttt * lane.p3[1]
  return [x * scaleX, y * scaleY]
}

function pickHealthyLane(blocked: number): number {
  const healthy = [0, 1, 2].filter((idx) => idx !== blocked)
  const chosen = healthy[rrCursor % healthy.length]
  rrCursor++
  return chosen
}

function renderPulses(blocked: number) {
  for (let i = 0; i < pulses.length; i++) {
    const el = pulseEls[i]
    if (!el) continue
    const p = pulses[i]
    const laneIdx = p.lane === blocked ? (blocked === 1 ? (i % 2 === 0 ? 0 : 2) : 0) : p.lane
    const [x, y] = cubicAt(LANES[laneIdx], p.t)
    const edgeFade = Math.min(1, p.t * 5, (1 - p.t) * 5)
    el.style.transform = `translate3d(${x.toFixed(1)}px, ${y.toFixed(1)}px, 0)`
    el.style.opacity = Math.max(0, edgeFade).toFixed(3)
  }
}

function stopLoop() {
  if (frameId) {
    cancelAnimationFrame(frameId)
    frameId = 0
  }
  lastTime = 0
}

function tick(now: number) {
  frameId = 0
  if (!active.value) return
  if (document.documentElement.hasAttribute('data-gc-vt')) {
    lastTime = now
    frameId = requestAnimationFrame(tick)
    return
  }
  const dt = lastTime ? Math.min(48, now - lastTime) : 16.67
  lastTime = now

  cycleElapsed = (cycleElapsed + dt) % cfg.failover_cycle_ms
  const ratio = cycleElapsed / cfg.failover_cycle_ms
  const nextFaulty = ratio >= cfg.error_start_ratio && ratio <= cfg.error_end_ratio ? 1 : -1
  if (faultyIndex.value !== nextFaulty) {
    faultyIndex.value = nextFaulty
  }

  const speedBoost = nextFaulty !== -1 ? 1.18 : 1
  const step = (dt / cfg.pulse_speed_ms) * speedBoost
  for (let i = 0; i < pulses.length; i++) {
    const p = pulses[i]
    p.t += step
    if (p.t >= 1) {
      p.t -= 1
      p.lane = pickHealthyLane(nextFaulty)
    } else if (p.lane === nextFaulty && p.t < 0.25) {
      p.lane = pickHealthyLane(nextFaulty)
    }
  }

  renderPulses(nextFaulty)
  frameId = requestAnimationFrame(tick)
}

function syncLoop() {
  stopLoop()
  if (reducedMotion.value) {
    faultyIndex.value = 1
    renderPulses(1)
    return
  }
  renderPulses(faultyIndex.value)
  if (active.value) {
    lastTime = 0
    frameId = requestAnimationFrame(tick)
  }
}

watch(active, syncLoop)

onMounted(() => {
  measureStage()
  if (stageRef.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => {
      measureStage()
      renderPulses(faultyIndex.value)
    })
    resizeObserver.observe(stageRef.value)
  }
  renderPulses(-1)
  syncLoop()
})

onBeforeUnmount(() => {
  stopLoop()
  resizeObserver?.disconnect()
  resizeObserver = null
})
</script>

<style scoped>
.gc-routing-stage {
  position: relative;
  width: 100%;
  height: 100%;
  overflow: hidden;
  contain: layout style paint;
}

.gc-routing-svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
}

.gc-route-lane {
  stroke: rgb(99 102 241 / 32%);
  stroke-width: 1.8;
  stroke-linecap: round;
  vector-effect: non-scaling-stroke;
  transition: stroke 260ms ease, stroke-opacity 260ms ease, stroke-width 260ms ease;
}

.gc-route-lane-boost {
  stroke: rgb(16 185 129 / 58%);
  stroke-width: 2.1;
}

.gc-route-lane-error {
  stroke: rgb(239 68 68 / 42%);
  stroke-dasharray: 4 4;
  stroke-width: 1.4;
}

.gc-route-pulse-dot {
  position: absolute;
  left: -3.5px;
  top: -3.5px;
  width: 7px;
  height: 7px;
  border-radius: 9999px;
  background-color: #6366f1;
  box-shadow: 0 0 0 3.5px rgb(99 102 241 / 24%);
  pointer-events: none;
  will-change: transform, opacity;
}

:global(.dark) .gc-route-pulse-dot {
  background-color: #a5b4fc;
  box-shadow: 0 0 0 3.5px rgb(165 180 252 / 26%);
}

.gc-route-gateway {
  position: absolute;
  left: 14px;
  top: 50%;
  transform: translateY(-50%);
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 32px;
  padding: 0 10px;
  border-radius: 10px;
  border: 1px solid rgb(99 102 241 / 34%);
  background-color: var(--surface-solid);
  box-shadow: 0 4px 12px -6px rgb(79 70 229 / 45%);
  transition: border-color 260ms ease, box-shadow 260ms ease;
}

.gc-route-gateway-rerouting {
  border-color: rgb(16 185 129 / 48%);
  box-shadow: 0 4px 14px -5px rgb(16 185 129 / 35%);
}

.gc-route-gw-dot {
  width: 7px;
  height: 7px;
  border-radius: 9999px;
  background-color: #6366f1;
}

.gc-route-gw-label {
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.04em;
  color: var(--surface-text);
}

.gc-route-nodes {
  position: absolute;
  right: 12px;
  top: 50%;
  transform: translateY(-50%);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.gc-route-node {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 104px;
  height: 34px;
  padding: 0 8px;
  border-radius: 10px;
  border: 1px solid var(--surface-edge);
  background-color: var(--surface-solid);
  box-shadow: 0 2px 8px -4px rgb(15 23 42 / 14%);
  transition: border-color 260ms ease, opacity 260ms ease, transform 260ms var(--vt-ease-fluid);
}

.gc-route-node-boost {
  border-color: rgb(16 185 129 / 42%);
}

.gc-route-node-error {
  border-color: rgb(239 68 68 / 55%);
  opacity: 0.86;
}

.gc-route-node-icon {
  display: flex;
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  background-color: var(--surface-soft);
}

.gc-route-node-name {
  font-size: 10px;
  font-weight: 600;
  color: var(--surface-text);
  white-space: nowrap;
}

.gc-route-node-status {
  margin-left: auto;
  padding: 1px 5px;
  border-radius: 9999px;
  font-size: 9px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  background-color: rgb(16 185 129 / 14%);
  color: #059669;
  transition: background-color 240ms ease, color 240ms ease;
}

:global(.dark) .gc-route-node-status {
  color: #34d399;
}

.gc-route-node-error .gc-route-node-status {
  background-color: rgb(239 68 68 / 16%);
  color: #dc2626;
}

:global(.dark) .gc-route-node-error .gc-route-node-status {
  background-color: rgb(239 68 68 / 28%);
  color: #fca5a5;
}
</style>

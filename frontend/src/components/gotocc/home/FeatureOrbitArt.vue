<template>
  <div
    ref="stageRef"
    class="gc-orbit-stage"
    @pointerenter="hovered = true"
    @pointerleave="hovered = false"
  >
    <!-- 两条错位倾角的椭圆光轨，营造立体缠绕感 -->
    <svg class="gc-orbit-tracks" viewBox="0 0 280 176" fill="none" aria-hidden="true">
      <defs>
        <linearGradient id="gc-orbit-grad-a" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#6366f1" stop-opacity="0.14" />
          <stop offset="50%" stop-color="#8b5cf6" stop-opacity="0.52" />
          <stop offset="100%" stop-color="#6366f1" stop-opacity="0.14" />
        </linearGradient>
        <linearGradient id="gc-orbit-grad-b" x1="100%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stop-color="#818cf8" stop-opacity="0.12" />
          <stop offset="50%" stop-color="#6366f1" stop-opacity="0.46" />
          <stop offset="100%" stop-color="#a78bfa" stop-opacity="0.14" />
        </linearGradient>
      </defs>
      <g v-for="(ring, rIdx) in rings" :key="`track-${rIdx}`" :transform="`translate(140 88) rotate(${ring.tilt_deg})`">
        <ellipse
          cx="0"
          cy="0"
          :rx="ring.rx"
          :ry="ring.ry"
          :stroke="rIdx === 0 ? 'url(#gc-orbit-grad-a)' : 'url(#gc-orbit-grad-b)'"
          stroke-width="1.35"
        />
        <ellipse
          cx="0"
          cy="0"
          :rx="ring.rx"
          :ry="ring.ry"
          stroke="currentColor"
          stroke-opacity="0.09"
          stroke-width="4"
        />
      </g>
    </svg>

    <!-- 中心 GoToCC 徽标（位于前后景轨道夹层 z-index: 10） -->
    <div class="gc-orbit-center">
      <span class="gc-orbit-center-halo" aria-hidden="true"></span>
      <span class="gc-orbit-center-core">
        <img :src="siteLogo || '/logo.png'" alt="" class="h-6 w-6 object-contain" />
      </span>
    </div>

    <!-- 轨道上的模型与厂商徽标：直接由 rAF 写 transform/opacity/zIndex，零 Vue 帧重渲染 -->
    <span
      v-for="(item, idx) in satellites"
      :key="item.key"
      :ref="(el) => setBadgeRef(el, idx)"
      class="gc-orbit-badge"
      aria-hidden="true"
    >
      <ProviderIcon :brand="item.brand" size="15px" />
    </span>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch, type ComponentPublicInstance } from 'vue'
import ProviderIcon from '@/components/common/ProviderIcon.vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'
import { useViewportActive } from './useViewportActive'

const props = withDefaults(defineProps<{
  siteLogo?: string
  hovered?: boolean
}>(), {
  hovered: false,
})

interface SatelliteMeta {
  key: string
  brand: string
  ringIndex: number
  baseAngle: number
  rx: number
  ry: number
  cosTilt: number
  sinTilt: number
  speedRad: number
}

const cfg = homeLoginMotion.feature_animations.orbit
const rings = cfg.rings
const DEG = Math.PI / 180

const satellites: SatelliteMeta[] = rings.flatMap((ring, ringIndex) => {
  const tiltRad = ring.tilt_deg * DEG
  const cosTilt = Math.cos(tiltRad)
  const sinTilt = Math.sin(tiltRad)
  const speedRad = ring.speed_deg_per_sec * DEG
  return ring.icons.map((brand, iconIndex) => ({
    key: `${ringIndex}-${brand}-${iconIndex}`,
    brand,
    ringIndex,
    baseAngle: (iconIndex / ring.icons.length) * Math.PI * 2 + ringIndex * 1.18,
    rx: ring.rx,
    ry: ring.ry,
    cosTilt,
    sinTilt,
    speedRad,
  }))
})

const stageRef = ref<HTMLElement | null>(null)
const hovered = ref(false)
const badgeEls: Array<HTMLElement | null> = []
const lastZ: number[] = []

const { active, reducedMotion } = useViewportActive(stageRef, 0.05)

function setBadgeRef(el: Element | ComponentPublicInstance | null, idx: number) {
  badgeEls[idx] = el instanceof HTMLElement ? el : null
}

let frameId = 0
let lastTime = 0
let phaseSeconds = 0.65
let currentSpeedScale = 1

function positionSatellites() {
  const minScale = cfg.depth_min_scale
  const maxScale = cfg.depth_max_scale
  const minOpacity = cfg.depth_min_opacity

  for (let i = 0; i < satellites.length; i++) {
    const el = badgeEls[i]
    if (!el) continue
    const sat = satellites[i]
    const angle = sat.baseAngle + sat.speedRad * phaseSeconds
    const cosA = Math.cos(angle)
    const sinA = Math.sin(angle)

    // 椭圆局部坐标 -> 按轨道倾角旋转
    const lx = cosA * sat.rx
    const ly = sinA * sat.ry
    const x = lx * sat.cosTilt - ly * sat.sinTilt
    const y = lx * sat.sinTilt + ly * sat.cosTilt

    // sinA ∈ [-1, 1] 表征前后景深度：-1 在中心 Logo 后方，+1 在前方
    const depth = (sinA + 1) * 0.5
    const scale = minScale + (maxScale - minScale) * depth
    const opacity = minOpacity + (1 - minOpacity) * depth
    const zIndex = sinA >= 0 ? 16 : 4

    el.style.transform = `translate3d(${x.toFixed(1)}px, ${y.toFixed(1)}px, 0) scale(${scale.toFixed(3)})`
    el.style.opacity = opacity.toFixed(3)
    if (lastZ[i] !== zIndex) {
      lastZ[i] = zIndex
      el.style.zIndex = String(zIndex)
    }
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
  const dt = lastTime ? Math.min(0.05, (now - lastTime) / 1000) : 0.0167
  lastTime = now

  // 悬停时平滑减速，移开后自然恢复原速
  const targetScale = (hovered.value || props.hovered) ? cfg.hover_speed_factor : 1
  currentSpeedScale += (targetScale - currentSpeedScale) * Math.min(1, dt * 7.5)
  phaseSeconds += dt * currentSpeedScale
  positionSatellites()

  frameId = requestAnimationFrame(tick)
}

function syncLoop() {
  stopLoop()
  positionSatellites()
  if (!reducedMotion.value && active.value) {
    lastTime = 0
    frameId = requestAnimationFrame(tick)
  }
}

watch(active, syncLoop)

onMounted(() => {
  positionSatellites()
  syncLoop()
})

onBeforeUnmount(stopLoop)
</script>

<style scoped>
.gc-orbit-stage {
  position: relative;
  width: 100%;
  height: 100%;
  overflow: hidden;
  contain: layout style paint;
  color: rgb(99 102 241);
}

.gc-orbit-tracks {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  z-index: 6;
  pointer-events: none;
}

.gc-orbit-center {
  position: absolute;
  left: 50%;
  top: 50%;
  z-index: 10;
  transform: translate(-50%, -50%);
  display: flex;
  align-items: center;
  justify-content: center;
}

.gc-orbit-center-halo {
  position: absolute;
  width: 64px;
  height: 64px;
  border-radius: 9999px;
  background: radial-gradient(circle, rgb(99 102 241 / 22%) 0%, rgb(139 92 246 / 6%) 55%, transparent 74%);
  pointer-events: none;
}

.gc-orbit-center-core {
  position: relative;
  display: flex;
  width: 44px;
  height: 44px;
  align-items: center;
  justify-content: center;
  border-radius: 14px;
  border: 1px solid rgb(99 102 241 / 28%);
  background-color: var(--surface-solid);
  box-shadow:
    0 8px 20px -10px rgb(79 70 229 / 42%),
    0 0 0 4px rgb(99 102 241 / 8%);
}

.gc-orbit-badge {
  position: absolute;
  left: 50%;
  top: 50%;
  margin-left: -15px;
  margin-top: -15px;
  display: flex;
  width: 30px;
  height: 30px;
  align-items: center;
  justify-content: center;
  border-radius: 9999px;
  border: 1px solid var(--surface-edge);
  background-color: var(--surface-solid);
  box-shadow: 0 4px 12px -4px rgb(15 23 42 / 18%);
  will-change: transform, opacity;
  pointer-events: none;
}

:global(.dark) .gc-orbit-badge {
  box-shadow: 0 6px 14px -4px rgb(0 0 0 / 54%);
}
</style>

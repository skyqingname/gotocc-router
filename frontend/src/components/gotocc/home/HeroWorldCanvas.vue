<template>
  <div ref="containerRef" class="gc-hero-world" aria-hidden="true">
    <canvas v-if="!fallbackOnly" ref="canvasRef" class="gc-hero-world-canvas"></canvas>
    <div v-else class="gc-hero-world-fallback"></div>
    <div class="gc-hero-world-wash"></div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'
import { useViewportActive } from './useViewportActive'

interface SphereDot {
  x: number
  y: number
  z: number
  land: boolean
}

interface HubPoint {
  name: string
  x: number
  y: number
  z: number
}

interface ActiveArc {
  from: number
  to: number
  progress: number
  speed: number
  lift: number
}

interface Ripple {
  hub: number
  age: number
}

const props = defineProps<{
  isDark: boolean
}>()

const cfg = homeLoginMotion.hero_globe
const containerRef = ref<HTMLElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)
const fallbackOnly = ref(false)

const { active, reducedMotion } = useViewportActive(containerRef, 0.02)

const DEG = Math.PI / 180
const TILT_RAD = cfg.tilt_deg * DEG
const COS_TILT = Math.cos(TILT_RAD)
const SIN_TILT = Math.sin(TILT_RAD)
const TWO_PI = Math.PI * 2

const HUB_COORDS: Array<{ name: string; lat: number; lon: number }> = [
  { name: 'San Francisco', lat: 37.77, lon: -122.42 },
  { name: 'New York', lat: 40.71, lon: -74.01 },
  { name: 'London', lat: 51.51, lon: -0.13 },
  { name: 'Frankfurt', lat: 50.11, lon: 8.68 },
  { name: 'Zurich', lat: 47.37, lon: 8.54 },
  { name: 'Beijing', lat: 39.90, lon: 116.41 },
  { name: 'Shanghai', lat: 31.23, lon: 121.47 },
  { name: 'Tokyo', lat: 35.68, lon: 139.65 },
  { name: 'Singapore', lat: 1.35, lon: 103.82 },
  { name: 'Sydney', lat: -33.87, lon: 151.21 },
]

const LAND_ZONES: Array<[number, number, number, number]> = [
  [44, -102, 20, 32],
  [22, -98, 12, 16],
  [-15, -60, 24, 18],
  [50, 14, 14, 24],
  [12, 20, 26, 22],
  [56, 86, 18, 52],
  [32, 108, 18, 28],
  [20, 78, 14, 14],
  [4, 112, 10, 18],
  [-25, 134, 13, 18],
]

function isLand(latDeg: number, lonDeg: number): boolean {
  for (let i = 0; i < LAND_ZONES.length; i++) {
    const [la, lo, rLa, rLo] = LAND_ZONES[i]
    const dLat = (latDeg - la) / rLa
    const dLon = (lonDeg - lo) / rLo
    if (dLat * dLat + dLon * dLon <= 1) return true
  }
  return false
}

function latLonToVec(latDeg: number, lonDeg: number): { x: number; y: number; z: number } {
  const lat = latDeg * DEG
  const lon = lonDeg * DEG
  const cosLat = Math.cos(lat)
  return {
    x: cosLat * Math.sin(lon),
    y: -Math.sin(lat),
    z: cosLat * Math.cos(lon),
  }
}

const hubs: HubPoint[] = HUB_COORDS.map((item) => ({
  name: item.name,
  ...latLonToVec(item.lat, item.lon),
}))

function buildDots(count: number): SphereDot[] {
  const list: SphereDot[] = []
  const goldenAngle = Math.PI * (3 - Math.sqrt(5))
  for (let i = 0; i < count; i++) {
    const y = 1 - (i / (count - 1)) * 2
    const radius = Math.sqrt(Math.max(0, 1 - y * y))
    const theta = goldenAngle * i
    const x = Math.cos(theta) * radius
    const z = Math.sin(theta) * radius
    const latDeg = Math.asin(-y) / DEG
    const lonDeg = Math.atan2(x, z) / DEG
    list.push({ x, y, z, land: isLand(latDeg, lonDeg) })
  }
  return list
}

let ctx: CanvasRenderingContext2D | null = null
let width = 0
let height = 0
let dpr = 1
let isMobile = false
let dots: SphereDot[] = []
let arcs: ActiveArc[] = []
let ripples: Ripple[] = []
let rotation = 0.55
let frameId = 0
let lastTime = 0
let resizeObserver: ResizeObserver | null = null
let arcCursor = 0
let cachedHalo: CanvasGradient | null = null
let cachedHaloDark = false
let cachedCx = 0
let cachedCy = 0
let cachedRadius = 0

// 复用的 4 个点阵桶，将 720 次 ctx.fill 合并为 4 次批绘制，显著压低每帧脚本耗时
const dotBuckets: Array<Array<number>> = [[], [], [], []]

function nextArc(initialProgress = 0): ActiveArc {
  const from = arcCursor % hubs.length
  const step = 2 + (arcCursor % 5)
  const to = (from + step) % hubs.length
  arcCursor++
  return {
    from,
    to,
    progress: initialProgress,
    speed: cfg.arc_speed * (0.82 + ((arcCursor * 37) % 36) / 100),
    lift: 0.24 + ((arcCursor * 19) % 18) / 100,
  }
}

function resetSceneGeometry() {
  const mobileNow = width < cfg.mobile_breakpoint_px
  const targetDots = mobileNow ? cfg.dot_count_mobile : cfg.dot_count_desktop
  const targetArcs = mobileNow ? cfg.arc_count_mobile : cfg.arc_count_desktop
  if (dots.length !== targetDots) {
    dots = buildDots(targetDots)
  }
  if (arcs.length !== targetArcs || mobileNow !== isMobile) {
    isMobile = mobileNow
    arcs = []
    for (let i = 0; i < targetArcs; i++) {
      arcs.push(nextArc(i / targetArcs))
    }
  }
  cachedCx = width * 0.5
  cachedRadius = isMobile
    ? Math.min(width * 0.56, height * 0.56)
    : Math.min(width * 0.36, height * 0.80, 380)
  cachedCy = isMobile ? height * 0.62 : height * 0.65
  cachedHalo = null
}

function ensureHalo(paletteHalo: string): CanvasGradient | null {
  if (!ctx) return null
  if (cachedHalo && cachedHaloDark === props.isDark) return cachedHalo
  const g = ctx.createRadialGradient(cachedCx, cachedCy, cachedRadius * 0.14, cachedCx, cachedCy, cachedRadius * 1.42)
  g.addColorStop(0, paletteHalo)
  g.addColorStop(1, 'rgba(99, 102, 241, 0)')
  cachedHalo = g
  cachedHaloDark = props.isDark
  return g
}

function project(x: number, y: number, z: number, cosR: number, sinR: number) {
  const rx = x * cosR + z * sinR
  const rz1 = -x * sinR + z * cosR
  const ry = y * COS_TILT - rz1 * SIN_TILT
  const rz = y * SIN_TILT + rz1 * COS_TILT
  const perspective = 2.85 / (2.85 - rz * 0.65)
  return {
    sx: cachedCx + rx * cachedRadius * perspective,
    sy: cachedCy + ry * cachedRadius * perspective,
    z: rz,
    scale: perspective,
  }
}

function slerpArcPoint(a: HubPoint, b: HubPoint, t: number, lift: number) {
  const dot = Math.min(1, Math.max(-1, a.x * b.x + a.y * b.y + a.z * b.z))
  const omega = Math.acos(dot)
  let x: number
  let y: number
  let z: number
  if (omega < 0.001) {
    x = a.x
    y = a.y
    z = a.z
  } else {
    const sinO = Math.sin(omega)
    const w0 = Math.sin((1 - t) * omega) / sinO
    const w1 = Math.sin(t * omega) / sinO
    x = a.x * w0 + b.x * w1
    y = a.y * w0 + b.y * w1
    z = a.z * w0 + b.z * w1
  }
  const altitude = 1 + Math.sin(t * Math.PI) * lift
  return { x: x * altitude, y: y * altitude, z: z * altitude }
}

function renderFrame(dtScale: number, advance: boolean) {
  if (!ctx || width <= 0 || height <= 0) return
  const palette = props.isDark ? cfg.dark : cfg.light

  if (advance) {
    rotation += cfg.rotation_speed * dtScale
    for (let i = 0; i < arcs.length; i++) {
      const arc = arcs[i]
      arc.progress += arc.speed * dtScale
      if (arc.progress >= 1.18) {
        ripples.push({ hub: arc.to, age: 0 })
        if (ripples.length > 6) ripples.shift()
        arcs[i] = nextArc(0)
      }
    }
    for (let i = ripples.length - 1; i >= 0; i--) {
      ripples[i].age += 0.022 * dtScale
      if (ripples[i].age >= 1) ripples.splice(i, 1)
    }
  }

  ctx.clearRect(0, 0, width, height)

  // 柔和氛围光晕 + 球体微弱轮廓边线
  const halo = ensureHalo(palette.halo)
  if (halo) {
    ctx.fillStyle = halo
    ctx.beginPath()
    ctx.arc(cachedCx, cachedCy, cachedRadius * 1.42, 0, TWO_PI)
    ctx.fill()
  }

  ctx.strokeStyle = palette.ring
  ctx.lineWidth = 1.1
  ctx.beginPath()
  ctx.arc(cachedCx, cachedCy, cachedRadius * 1.005, 0, TWO_PI)
  ctx.stroke()

  const cosR = Math.cos(rotation)
  const sinR = Math.sin(rotation)

  // 两条倾斜经纬轨道环
  for (const ringTilt of [0, 0.52]) {
    const sinT = Math.sin(ringTilt)
    const cosT = Math.cos(ringTilt)
    ctx.beginPath()
    const steps = 56
    for (let s = 0; s <= steps; s++) {
      const a = (s / steps) * TWO_PI
      const rx = Math.cos(a) * 1.15
      const sa = Math.sin(a) * 1.15
      const p = project(rx, sa * sinT, sa * cosT, cosR, sinR)
      if (s === 0) ctx.moveTo(p.sx, p.sy)
      else ctx.lineTo(p.sx, p.sy)
    }
    ctx.stroke()
  }

  // 点阵地球按陆地/海洋 + 前后半球分 4 桶合批绘制
  dotBuckets[0].length = 0
  dotBuckets[1].length = 0
  dotBuckets[2].length = 0
  dotBuckets[3].length = 0

  for (let i = 0; i < dots.length; i++) {
    const d = dots[i]
    const p = project(d.x, d.y, d.z, cosR, sinR)
    const depth = (p.z + 1) * 0.5
    if (depth < 0.14) continue
    const front = depth >= 0.54
    const bucketIdx = d.land ? (front ? 3 : 2) : (front ? 1 : 0)
    dotBuckets[bucketIdx].push(p.sx, p.sy)
  }

  const bucketSpec: Array<[string, number, number]> = [
    [palette.dot, 0.36, 1.05],
    [palette.dot, 0.68, 1.32],
    [palette.dot_land, 0.48, 1.38],
    [palette.dot_land, 0.96, 1.85],
  ]

  for (let b = 0; b < 4; b++) {
    const coords = dotBuckets[b]
    if (coords.length === 0) continue
    const [fill, alpha, rad] = bucketSpec[b]
    ctx.globalAlpha = alpha
    ctx.fillStyle = fill
    ctx.beginPath()
    for (let j = 0; j < coords.length; j += 2) {
      const sx = coords[j]
      const sy = coords[j + 1]
      ctx.moveTo(sx + rad, sy)
      ctx.arc(sx, sy, rad, 0, TWO_PI)
    }
    ctx.fill()
  }
  ctx.globalAlpha = 1

  // 城市枢纽节点（前半球亮灯）
  const projectedHubs = hubs.map((h) => project(h.x, h.y, h.z, cosR, sinR))
  ctx.fillStyle = palette.city
  for (let i = 0; i < projectedHubs.length; i++) {
    const p = projectedHubs[i]
    if (p.z < -0.06) continue
    const vis = Math.min(1, (p.z + 0.06) / 0.52)
    ctx.globalAlpha = vis * 0.92
    ctx.beginPath()
    ctx.arc(p.sx, p.sy, 2.4 * p.scale, 0, TWO_PI)
    ctx.fill()
    ctx.globalAlpha = vis * 0.28
    ctx.beginPath()
    ctx.arc(p.sx, p.sy, 5.8 * p.scale, 0, TWO_PI)
    ctx.fill()
  }
  ctx.globalAlpha = 1

  // 城市间发光请求弧线
  ctx.lineCap = 'round'
  for (let i = 0; i < arcs.length; i++) {
    const arc = arcs[i]
    const a = hubs[arc.from]
    const b = hubs[arc.to]
    const headT = Math.min(1, arc.progress)
    const tailT = Math.max(0, arc.progress - 0.44)
    if (headT <= tailT) continue

    const segments = 16
    const pts: Array<{ sx: number; sy: number; z: number }> = []
    for (let s = 0; s <= segments; s++) {
      const t = tailT + ((headT - tailT) * s) / segments
      const sp = slerpArcPoint(a, b, t, arc.lift)
      pts.push(project(sp.x, sp.y, sp.z, cosR, sinR))
    }

    const avgZ = (pts[0].z + pts[pts.length - 1].z) * 0.5
    if (avgZ < -0.35) continue
    const alpha = Math.min(1, Math.max(0.24, (avgZ + 0.45) * 0.92))

    const startP = pts[0]
    const endP = pts[pts.length - 1]
    const grad = ctx.createLinearGradient(startP.sx, startP.sy, endP.sx, endP.sy)
    grad.addColorStop(0, 'rgba(99, 102, 241, 0)')
    grad.addColorStop(0.5, palette.arc_start)
    grad.addColorStop(1, palette.arc_end)

    ctx.globalAlpha = alpha
    ctx.strokeStyle = grad
    ctx.lineWidth = isMobile ? 1.5 : 2.0
    ctx.beginPath()
    for (let s = 0; s < pts.length; s++) {
      if (s === 0) ctx.moveTo(pts[s].sx, pts[s].sy)
      else ctx.lineTo(pts[s].sx, pts[s].sy)
    }
    ctx.stroke()

    if (arc.progress <= 1.02 && endP.z > -0.2) {
      ctx.fillStyle = palette.pulse
      ctx.beginPath()
      ctx.arc(endP.sx, endP.sy, isMobile ? 2.2 : 2.8, 0, TWO_PI)
      ctx.fill()
      ctx.globalAlpha = alpha * 0.36
      ctx.beginPath()
      ctx.arc(endP.sx, endP.sy, isMobile ? 5.6 : 7.0, 0, TWO_PI)
      ctx.fill()
    }
  }

  // 请求到达城市时的柔和涟漪
  ctx.strokeStyle = palette.pulse
  ctx.lineWidth = 1.25
  for (let i = 0; i < ripples.length; i++) {
    const r = ripples[i]
    const p = projectedHubs[r.hub]
    if (!p || p.z < -0.1) continue
    ctx.globalAlpha = (1 - r.age) * 0.62
    ctx.beginPath()
    ctx.arc(p.sx, p.sy, 3 + r.age * 14, 0, TWO_PI)
    ctx.stroke()
  }
  ctx.globalAlpha = 1
}

function resizeCanvas() {
  const container = containerRef.value
  const canvas = canvasRef.value
  if (!container || !canvas) return
  const rect = container.getBoundingClientRect()
  width = Math.max(1, Math.round(rect.width))
  height = Math.max(1, Math.round(rect.height))
  dpr = Math.min(window.devicePixelRatio || 1, cfg.max_dpr)
  canvas.width = Math.round(width * dpr)
  canvas.height = Math.round(height * dpr)
  ctx = canvas.getContext('2d')
  if (!ctx) {
    fallbackOnly.value = true
    return
  }
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  resetSceneGeometry()
  renderFrame(1, false)
}

function stopLoop() {
  if (frameId) {
    cancelAnimationFrame(frameId)
    frameId = 0
  }
  lastTime = 0
}

function loop(now: number) {
  frameId = 0
  if (!active.value) return
  if (document.documentElement.hasAttribute('data-gc-vt')) {
    lastTime = now
    frameId = requestAnimationFrame(loop)
    return
  }
  const dt = lastTime ? Math.min(48, now - lastTime) : 16.67
  lastTime = now
  renderFrame(dt / 16.67, true)
  frameId = requestAnimationFrame(loop)
}

function syncLoop() {
  stopLoop()
  if (fallbackOnly.value) return
  if (reducedMotion.value) {
    renderFrame(1, false)
    return
  }
  if (active.value) {
    lastTime = 0
    frameId = requestAnimationFrame(loop)
  }
}

watch(active, syncLoop)
watch(() => props.isDark, () => {
  cachedHalo = null
  if (!frameId) renderFrame(1, false)
})

onMounted(() => {
  resizeCanvas()
  if (containerRef.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => resizeCanvas())
    resizeObserver.observe(containerRef.value)
  }
  syncLoop()
})

onBeforeUnmount(() => {
  stopLoop()
  resizeObserver?.disconnect()
  resizeObserver = null
})
</script>

<style scoped>
.gc-hero-world {
  position: absolute;
  inset: 0;
  z-index: 0;
  overflow: hidden;
  pointer-events: none;
  border-radius: inherit;
  contain: strict;
}

.gc-hero-world-canvas {
  display: block;
  width: 100%;
  height: 100%;
  opacity: 0.96;
}

.gc-hero-world-fallback {
  position: absolute;
  inset: 0;
  background: radial-gradient(62% 58% at 50% 62%, rgb(99 102 241 / 16%), rgb(139 92 246 / 8%) 46%, transparent 78%);
}

.gc-hero-world-wash {
  position: absolute;
  inset: 0;
  background: var(--console-hero-wash);
}
</style>

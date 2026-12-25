<template>
  <canvas ref="canvas" class="snow" :data-contained="contained || undefined" aria-hidden="true"></canvas>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { usePreferredReducedMotion } from '@vueuse/core'
import { christmasSnow } from './festive'

// 飘雪：默认铺满视口，contained 时只铺满父元素。只画圆点，不拦鼠标；页面在后台时浏览器自动停帧，
// 系统开启减少动态效果时画一帧静止的雪。
const props = defineProps<{ contained?: boolean; color?: string }>()
const canvas = ref<HTMLCanvasElement | null>(null)
const reduced = usePreferredReducedMotion()

interface Flake { x: number; y: number; radius: number; speed: number; phase: number; alpha: number }
const between = ([min, max]: number[]) => min! + Math.random() * (max! - min!)
const MOBILE_WIDTH = 640

let flakes: Flake[] = []
let width = 0
let height = 0
let frame = 0
let last = 0
let observer: ResizeObserver | undefined

function spawn(y: number): Flake {
  const radius = between(christmasSnow.radius)
  const [min, max] = christmasSnow.radius as [number, number]
  // 大片离得近：落得快、更实；小片离得远：慢、更淡。
  const depth = (radius - min) / (max - min)
  const [slow, fast] = christmasSnow.speed as [number, number]
  return { x: Math.random() * width, y, radius, speed: slow + (fast - slow) * depth, phase: Math.random() * Math.PI * 2, alpha: .45 + depth * .5 }
}

function resize() {
  const el = canvas.value!
  const box = el.getBoundingClientRect()
  const ratio = window.devicePixelRatio
  width = box.width
  height = box.height
  el.width = Math.round(width * ratio)
  el.height = Math.round(height * ratio)
  el.getContext('2d')!.setTransform(ratio, 0, 0, ratio, 0, 0)
  const full = width < MOBILE_WIDTH ? christmasSnow.mobile_flakes : christmasSnow.desktop_flakes
  const count = props.contained ? Math.round(full / 3) : full
  flakes = Array.from({ length: count }, () => spawn(Math.random() * height))
  draw(0)
}

function draw(seconds: number) {
  const ctx = canvas.value!.getContext('2d')!
  ctx.clearRect(0, 0, width, height)
  ctx.fillStyle = props.color ?? getComputedStyle(canvas.value!).color
  for (const [index, flake] of flakes.entries()) {
    flake.y += flake.speed * seconds
    flake.phase += seconds
    if (flake.y - flake.radius > height) flakes[index] = spawn(-flake.radius)
    ctx.globalAlpha = flake.alpha
    ctx.beginPath()
    ctx.arc(flake.x + Math.sin(flake.phase) * christmasSnow.sway * (flake.radius / 4), flake.y, flake.radius, 0, Math.PI * 2)
    ctx.fill()
  }
}

function tick(now: number) {
  draw(Math.min((now - last) / 1000, .05))
  last = now
  frame = requestAnimationFrame(tick)
}

onMounted(() => {
  observer = new ResizeObserver(resize)
  observer.observe(canvas.value!)
  resize()
  if (reduced.value === 'reduce') return
  last = performance.now()
  frame = requestAnimationFrame(tick)
})
onBeforeUnmount(() => {
  cancelAnimationFrame(frame)
  observer?.disconnect()
})
</script>

<style scoped>
/* 浅色界面里白雪看不见，用淡冰蓝；深色界面用白。 */
.snow { position: fixed; inset: 0; z-index: 30; height: 100%; width: 100%; pointer-events: none; color: #a9c6e8; }
.snow[data-contained] { position: absolute; z-index: auto; color: white; }
.dark .snow { color: white; }
</style>

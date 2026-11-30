<template>
  <span class="flap-value">
    <span class="sr-only">{{ value }}</span>
    <span v-if="!digits.length" aria-hidden="true" class="flap-plain">{{ value }}</span>
    <template v-else>
      <!-- 翻页牌：每位数字一块石墨色翻片，中间一道合页；小数点不占翻片，单位和加号跟在后面。 -->
      <span aria-hidden="true" class="flap-row" :style="{ '--flap-half-ms': `${halfMs}ms` }">
        <template v-for="(tile, index) in tiles" :key="index">
          <span v-if="tile.dot" class="flap-dot"></span>
          <span v-else class="flap-tile">
            <span class="flap-half flap-top"><span class="flap-glyph">{{ tile.step ? tile.next : tile.shown }}</span></span>
            <span class="flap-half flap-bottom"><span class="flap-glyph">{{ tile.shown }}</span></span>
            <template v-if="tile.step">
              <span :key="`top-${tile.step}`" class="flap-half flap-leaf-top"><span class="flap-glyph">{{ tile.shown }}</span></span>
              <span :key="`bottom-${tile.step}`" class="flap-half flap-leaf-bottom"><span class="flap-glyph">{{ tile.next }}</span></span>
            </template>
            <span class="flap-hinge"></span>
          </span>
        </template>
      </span>
      <span v-if="unit || plus" aria-hidden="true" class="flap-suffix">
        <span v-if="unit" class="flap-unit">{{ unit }}</span><span v-if="plus" class="flap-plus">+</span>
      </span>
    </template>
  </span>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'

// 首页数字卡的翻页牌：首次出现和鼠标移上卡片时，各位数字从左到右错峰往前翻几页，停在真实数值上。
// 节奏参数在根目录 home-login-motion.json 的 split_flap。

interface FlapTile {
  dot: boolean
  shown: string
  next: string
  target: string
  // 每翻一页加一，作为两片翻叶的 key，让动画从头播放；0 表示静止。
  step: number
}

const props = withDefaults(defineProps<{
  value: string
  loading?: boolean
  cardIndex?: number
  triggerKey?: number
}>(), {
  loading: false,
  cardIndex: 0,
  triggerKey: 0,
})

const cfg = homeLoginMotion.split_flap
const halfMs = cfg.flip_ms / 2

// 「6203.9万+」拆成数字段「6203.9」、单位「万」和加号；加载中「...」和无数据「—」没有数字段，按原文显示。
const parts = computed(() => {
  const match = /^([0-9][0-9.]*)(.*?)(\+?)$/.exec(props.loading ? '' : props.value)
  return match ? { digits: match[1]!, unit: match[2]!, plus: match[3] === '+' } : { digits: '', unit: '', plus: false }
})
const digits = computed(() => parts.value.digits)
const unit = computed(() => parts.value.unit)
const plus = computed(() => parts.value.plus)

const tiles = ref<FlapTile[]>([])
const timers = new Set<number>()
let flipping = false
let played = false

function later(fn: () => void, ms: number) {
  const id = window.setTimeout(() => {
    timers.delete(id)
    fn()
  }, ms)
  timers.add(id)
}

function stopAll() {
  timers.forEach(id => window.clearTimeout(id))
  timers.clear()
  flipping = false
}

function settle(text: string) {
  tiles.value = Array.from(text).map(ch => ({ dot: ch === '.', shown: ch, next: ch, target: ch, step: 0 }))
}

// 目标数字往前倒推 pages 页作为起点，逐页翻到目标。
function pagesTo(target: string, pages: number): string[] {
  const end = Number(target)
  return Array.from({ length: pages + 1 }, (_, i) => String((end - pages + i + 10) % 10))
}

function play(text: string, pages: number, delayMs: number) {
  stopAll()
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    settle(text)
    return
  }
  const chars = Array.from(text)
  const sequences = chars.map(ch => (ch === '.' ? [ch] : pagesTo(ch, pages)))
  tiles.value = chars.map((ch, i) => ({ dot: ch === '.', shown: sequences[i]![0]!, next: sequences[i]![0]!, target: ch, step: 0 }))
  flipping = true
  let finish = delayMs
  let digitIndex = 0
  chars.forEach((ch, i) => {
    if (ch === '.') return
    const start = delayMs + digitIndex * cfg.char_stagger_ms
    digitIndex += 1
    sequences[i]!.slice(1).forEach((page, p) => {
      const at = start + p * cfg.flip_ms
      later(() => {
        const tile = tiles.value[i]!
        tile.next = page
        tile.step += 1
      }, at)
      later(() => {
        const tile = tiles.value[i]!
        tile.shown = page
        if (page === tile.target) tile.step = 0
      }, at + cfg.flip_ms)
      finish = Math.max(finish, at + cfg.flip_ms)
    })
  })
  later(() => {
    flipping = false
  }, finish)
}

watch(digits, text => {
  if (!text) {
    stopAll()
    tiles.value = []
    return
  }
  if (played) {
    play(text, 1, 0)
    return
  }
  played = true
  play(text, cfg.initial_cycles, props.cardIndex * cfg.card_stagger_ms)
}, { immediate: true })

watch(() => props.triggerKey, (next, prev) => {
  if (next > 0 && next !== prev && !flipping && digits.value) play(digits.value, cfg.hover_cycles, 0)
})

onBeforeUnmount(stopAll)
</script>

<style scoped>
.flap-value {
  display: inline-flex;
  align-items: flex-end;
  gap: 0.4rem;
  --flap-w: clamp(15px, 4vw, 27px);
  --flap-h: clamp(25px, 6vw, 40px);
  --flap-radius: 6px;
  /* 石墨翻片带一点靛紫，和品牌色同一调子；深色模式下边缘多一道浅线和卡片分开。
     渐变用 background-image：构建时的卡片透明度处理会把 background 简写里的变量包进 color-mix，渐变放进去就失效。 */
  --flap-top: linear-gradient(180deg, #363345 0%, #2c2a39 100%);
  --flap-bottom: linear-gradient(180deg, #252330 0%, #1d1c27 100%);
  --flap-ink: #fbfaff;
  --flap-edge: transparent;
}

.dark .flap-value {
  --flap-top: linear-gradient(180deg, #3d3a4d 0%, #333142 100%);
  --flap-bottom: linear-gradient(180deg, #2b2938 0%, #24222f 100%);
  --flap-edge: rgb(255 255 255 / 7%);
}

.flap-plain {
  font-size: clamp(1.25rem, 3vw, 1.6rem);
  font-weight: 700;
  line-height: var(--flap-h);
  color: var(--surface-text);
}

.flap-row {
  display: inline-flex;
  align-items: flex-end;
  gap: clamp(2px, 0.4vw, 3px);
}

.flap-tile {
  position: relative;
  width: var(--flap-w);
  height: var(--flap-h);
  border-radius: var(--flap-radius);
  font-size: calc(var(--flap-h) * 0.62);
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  color: var(--flap-ink);
  perspective: 240px;
  box-shadow:
    0 0 0 1px var(--flap-edge),
    0 1px 1.5px rgb(17 16 26 / 30%),
    0 6px 12px -6px rgb(17 16 26 / 45%);
}

.flap-half {
  position: absolute;
  left: 0;
  right: 0;
  height: 50%;
  overflow: hidden;
  backface-visibility: hidden;
  -webkit-backface-visibility: hidden;
}

.flap-glyph {
  position: absolute;
  left: 0;
  right: 0;
  height: 200%;
  display: flex;
  align-items: center;
  justify-content: center;
  line-height: 1;
}

.flap-top,
.flap-leaf-top {
  top: 0;
  border-radius: var(--flap-radius) var(--flap-radius) 0 0;
  background-image: var(--flap-top);
}

.flap-bottom,
.flap-leaf-bottom {
  bottom: 0;
  border-radius: 0 0 var(--flap-radius) var(--flap-radius);
  background-image: var(--flap-bottom);
}

.flap-top .flap-glyph,
.flap-leaf-top .flap-glyph {
  top: 0;
}

.flap-bottom .flap-glyph,
.flap-leaf-bottom .flap-glyph {
  bottom: 0;
}

/* 上半页顶边一道细高光，像纸牌的边。 */
.flap-top::before {
  content: '';
  position: absolute;
  inset: 0 0 auto;
  height: 1px;
  background: rgb(255 255 255 / 10%);
}

/* 合页：一道暗缝加下方一线反光，两端各一颗小铆钉。 */
.flap-hinge {
  position: absolute;
  left: 0;
  right: 0;
  top: calc(50% - 0.5px);
  z-index: 6;
  height: 1px;
  background: rgb(8 8 14 / 70%);
  box-shadow: 0 1px 0 rgb(255 255 255 / 6%);
  pointer-events: none;
}

.flap-hinge::before,
.flap-hinge::after {
  content: '';
  position: absolute;
  top: -2px;
  width: 2px;
  height: 5px;
  border-radius: 1px;
  background: #121119;
}

.flap-hinge::before {
  left: 0;
}

.flap-hinge::after {
  right: 0;
}

/* 翻页：旧数字的上半页往下翻倒，接着新数字的下半页落下盖住旧的下半页；翻动时页面由亮变暗。 */
.flap-leaf-top {
  z-index: 4;
  transform-origin: 50% 100%;
  animation: flap-fall var(--flap-half-ms) cubic-bezier(0.55, 0, 0.9, 0.45) forwards;
}

.flap-leaf-bottom {
  z-index: 5;
  transform-origin: 50% 0;
  transform: rotateX(90deg);
  animation: flap-land var(--flap-half-ms) cubic-bezier(0.2, 0.7, 0.35, 1.25) var(--flap-half-ms) forwards;
}

.flap-leaf-top::after,
.flap-leaf-bottom::after {
  content: '';
  position: absolute;
  inset: 0;
  pointer-events: none;
}

.flap-leaf-top::after {
  background: linear-gradient(180deg, transparent, rgb(0 0 0 / 55%));
  opacity: 0;
  animation: flap-shade-in var(--flap-half-ms) ease-in forwards;
}

.flap-leaf-bottom::after {
  background: linear-gradient(180deg, rgb(0 0 0 / 45%), transparent);
  animation: flap-shade-out var(--flap-half-ms) ease-out var(--flap-half-ms) forwards;
}

@keyframes flap-fall {
  to { transform: rotateX(-90deg); }
}

@keyframes flap-land {
  to { transform: rotateX(0deg); }
}

@keyframes flap-shade-in {
  to { opacity: 1; }
}

@keyframes flap-shade-out {
  to { opacity: 0; }
}

.flap-dot {
  width: 5px;
  height: 5px;
  margin: 0 1px 3px;
  border-radius: 1.5px;
  background: var(--surface-text);
  opacity: 0.75;
}

.flap-suffix {
  display: inline-flex;
  align-items: baseline;
  padding-bottom: 1px;
  font-size: calc(var(--flap-h) * 0.5);
  font-weight: 700;
  line-height: 1;
}

.flap-unit {
  color: var(--surface-text);
}

.flap-plus {
  @apply ml-px bg-gradient-primary bg-clip-text text-transparent;
}
</style>

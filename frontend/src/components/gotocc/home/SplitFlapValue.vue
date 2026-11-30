<template>
  <span class="gc-flap-group" :aria-label="value">
    <span class="sr-only">{{ value }}</span>
    <span
      v-for="(tile, idx) in tiles"
      :key="`${idx}-${tile.isPunct ? 'p' : 'c'}`"
      aria-hidden="true"
      class="gc-flap-slot"
      :class="{
        'gc-flap-slot-punct': tile.isPunct,
        'gc-flap-slot-wide': tile.isWide,
      }"
    >
      <template v-if="tile.isPunct">
        <span class="gc-flap-punct-char">{{ tile.current }}</span>
      </template>
      <template v-else>
        <!-- 静态上半页：翻页中提前露出的目标字符 -->
        <span class="gc-flap-half gc-flap-top">
          <span class="gc-flap-glyph"><span hidden></span>{{ tile.animPhase ? tile.next : tile.current }}</span>
        </span>
        <!-- 静态下半页：翻页中等待被下半叶覆盖的旧字符 -->
        <span class="gc-flap-half gc-flap-bottom">
          <span class="gc-flap-glyph"><span hidden></span>{{ tile.current }}</span>
        </span>
        <!-- 常驻翻页叶片，靠交替动画名触发 3D 翻落，零 DOM 增删与重排 -->
        <span
          class="gc-flap-half gc-flap-leaf-top"
          :class="tile.animPhase === 1 ? 'gc-flap-top-a' : tile.animPhase === 2 ? 'gc-flap-top-b' : 'gc-flap-leaf-idle'"
        >
          <span class="gc-flap-glyph"><span hidden></span>{{ tile.current }}</span>
        </span>
        <span
          class="gc-flap-half gc-flap-leaf-bottom"
          :class="tile.animPhase === 1 ? 'gc-flap-bot-a' : tile.animPhase === 2 ? 'gc-flap-bot-b' : 'gc-flap-leaf-idle'"
        >
          <span class="gc-flap-glyph"><span hidden></span>{{ tile.next }}</span>
        </span>
        <span class="gc-flap-seam"></span>
      </template>
    </span>
  </span>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'

interface FlapTileState {
  current: string
  next: string
  animPhase: 0 | 1 | 2
  isPunct: boolean
  isWide: boolean
}

const props = withDefaults(
  defineProps<{
    value: string
    loading?: boolean
    cardIndex?: number
    triggerKey?: number
  }>(),
  {
    loading: false,
    cardIndex: 0,
    triggerKey: 0,
  },
)

const cfg = homeLoginMotion.split_flap
const DIGIT_RE = /^[0-9]$/
const WIDE_CHAR_RE = /[\u4e00-\u9fff]/

const tiles = ref<FlapTileState[]>([])
const timers = new Set<number>()
let hasPlayedInitial = false
let isBusy = false

function isReducedMotion(): boolean {
  return typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function clearAllTimers() {
  timers.forEach((id) => window.clearTimeout(id))
  timers.clear()
  isBusy = false
}

function schedule(fn: () => void, ms: number) {
  const id = window.setTimeout(() => {
    timers.delete(id)
    fn()
  }, ms)
  timers.add(id)
}

function buildStaticTiles(text: string): FlapTileState[] {
  return Array.from(text).map((ch) => ({
    current: ch,
    next: ch,
    animPhase: 0,
    isPunct: ch === '.' || ch === ',',
    isWide: WIDE_CHAR_RE.test(ch),
  }))
}

function buildFlipSequence(targetChar: string, cycles: number): string[] {
  if (DIGIT_RE.test(targetChar)) {
    const targetDigit = Number(targetChar)
    const seq: string[] = []
    for (let step = cycles; step >= 0; step--) {
      seq.push(String((targetDigit - step + 10) % 10))
    }
    return seq
  }
  if (targetChar === '+' || targetChar === '—') {
    return ['·', targetChar]
  }
  return [targetChar, targetChar]
}

function playCascade(text: string, cycles: number, baseDelayMs: number) {
  clearAllTimers()
  const chars = Array.from(text)
  if (!chars.length) {
    tiles.value = []
    return
  }

  if (isReducedMotion() || props.loading || text === '...') {
    tiles.value = buildStaticTiles(text)
    return
  }

  isBusy = true
  const sequences = chars.map((ch) => (ch === '.' || ch === ',' ? [ch] : buildFlipSequence(ch, cycles)))

  tiles.value = chars.map((ch, idx) => ({
    current: sequences[idx][0] ?? ch,
    next: ch,
    animPhase: 0,
    isPunct: ch === '.' || ch === ',',
    isWide: WIDE_CHAR_RE.test(ch),
  }))

  let maxEndMs = baseDelayMs
  const stepStride = cfg.flip_ms + 18

  chars.forEach((ch, idx) => {
    if (ch === '.' || ch === ',') return
    const seq = sequences[idx]
    const steps = seq.length - 1
    if (steps <= 0) return

    const charStart = baseDelayMs + idx * cfg.char_stagger_ms
    for (let s = 0; s < steps; s++) {
      const stepStart = charStart + s * stepStride
      const fromChar = seq[s]
      const toChar = seq[s + 1]
      const nextPhase: 1 | 2 = s % 2 === 0 ? 1 : 2

      schedule(() => {
        const slot = tiles.value[idx]
        if (!slot) return
        slot.current = fromChar
        slot.next = toChar
        slot.animPhase = nextPhase
      }, stepStart)

      schedule(() => {
        const slot = tiles.value[idx]
        if (!slot) return
        slot.current = toChar
        slot.animPhase = 0
      }, stepStart + cfg.flip_ms)

      const endTime = stepStart + cfg.flip_ms
      if (endTime > maxEndMs) maxEndMs = endTime
    }
  })

  schedule(() => {
    isBusy = false
  }, maxEndMs + 24)
}

function triggerHoverFlip() {
  if (isBusy || props.loading || !props.value || props.value === '...') return
  playCascade(props.value, cfg.hover_cycles, 0)
}

watch(
  [() => props.value, () => props.loading],
  ([val, loading]) => {
    if (loading || val === '...') {
      clearAllTimers()
      tiles.value = buildStaticTiles(val)
      return
    }
    if (!hasPlayedInitial) {
      hasPlayedInitial = true
      playCascade(val, cfg.initial_cycles, props.cardIndex * cfg.card_stagger_ms)
    } else {
      playCascade(val, 1, 0)
    }
  },
  { immediate: true },
)

watch(
  () => props.triggerKey,
  (next, prev) => {
    if (next !== prev && next > 0) {
      triggerHoverFlip()
    }
  },
)

defineExpose({ flip: triggerHoverFlip })

onBeforeUnmount(clearAllTimers)
</script>

<style scoped>
.gc-flap-group {
  display: inline-flex;
  align-items: center;
  flex-wrap: nowrap;
  gap: 2.5px;
  font-variant-numeric: tabular-nums;
}

@media (min-width: 640px) {
  .gc-flap-group {
    gap: 3px;
  }
}

.gc-flap-slot {
  position: relative;
  display: inline-block;
  width: clamp(16px, 3.6vw, 24px);
  height: clamp(27px, 5.4vw, 38px);
  border-radius: 5px;
  font-size: clamp(0.92rem, 2.35vw, 1.38rem);
  font-weight: 700;
  line-height: clamp(27px, 5.4vw, 38px);
  letter-spacing: -0.02em;
  perspective: 340px;
  transform-style: preserve-3d;
  contain: layout style;
  box-shadow:
    0 1px 0 0 rgb(15 23 42 / 10%),
    0 2.5px 4px -2px rgb(15 23 42 / 16%);
}

:global(.dark) .gc-flap-slot {
  box-shadow:
    0 1px 0 0 rgb(0 0 0 / 55%),
    0 3px 6px -2px rgb(0 0 0 / 52%);
}

.gc-flap-slot-wide {
  width: clamp(20px, 4.4vw, 29px);
  font-size: clamp(0.8rem, 2vw, 1.15rem);
}

.gc-flap-slot-punct {
  width: clamp(6px, 1.4vw, 9px);
  box-shadow: none;
  display: inline-flex;
  align-items: flex-end;
  justify-content: center;
}

.gc-flap-punct-char {
  display: inline-block;
  line-height: 1;
  padding-bottom: 3px;
  font-weight: 800;
  color: var(--surface-text);
}

.gc-flap-half {
  position: absolute;
  left: 0;
  right: 0;
  height: 50%;
  overflow: hidden;
  border: 1px solid var(--surface-edge);
  backface-visibility: hidden;
  -webkit-backface-visibility: hidden;
  color: var(--surface-text);
}

.gc-flap-glyph {
  position: absolute;
  left: 0;
  right: 0;
  height: 200%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.gc-flap-top,
.gc-flap-leaf-top {
  top: 0;
  border-bottom: none;
  border-radius: 5px 5px 0 0;
  background-color: var(--console-flap-top);
}

.gc-flap-top .gc-flap-glyph,
.gc-flap-leaf-top .gc-flap-glyph {
  top: 0;
}

.gc-flap-bottom,
.gc-flap-leaf-bottom {
  bottom: 0;
  border-top: none;
  border-radius: 0 0 5px 5px;
  background-color: var(--console-flap-bottom);
}

.gc-flap-bottom .gc-flap-glyph,
.gc-flap-leaf-bottom .gc-flap-glyph {
  bottom: 0;
}

/* 翻页中线折痕与微高光 */
.gc-flap-seam {
  position: absolute;
  left: 1px;
  right: 1px;
  top: 50%;
  z-index: 6;
  height: 1px;
  background: var(--console-flap-seam);
  box-shadow: 0 1px 0 var(--console-flap-highlight);
  pointer-events: none;
}

.gc-flap-leaf-idle {
  visibility: hidden;
  pointer-events: none;
}

.gc-flap-leaf-top {
  z-index: 4;
  transform-origin: center bottom;
  will-change: transform;
}

.gc-flap-leaf-bottom {
  z-index: 5;
  transform-origin: center top;
  transform: rotateX(90deg);
  will-change: transform;
}

.gc-flap-top-a {
  animation: gc-flap-fold-top-a calc(var(--vt-flap-ms, 230ms) * 0.5) var(--vt-ease-flap-down) forwards;
}

.gc-flap-top-b {
  animation: gc-flap-fold-top-b calc(var(--vt-flap-ms, 230ms) * 0.5) var(--vt-ease-flap-down) forwards;
}

.gc-flap-bot-a {
  animation: gc-flap-fold-bot-a calc(var(--vt-flap-ms, 230ms) * 0.5) var(--vt-ease-flap-settle) calc(var(--vt-flap-ms, 230ms) * 0.5) forwards;
}

.gc-flap-bot-b {
  animation: gc-flap-fold-bot-b calc(var(--vt-flap-ms, 230ms) * 0.5) var(--vt-ease-flap-settle) calc(var(--vt-flap-ms, 230ms) * 0.5) forwards;
}

@keyframes gc-flap-fold-top-a {
  0% { transform: rotateX(0deg); }
  100% { transform: rotateX(-90deg); }
}

@keyframes gc-flap-fold-top-b {
  0% { transform: rotateX(0deg); }
  100% { transform: rotateX(-90deg); }
}

@keyframes gc-flap-fold-bot-a {
  0% { transform: rotateX(90deg); }
  100% { transform: rotateX(0deg); }
}

@keyframes gc-flap-fold-bot-b {
  0% { transform: rotateX(90deg); }
  100% { transform: rotateX(0deg); }
}

@media (prefers-reduced-motion: reduce) {
  .gc-flap-leaf-top,
  .gc-flap-leaf-bottom {
    animation: none !important;
    visibility: hidden !important;
  }
}
</style>

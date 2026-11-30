<template>
  <span class="roll-value">
    <span class="sr-only">{{ value }}</span>
    <span v-if="!digits" aria-hidden="true" class="roll-plain">{{ value }}</span>
    <!-- 滚轮数字：每位数字是一条 0–9 的竖条，在一格高的窗口里滚动，停在真实数值上；小数点、单位和加号不滚。 -->
    <span v-else aria-hidden="true" class="roll-row">
      <template v-for="(slot, index) in slots" :key="index">
        <span v-if="slot.dot" class="roll-dot">.</span>
        <span v-else class="roll-slot">
          <span class="roll-strip" :class="{ 'roll-strip-moving': slot.moving }" :style="{ '--roll-pos': slot.pos, '--roll-delay': `${slot.delay}ms` }">
            <span v-for="n in stripLength" :key="n" class="roll-digit">{{ (n - 1) % 10 }}</span>
          </span>
        </span>
      </template>
      <span v-if="unit" class="roll-unit">{{ unit }}</span>
      <span v-if="plus" class="roll-plus">+</span>
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'

// 首页数字卡：首次出现时各位数字从左到右错峰滚几圈停在真实数值上，鼠标移上卡片再滚一圈。
// 只改每条竖条的位移，由浏览器在合成层上播放，不逐帧改文字。节奏参数在根目录 home-login-motion.json 的 stat_roll。

interface RollSlot {
  dot: boolean
  // 竖条停在第几个数字（第一圈的 0–9 之后接着下一圈）。
  pos: number
  delay: number
  moving: boolean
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

const cfg = homeLoginMotion.stat_roll
// 竖条长度够滚最多的圈数再停到目标数字。
const stripLength = (Math.max(cfg.initial_turns, cfg.hover_turns) + 1) * 10

// 「6203.9万+」拆成数字段「6203.9」、单位「万」和加号；加载中「...」和无数据「—」没有数字段，按原文显示。
const parts = computed(() => {
  const match = /^([0-9][0-9.]*)(.*?)(\+?)$/.exec(props.loading ? '' : props.value)
  return match ? { digits: match[1]!, unit: match[2]!, plus: match[3] === '+' } : { digits: '', unit: '', plus: false }
})
const digits = computed(() => parts.value.digits)
const unit = computed(() => parts.value.unit)
const plus = computed(() => parts.value.plus)

const slots = ref<RollSlot[]>([])
let rolling = false
let played = false
let rollTimer = 0
let frame = 0

function settle(text: string) {
  slots.value = Array.from(text).map(ch => ({ dot: ch === '.', pos: ch === '.' ? 0 : Number(ch), delay: 0, moving: false }))
}

// 先把每条竖条无动画地放回第一圈的目标数字，下一帧再带过渡滚到 turns 圈之后的同一个数字。
async function roll(text: string, turns: number, startDelay: number) {
  window.clearTimeout(rollTimer)
  window.cancelAnimationFrame(frame)
  settle(text)
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  rolling = true
  await nextTick()
  frame = window.requestAnimationFrame(() => {
    frame = window.requestAnimationFrame(() => {
      let digitIndex = 0
      slots.value = slots.value.map(slot => {
        if (slot.dot) return slot
        const delay = startDelay + digitIndex * cfg.digit_stagger_ms
        digitIndex += 1
        return { ...slot, pos: slot.pos + turns * 10, delay, moving: true }
      })
      rollTimer = window.setTimeout(() => {
        rolling = false
      }, startDelay + digitIndex * cfg.digit_stagger_ms + cfg.roll_ms)
    })
  })
}

watch(digits, text => {
  if (!text) {
    slots.value = []
    return
  }
  if (played) {
    void roll(text, 1, 0)
    return
  }
  played = true
  void roll(text, cfg.initial_turns, props.cardIndex * cfg.card_stagger_ms)
}, { immediate: true })

watch(() => props.triggerKey, (next, prev) => {
  if (next > 0 && next !== prev && !rolling && digits.value) void roll(digits.value, cfg.hover_turns, 0)
})

onBeforeUnmount(() => {
  window.clearTimeout(rollTimer)
  window.cancelAnimationFrame(frame)
})
</script>

<style scoped>
.roll-value {
  --roll-h: 1.12em;
  display: inline-flex;
  align-items: center;
  font-size: clamp(1.6rem, 3.2vw, 2.25rem);
  font-weight: 700;
  line-height: 1;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;
  color: var(--roll-ink);
  /* 数字用深靛色，深色模式用近白；单位用正文弱色，加号用品牌渐变。 */
  --roll-ink: #1e1b4b;
}

.dark .roll-value {
  --roll-ink: #f5f3ff;
}

.roll-plain {
  font-size: 0.72em;
  line-height: var(--roll-h);
  color: var(--surface-text);
}

.roll-row {
  display: inline-flex;
  align-items: flex-end;
}

/* 一格高的窗口，上下各渐隐一点，滚动时数字从窗口边缘柔和地进出。 */
.roll-slot {
  position: relative;
  display: inline-block;
  height: var(--roll-h);
  overflow: hidden;
  -webkit-mask-image: linear-gradient(180deg, transparent 0, #000 16%, #000 84%, transparent 100%);
  mask-image: linear-gradient(180deg, transparent 0, #000 16%, #000 84%, transparent 100%);
}

.roll-strip {
  display: flex;
  flex-direction: column;
  transform: translate3d(0, calc(var(--roll-pos) * var(--roll-h) * -1), 0);
}

.roll-strip-moving {
  transition: transform var(--vt-stat-roll-ms) var(--vt-ease-enter) var(--roll-delay);
}

.roll-digit {
  display: block;
  height: var(--roll-h);
  line-height: var(--roll-h);
  text-align: center;
}

.roll-dot {
  line-height: var(--roll-h);
  margin: 0 0.02em;
}

.roll-unit {
  margin-left: 0.12em;
  font-size: 0.56em;
  line-height: calc(var(--roll-h) / 0.56);
  font-weight: 600;
  color: var(--surface-muted);
}

.roll-plus {
  margin-left: 0.06em;
  font-size: 0.62em;
  line-height: calc(var(--roll-h) / 0.62);
  @apply bg-gradient-primary bg-clip-text text-transparent;
}
</style>

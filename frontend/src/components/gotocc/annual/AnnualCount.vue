<template>
  <span class="count"><span aria-hidden="true">{{ shown.value }}<small v-if="shown.unit">{{ shown.unit }}</small></span><span class="sr-only">{{ full(value) }}</span></span>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { full, scaled } from './format'

// 数字从零滚到位，先快后慢。读屏直接读完整数字。
const props = withDefaults(defineProps<{ value: string | number; duration?: number }>(), { duration: 1700 })
const progress = ref(0)
const shown = computed(() => {
  const target = scaled(props.value)
  if (progress.value === 1) return target
  const number = Number(target.value.replace(/,/g, '')) * progress.value
  const digits = target.value.split('.')[1]?.length ?? 0
  return { value: digits ? number.toFixed(digits) : Math.round(number).toLocaleString('en-US'), unit: target.unit }
})
let frame = 0
onMounted(() => {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) { progress.value = 1; return }
  const start = performance.now() + 260
  const tick = (now: number) => {
    const life = Math.min(1, Math.max(0, (now - start) / props.duration))
    progress.value = life === 1 ? 1 : 1 - (1 - life) ** 4
    if (life < 1) frame = requestAnimationFrame(tick)
  }
  frame = requestAnimationFrame(tick)
})
onBeforeUnmount(() => cancelAnimationFrame(frame))
</script>

<style scoped>
.count small { margin-left: .16em; font-size: .42em; font-weight: 600; letter-spacing: 0; }
</style>

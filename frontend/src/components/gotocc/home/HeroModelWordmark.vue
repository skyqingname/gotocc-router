<template>
  <span
    ref="rootRef"
    class="gc-hero-wordmark"
    :style="boxWidth ? { width: `${boxWidth}px` } : undefined"
    :aria-label="models.join(' / ')"
  >
    <!-- 仅用于初始与窗口缩放时一次性量宽，避免切换词长度不同导致标题硬跳。 -->
    <span class="gc-hero-wordmark-sizers" aria-hidden="true">
      <span
        v-for="(word, idx) in models"
        :key="`sizer-${word}`"
        :ref="(el) => setSizerRef(el, idx)"
        class="gc-hero-wordmark-measure"
      >{{ word }}</span>
    </span>

    <span class="gc-hero-wordmark-slot" aria-hidden="true">
      <Transition name="gc-word-flip">
        <span :key="currentModel" class="gc-hero-wordmark-text">{{ currentModel }}</span>
      </Transition>
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, type ComponentPublicInstance } from 'vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'
import { useViewportActive } from './useViewportActive'

const cfg = homeLoginMotion.hero_title
const models = cfg.models

const rootRef = ref<HTMLElement | null>(null)
const activeIndex = ref(0)
const widths = ref<number[]>([])
const sizerEls: Array<HTMLElement | null> = []

const { active, reducedMotion } = useViewportActive(rootRef, 0.05)

const currentModel = computed(() => models[activeIndex.value] ?? models[0] ?? 'Claude')
const boxWidth = computed(() => {
  const measured = widths.value[activeIndex.value]
  return measured && measured > 0 ? Math.ceil(measured) : 0
})

let timer: number | null = null
let resizeObserver: ResizeObserver | null = null

function setSizerRef(el: Element | ComponentPublicInstance | null, idx: number) {
  sizerEls[idx] = el instanceof HTMLElement ? el : null
}

function measureWidths() {
  widths.value = models.map((_, idx) => {
    const el = sizerEls[idx]
    return el ? el.getBoundingClientRect().width : 0
  })
}

function stopTimer() {
  if (timer !== null) {
    window.clearInterval(timer)
    timer = null
  }
}

function syncTimer() {
  stopTimer()
  if (!active.value || models.length <= 1) return
  timer = window.setInterval(() => {
    if (document.documentElement.hasAttribute('data-gc-vt')) return
    activeIndex.value = (activeIndex.value + 1) % models.length
  }, cfg.dwell_ms)
}

watch(active, syncTimer)
watch(reducedMotion, (reduced) => {
  if (reduced) activeIndex.value = 0
})

onMounted(async () => {
  await nextTick()
  measureWidths()
  if (typeof document !== 'undefined' && 'fonts' in document) {
    void (document as Document & { fonts?: { ready?: Promise<unknown> } }).fonts?.ready?.then(() => {
      measureWidths()
    })
  }
  if (rootRef.value?.parentElement && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => measureWidths())
    resizeObserver.observe(rootRef.value.parentElement)
  }
  syncTimer()
})

onBeforeUnmount(() => {
  stopTimer()
  resizeObserver?.disconnect()
  resizeObserver = null
})
</script>

<style scoped>
.gc-hero-wordmark {
  position: relative;
  display: inline-flex;
  align-items: baseline;
  justify-content: center;
  vertical-align: baseline;
  transition: width 360ms var(--vt-ease-fluid);
}

.gc-hero-wordmark-sizers {
  position: absolute;
  left: 0;
  top: 0;
  visibility: hidden;
  pointer-events: none;
  white-space: nowrap;
  height: 0;
  overflow: hidden;
}

.gc-hero-wordmark-measure {
  display: inline-block;
  padding-inline: 0.04em;
}

.gc-hero-wordmark-slot {
  position: relative;
  display: inline-grid;
  align-items: baseline;
  justify-items: center;
  perspective: 640px;
}

.gc-hero-wordmark-text {
  grid-area: 1 / 1;
  display: inline-block;
  padding-inline: 0.04em;
  white-space: nowrap;
  background-image: var(--console-brand-gradient);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  will-change: transform, opacity;
}

.gc-word-flip-enter-active,
.gc-word-flip-leave-active {
  transition:
    transform var(--vt-hero-flip-ms, 440ms) var(--vt-ease-fluid),
    opacity var(--vt-hero-flip-ms, 440ms) var(--vt-ease-fluid),
    filter var(--vt-hero-flip-ms, 440ms) var(--vt-ease-fluid);
}

.gc-word-flip-enter-from {
  opacity: 0;
  filter: blur(4px);
  transform: translate3d(0, 44%, 0) rotateX(-48deg);
}

.gc-word-flip-leave-to {
  opacity: 0;
  filter: blur(4px);
  transform: translate3d(0, -44%, 0) rotateX(48deg);
}

@media (prefers-reduced-motion: reduce) {
  .gc-hero-wordmark {
    transition: none;
  }
  .gc-word-flip-enter-active,
  .gc-word-flip-leave-active {
    transition: none;
  }
}
</style>

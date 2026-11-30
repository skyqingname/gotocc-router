<template>
  <div ref="stageRef" class="gc-billing-stage">
    <div class="gc-billing-panel">
      <!-- 顶部实时计费读数 -->
      <div class="gc-billing-top">
        <div class="flex items-center gap-1.5">
          <span class="gc-billing-live-dot console-data-mark" :class="{ 'gc-billing-live-dot-active': active }"></span>
          <span class="gc-billing-caption">LIVE METER</span>
        </div>
        <span class="gc-billing-amount">${{ formattedCost }}</span>
      </div>

      <!-- 三条用量占比条（仅变换 scaleX，零重排） -->
      <div class="gc-billing-bars" aria-hidden="true">
        <div v-for="(ratio, idx) in activeBars" :key="`bar-${idx}`" class="gc-billing-bar-track">
          <span
            class="gc-billing-bar-fill console-data-mark"
            :class="`gc-billing-bar-${idx}`"
            :style="{ transform: `scaleX(${ratio})` }"
          ></span>
        </div>
      </div>

      <!-- 滚动迷你账单明细 -->
      <div class="gc-billing-ledger" aria-hidden="true">
        <TransitionGroup name="gc-ledger-row" tag="div" class="gc-billing-rows">
          <div v-for="row in visibleRows" :key="row.uid" class="gc-billing-row">
            <span class="gc-billing-model truncate">{{ row.model }}</span>
            <span class="gc-billing-tokens">{{ row.tokens }}</span>
            <span class="gc-billing-delta">-${{ row.delta.toFixed(4) }}</span>
          </div>
        </TransitionGroup>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'
import { useViewportActive } from './useViewportActive'

interface LedgerRow {
  uid: number
  model: string
  tokens: string
  delta: number
}

const cfg = homeLoginMotion.feature_animations.billing
const entries = cfg.entries

const stageRef = ref<HTMLElement | null>(null)
const { active } = useViewportActive(stageRef, 0.05)

const totalCost = ref(cfg.initial_cost)
const activeEntryIdx = ref(2)
let uidSeed = 1

const visibleRows = ref<LedgerRow[]>(
  [entries[2], entries[1], entries[0]].map((item) => ({
    uid: uidSeed++,
    model: item.model,
    tokens: item.tokens,
    delta: item.delta,
  })),
)

const formattedCost = computed(() => totalCost.value.toFixed(4))
const activeBars = computed(() => entries[activeEntryIdx.value]?.bars ?? [0.72, 0.56, 0.8])

let timer: number | null = null

function stepLedger() {
  if (document.documentElement.hasAttribute('data-gc-vt')) return
  activeEntryIdx.value = (activeEntryIdx.value + 1) % entries.length
  const next = entries[activeEntryIdx.value]
  totalCost.value = Number((totalCost.value + next.delta).toFixed(4))
  if (totalCost.value > cfg.initial_cost + 2) {
    totalCost.value = cfg.initial_cost
  }
  visibleRows.value = [
    { uid: uidSeed++, model: next.model, tokens: next.tokens, delta: next.delta },
    ...visibleRows.value.slice(0, 2),
  ]
}

function stopTimer() {
  if (timer !== null) {
    window.clearInterval(timer)
    timer = null
  }
}

function syncTimer() {
  stopTimer()
  if (active.value) {
    timer = window.setInterval(stepLedger, cfg.tick_interval_ms)
  }
}

watch(active, syncTimer)
onMounted(syncTimer)
onBeforeUnmount(stopTimer)
</script>

<style scoped>
.gc-billing-stage {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  padding: 12px 14px;
  contain: layout style paint;
}

.gc-billing-panel {
  width: 100%;
  max-width: 244px;
  border-radius: 12px;
  border: 1px solid var(--surface-edge);
  background-color: var(--surface-solid);
  padding: 10px 11px;
  box-shadow: 0 4px 14px -8px rgb(15 23 42 / 18%);
}

.gc-billing-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.gc-billing-live-dot {
  width: 6px;
  height: 6px;
  border-radius: 9999px;
  background-color: #10b981;
}

.gc-billing-live-dot-active {
  animation: gc-meter-pulse 1.85s ease-in-out infinite;
}

.gc-billing-caption {
  font-size: 9px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--surface-muted);
}

.gc-billing-amount {
  font-size: 13px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  color: var(--surface-text);
}

.gc-billing-bars {
  margin-top: 8px;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 5px;
}

.gc-billing-bar-track {
  height: 5px;
  overflow: hidden;
  border-radius: 9999px;
  background-color: var(--surface-soft);
}

.gc-billing-bar-fill {
  display: block;
  width: 100%;
  height: 100%;
  border-radius: 9999px;
  transform-origin: left center;
  transition: transform 680ms var(--vt-ease-fluid);
}

.gc-billing-bar-0 {
  background-color: #6366f1;
}

.gc-billing-bar-1 {
  background-color: #8b5cf6;
}

.gc-billing-bar-2 {
  background-color: #10b981;
}

.gc-billing-ledger {
  position: relative;
  margin-top: 9px;
  height: 68px;
  mask-image: linear-gradient(to bottom, #000 84%, transparent 100%);
  -webkit-mask-image: linear-gradient(to bottom, #000 84%, transparent 100%);
  overflow: hidden;
}

.gc-billing-rows {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.gc-billing-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  align-items: center;
  gap: 6px;
  height: 20px;
  padding: 0 6px;
  border-radius: 6px;
  background-color: var(--surface-soft);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
}

.gc-billing-model {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 9.5px;
  color: var(--surface-text);
}

.gc-billing-tokens {
  color: var(--surface-muted);
  font-size: 9.5px;
}

.gc-billing-delta {
  font-weight: 600;
  color: #4f46e5;
}

:global(.dark) .gc-billing-delta {
  color: #a5b4fc;
}

.gc-ledger-row-move,
.gc-ledger-row-enter-active,
.gc-ledger-row-leave-active {
  transition:
    transform 360ms var(--vt-ease-fluid),
    opacity 320ms var(--vt-ease-fluid);
}

.gc-ledger-row-enter-from {
  opacity: 0;
  transform: translate3d(0, -10px, 0);
}

.gc-ledger-row-leave-active {
  position: absolute;
  left: 0;
  right: 0;
  top: 48px;
  pointer-events: none;
}

.gc-ledger-row-leave-to {
  opacity: 0;
  transform: translate3d(0, 20px, 0);
}

@keyframes gc-meter-pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.45; transform: scale(0.84); }
}

@media (prefers-reduced-motion: reduce) {
  .gc-billing-live-dot-active {
    animation: none;
  }
  .gc-billing-bar-fill,
  .gc-ledger-row-move,
  .gc-ledger-row-enter-active,
  .gc-ledger-row-leave-active {
    transition: none;
  }
}
</style>

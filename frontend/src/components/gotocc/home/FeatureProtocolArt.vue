<template>
  <div ref="stageRef" class="gc-proto-stage">
    <!-- 迷你终端：顺序敲出 CLI 命令并展示原生协议响应 -->
    <div class="gc-proto-terminal">
      <div class="gc-proto-bar">
        <span class="gc-proto-dot bg-rose-400/75"></span>
        <span class="gc-proto-dot bg-amber-400/75"></span>
        <span class="gc-proto-dot bg-emerald-400/75"></span>
        <span class="gc-proto-title">terminal</span>
      </div>
      <div class="gc-proto-body">
        <div class="gc-proto-line">
          <span class="gc-proto-prompt">$</span>
          <span class="gc-proto-cmd"><span hidden></span>{{ typedText }}</span>
          <span class="gc-proto-cursor" :class="{ 'gc-proto-cursor-blink': active }"></span>
        </div>
        <div class="gc-proto-resp" :class="{ 'gc-proto-resp-visible': showResponse }">
          <span class="gc-proto-ok">✓</span>
          <span>{{ currentCommand.response }}</span>
        </div>
      </div>
    </div>

    <!-- 对应协议徽章，随输入命令同步点亮 -->
    <div class="gc-proto-badges">
      <span
        v-for="(item, idx) in commands"
        :key="item.protocol"
        class="gc-proto-chip"
        :class="{ 'gc-proto-chip-active': activeCmdIndex === idx && badgeLit }"
      >
        <ProviderIcon :brand="item.badge" size="12px" />
        <span>{{ item.protocol }}</span>
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import ProviderIcon from '@/components/common/ProviderIcon.vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'
import { useViewportActive } from './useViewportActive'

const cfg = homeLoginMotion.feature_animations.protocol
const commands = cfg.commands

const stageRef = ref<HTMLElement | null>(null)
const { active, reducedMotion } = useViewportActive(stageRef, 0.05)

const activeCmdIndex = ref(0)
const charCount = ref(commands[0]?.cmd.length ?? 0)
const phase = ref<'typing' | 'hold' | 'erasing'>('hold')

const currentCommand = computed(() => commands[activeCmdIndex.value] ?? commands[0])
const typedText = computed(() => currentCommand.value.cmd.slice(0, charCount.value))
const showResponse = computed(() => phase.value === 'hold' || charCount.value >= currentCommand.value.cmd.length)
const badgeLit = computed(() => charCount.value >= 3)

let timer: number | null = null

function clearStep() {
  if (timer !== null) {
    window.clearTimeout(timer)
    timer = null
  }
}

function scheduleNext() {
  clearStep()
  if (!active.value) return

  if (phase.value === 'typing') {
    timer = window.setTimeout(() => {
      if (document.documentElement.hasAttribute('data-gc-vt')) {
        scheduleNext()
        return
      }
      if (charCount.value < currentCommand.value.cmd.length) {
        charCount.value++
      } else {
        phase.value = 'hold'
      }
      scheduleNext()
    }, cfg.char_interval_ms)
  } else if (phase.value === 'hold') {
    timer = window.setTimeout(() => {
      phase.value = 'erasing'
      scheduleNext()
    }, cfg.pause_after_cmd_ms)
  } else {
    timer = window.setTimeout(() => {
      if (document.documentElement.hasAttribute('data-gc-vt')) {
        scheduleNext()
        return
      }
      if (charCount.value > 0) {
        charCount.value--
      } else {
        activeCmdIndex.value = (activeCmdIndex.value + 1) % commands.length
        phase.value = 'typing'
      }
      scheduleNext()
    }, cfg.erase_interval_ms)
  }
}

watch(active, (isActive) => {
  if (isActive) {
    scheduleNext()
  } else {
    clearStep()
  }
})

watch(reducedMotion, (reduced) => {
  if (reduced) {
    clearStep()
    activeCmdIndex.value = 0
    charCount.value = commands[0]?.cmd.length ?? 0
    phase.value = 'hold'
  }
})

onMounted(() => {
  if (reducedMotion.value) {
    activeCmdIndex.value = 0
    charCount.value = commands[0]?.cmd.length ?? 0
    phase.value = 'hold'
    return
  }
  activeCmdIndex.value = 0
  charCount.value = 0
  phase.value = 'typing'
  if (active.value) scheduleNext()
})

onBeforeUnmount(clearStep)
</script>

<style scoped>
.gc-proto-stage {
  display: flex;
  width: 100%;
  height: 100%;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 12px 14px;
  contain: layout style paint;
}

.gc-proto-terminal {
  width: 100%;
  max-width: 244px;
  overflow: hidden;
  border-radius: 10px;
  border: 1px solid rgb(148 163 184 / 24%);
  background-color: var(--console-terminal-bg);
  color: #e2e8f0;
  box-shadow: 0 8px 18px -10px rgb(15 23 42 / 48%);
}

.gc-proto-bar {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 6px 9px;
  border-bottom: 1px solid rgb(255 255 255 / 7%);
}

.gc-proto-dot {
  width: 6px;
  height: 6px;
  border-radius: 9999px;
}

.gc-proto-title {
  margin-left: 4px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 9px;
  color: rgb(148 163 184 / 75%);
}

.gc-proto-body {
  contain: layout style;
  padding: 9px 10px 10px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 10.5px;
  line-height: 1.45;
  min-height: 52px;
}

.gc-proto-line {
  display: flex;
  align-items: center;
  gap: 5px;
  white-space: nowrap;
  overflow: hidden;
}

.gc-proto-prompt {
  color: #818cf8;
  font-weight: 700;
}

.gc-proto-cmd {
  color: #f8fafc;
}

.gc-proto-cursor {
  display: inline-block;
  width: 6px;
  height: 12px;
  border-radius: 1px;
  background-color: #a5b4fc;
}

.gc-proto-cursor-blink {
  animation: gc-cursor-blink 1s steps(2, start) infinite;
}

.gc-proto-resp {
  margin-top: 4px;
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 9.5px;
  color: #94a3b8;
  opacity: 0;
  transform: translate3d(0, 3px, 0);
  transition: opacity 220ms ease, transform 220ms var(--vt-ease-fluid);
}

.gc-proto-resp-visible {
  opacity: 1;
  transform: translate3d(0, 0, 0);
}

.gc-proto-ok {
  color: #34d399;
  font-weight: 700;
}

.gc-proto-badges {
  display: flex;
  width: 100%;
  max-width: 244px;
  align-items: center;
  justify-content: space-between;
  gap: 5px;
}

.gc-proto-chip {
  display: inline-flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  gap: 4px;
  height: 24px;
  padding: 0 6px;
  border-radius: 7px;
  border: 1px solid var(--surface-edge);
  background-color: var(--surface-solid);
  font-size: 10px;
  font-weight: 600;
  color: var(--surface-muted);
  opacity: 0.68;
  transition:
    border-color 240ms var(--vt-ease-fluid),
    color 240ms var(--vt-ease-fluid),
    opacity 240ms var(--vt-ease-fluid),
    transform 240ms var(--vt-ease-spring),
    box-shadow 240ms var(--vt-ease-fluid);
}

.gc-proto-chip-active {
  border-color: rgb(99 102 241 / 52%);
  color: var(--surface-text);
  opacity: 1;
  transform: translateY(-1.5px);
  box-shadow: 0 4px 12px -4px rgb(99 102 241 / 38%);
}

@keyframes gc-cursor-blink {
  to { opacity: 0; }
}

@media (prefers-reduced-motion: reduce) {
  .gc-proto-cursor-blink {
    animation: none;
  }
  .gc-proto-chip,
  .gc-proto-resp {
    transition: none;
  }
}
</style>

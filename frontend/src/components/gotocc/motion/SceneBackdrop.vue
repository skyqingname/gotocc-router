<template>
  <!-- 画布底色 + 控制台同款流动背景（共用 useConsoleAurora 全局时钟，切换页面时四团光不断档）。 -->
  <div class="gc-scene-canvas" aria-hidden="true"></div>
  <div
    class="console-aurora"
    aria-hidden="true"
    :data-paused="pageHidden || undefined"
    :style="{ ...auroraVars, '--aurora-clock': auroraClock }"
  >
    <div ref="auroraDriftRef" class="console-aurora-drift">
      <i class="aurora-indigo"></i>
      <i class="aurora-violet"></i>
      <i class="aurora-sky"></i>
      <i class="aurora-amber"></i>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { auroraVars, useConsoleAurora } from '@/composables/useConsoleAurora'

const auroraDriftRef = ref<HTMLElement | null>(null)
const { clock: auroraClock, hidden: pageHidden } = useConsoleAurora(auroraDriftRef)
</script>

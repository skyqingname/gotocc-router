<template>
  <button type="button" class="an-key" @pointerdown="onDown" @keydown.enter="onDown" @keydown.space="onDown">
    <span class="an-key-skirt"></span>
    <span class="an-key-face"><slot /></span>
  </button>
</template>

<script setup lang="ts">
import { useAnnual } from './context'

// 机械键帽按钮：手指落下的瞬间出声，点击事件照常透传。
const { audio } = useAnnual()
function onDown(event: Event) {
  if (event instanceof KeyboardEvent && event.repeat) return
  audio.playKeycapClick()
}
</script>

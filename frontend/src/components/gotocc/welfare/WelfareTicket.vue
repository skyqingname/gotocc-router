<template>
  <svg class="wticket" :data-tone="tone" viewBox="0 0 220 130" aria-hidden="true">
    <path class="wticket-body" d="M16 0H204a16 16 0 0 1 16 16V52a13 13 0 0 0 0 26V114a16 16 0 0 1-16 16H16a16 16 0 0 1-16-16V78a13 13 0 0 0 0-26V16A16 16 0 0 1 16 0z" />
    <template v-if="tone === 'main'">
      <path class="wticket-cut" d="M164 12V118" />
      <text class="wticket-label" x="84" y="67" text-anchor="middle" dominant-baseline="central" :font-size="label.length > 4 ? 40 : 54">{{ label }}</text>
      <path v-if="festive === 'christmas'" class="wticket-mark" d="M191 47V83M175.5 56L206.5 74M206.5 56L175.5 74M186 50L191 55L196 50M186 80L191 75L196 80" />
      <path v-else class="wticket-star" d="M191 50l4.4 10.6L206 65l-10.6 4.4L191 80l-4.4-10.6L176 65l10.6-4.4z" />
    </template>
  </svg>
</template>

<script setup lang="ts">
import type { FestiveTheme } from '@/components/gotocc/festive/festive'

// 额度卡：两侧带缺口的票，main 印面额或 ×2，ghost 是垫在后面的淡色票。
withDefaults(defineProps<{ label?: string; tone?: 'main' | 'ghost'; festive?: FestiveTheme | null }>(), { label: '', tone: 'main', festive: null })
</script>

<style scoped>
.wticket { display: block; width: 100%; overflow: visible; }
.wticket-body { fill: var(--console-wf-main); }
.wticket[data-tone='ghost'] .wticket-body { fill: var(--wf-ghost); }
.wticket-cut { fill: none; stroke: var(--wf-on); stroke-width: 2; stroke-dasharray: 6 6; opacity: .55; }
.wticket-label { fill: var(--wf-on); font-weight: 800; letter-spacing: -.02em; }
.wticket-star { fill: var(--wf-on); opacity: .85; }
.wticket-mark { fill: none; stroke: var(--wf-on); stroke-width: 2.6; stroke-linecap: round; stroke-linejoin: round; }
</style>

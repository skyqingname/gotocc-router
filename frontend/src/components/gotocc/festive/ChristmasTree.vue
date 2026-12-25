<template>
  <svg class="xtree" viewBox="0 0 160 190" aria-hidden="true">
    <defs>
      <linearGradient :id="`${id}-leaf`" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0%" stop-color="#34a466" />
        <stop offset="100%" stop-color="#0f6b3c" />
      </linearGradient>
      <linearGradient :id="`${id}-star`" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="#ffe27a" />
        <stop offset="100%" stop-color="#f5a623" />
      </linearGradient>
    </defs>

    <ellipse cx="80" cy="180" rx="62" ry="7" class="xtree-ground" />
    <rect x="71" y="150" width="18" height="24" rx="3" fill="#8a5a35" />
    <g class="xtree-crown">
      <path :fill="`url(#${id}-leaf)`" d="M80 74c14 24 33 45 58 66 4 4 2 10-4 10-16 1-23 6-30 6s-12-5-24-5-17 5-24 5-14-5-30-6c-6 0-8-6-4-10 25-21 44-42 58-66z" />
      <path :fill="`url(#${id}-leaf)`" d="M80 48c12 20 26 37 46 54 4 4 2 9-3 9-13 1-19 5-25 5s-9-4-18-4-12 4-18 4-12-4-25-5c-5 0-7-5-3-9 20-17 34-34 46-54z" />
      <path :fill="`url(#${id}-leaf)`" d="M80 22c9 17 20 31 35 45 4 4 1 8-3 8-10 1-14 4-19 4s-6-3-13-3-8 3-13 3-9-3-19-4c-4 0-7-4-3-8 15-14 26-28 35-45z" />
      <!-- 枝头的积雪 -->
      <g fill="#ffffff" opacity=".92">
        <path d="M80 22c4 8 9 15 14 21-4 3-7 1-9 0-3 3-7 3-10 0-3 2-6 2-9-1 5-6 10-12 14-20z" />
        <path d="M46 68c-3 3-1 7 3 7 9 1 13 3 17 4-5-3-13-5-20-11zM114 68c3 3 1 7-3 7-9 1-13 3-17 4 5-3 13-5 20-11z" />
        <path d="M35 103c-3 3-1 8 3 8 12 1 17 4 22 5-7-4-17-6-25-13zM125 103c3 3 1 8-3 8-12 1-17 4-22 5 7-4 17-6 25-13z" />
        <path d="M23 141c-3 4-1 9 4 9 14 1 21 5 27 6-9-5-21-7-31-15zM137 141c3 4 1 9-4 9-14 1-21 5-27 6 9-5 21-7 31-15z" />
      </g>
      <path class="xtree-string" d="M57 66c14 9 32 9 47-2M45 99c22 13 48 12 70-3M33 136c29 15 65 15 94-3" />
      <circle v-for="(bulb, index) in BULBS" :key="index" class="xtree-bulb" :cx="bulb[0]" :cy="bulb[1]" r="4.2" :fill="COLORS[index % COLORS.length]" :style="{ '--d': `${(index * 370) % 1900}ms` }" />
      <path class="xtree-star" :fill="`url(#${id}-star)`" d="M80 3l5 11 12 1-9 8 3 12-11-6-11 6 3-12-9-8 12-1z" />
    </g>

    <!-- 树下的礼物 -->
    <g>
      <rect x="18" y="156" width="30" height="24" rx="3" fill="#dc2626" />
      <rect x="30" y="156" width="6" height="24" fill="#ffd66b" />
      <path d="M33 156c-9-1-12-9-6-10 4-1 6 5 6 10zm0 0c9-1 12-9 6-10-4-1-6 5-6 10z" fill="#ffd66b" />
      <rect x="112" y="160" width="26" height="20" rx="3" fill="#2f6fd6" />
      <rect x="122" y="160" width="6" height="20" fill="#ffffff" />
      <path d="M125 160c-8-1-10-8-5-9 3 0 5 5 5 9zm0 0c8-1 10-8 5-9-3 0-5 5-5 9z" fill="#ffffff" />
    </g>
  </svg>
</template>

<script setup lang="ts">
// 圣诞树：三层带积雪的树冠、一闪一闪的彩灯、树顶星星和两份礼物。纯 SVG，颜色固定不随界面主题变。
const id = `xtree-${Math.random().toString(36).slice(2, 8)}`
const COLORS = ['#ffd34d', '#ff5a5f', '#7cc4ff', '#ffffff', '#ff9f43']
const BULBS = [[62, 69], [80, 73], [98, 68], [52, 102], [70, 108], [90, 108], [108, 100], [40, 139], [60, 146], [80, 147], [100, 146], [120, 137]] as const
</script>

<style scoped>
.xtree { display: block; height: 100%; width: 100%; overflow: visible; }
.xtree-ground { fill: rgb(30 64 110 / 12%); }
.dark .xtree-ground { fill: rgb(255 255 255 / 10%); }
.xtree-string { fill: none; stroke: #ffe9a8; stroke-width: 1.4; opacity: .75; }
.xtree-crown { transform-origin: 80px 172px; animation: xtree-sway 5.5s ease-in-out infinite; }
.xtree-bulb { animation: xtree-blink 1.9s ease-in-out var(--d) infinite; }
.xtree-star { transform-box: fill-box; transform-origin: center; animation: xtree-star 2.4s ease-in-out infinite; }
@keyframes xtree-sway { 0%, 100% { transform: rotate(-.9deg); } 50% { transform: rotate(.9deg); } }
@keyframes xtree-blink { 0%, 100% { opacity: 1; } 50% { opacity: .35; } }
@keyframes xtree-star { 0%, 100% { transform: scale(1); filter: drop-shadow(0 0 2px rgb(255 211 77 / 60%)); } 50% { transform: scale(1.12); filter: drop-shadow(0 0 8px rgb(255 211 77 / 95%)); } }
@media (prefers-reduced-motion: reduce) {
  .xtree-crown, .xtree-bulb, .xtree-star { animation: none; }
}
</style>

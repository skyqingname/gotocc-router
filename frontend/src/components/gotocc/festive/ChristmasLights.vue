<template>
  <div class="xlights" aria-hidden="true">
    <svg v-for="index in SEGMENTS" :key="index" class="xlights-segment" viewBox="0 0 120 34">
      <path d="M0 2C28 22 92 22 120 2" />
      <g v-for="(bulb, position) in BULBS" :key="position" :style="{ '--d': `${((index * 3 + position) * 430) % 2100}ms`, color: COLORS[(index * 3 + position) % COLORS.length] }">
        <rect :x="bulb.x - 1.8" :y="bulb.y - 1" width="3.6" height="4" rx="1" class="xlights-cap" />
        <ellipse class="xlights-bulb" :cx="bulb.x" :cy="bulb.y + 7.5" rx="3.5" ry="5" fill="currentColor" />
      </g>
    </svg>
  </div>
</template>

<script setup lang="ts">
// 彩灯串：沿卡片上沿垂下来的一排灯，按段重复，超出卡片宽度的部分裁掉。
const SEGMENTS = 14
const COLORS = ['#ef4444', '#f5b301', '#22a35a', '#3b8ae6']
const BULBS = [{ x: 18, y: 11.6 }, { x: 46, y: 16.4 }, { x: 74, y: 16.4 }, { x: 102, y: 11.6 }]
</script>

<style scoped>
.xlights { position: absolute; inset: 0 0 auto; display: flex; height: 34px; overflow: hidden; pointer-events: none; }
.xlights-segment { height: 34px; width: 120px; flex: none; overflow: visible; }
.xlights-segment path { fill: none; stroke: #3f6b4f; stroke-width: 1.4; }
.dark .xlights-segment path { stroke: #7fae91; }
.xlights-cap { fill: #5b6b60; }
.xlights-bulb { animation: xlights-glow 2.1s ease-in-out var(--d) infinite; }
@keyframes xlights-glow {
  0%, 100% { opacity: 1; filter: drop-shadow(0 0 5px currentColor); }
  50% { opacity: .4; filter: none; }
}
@media (prefers-reduced-motion: reduce) { .xlights-bulb { animation: none; } }
</style>

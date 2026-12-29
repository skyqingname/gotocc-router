<template>
  <span class="confetti" aria-hidden="true">
    <i v-for="piece in PIECES" :key="piece.key" :style="piece.style"></i>
  </span>
</template>

<script setup lang="ts">
const COLORS = ['#8b7af0', '#38c0ad', '#93c5fd', '#c4b5fd', '#5eead4', '#e0e7ff']
const PIECES = Array.from({ length: 18 }, (_, i) => {
  const angle = (i / 18) * Math.PI * 2 + (i % 3) * .18
  const dist = 48 + (i % 5) * 22
  return {
    key: i,
    style: {
      '--dx': `${Math.cos(angle) * dist}px`,
      '--dy': `${Math.sin(angle) * dist - 14}px`,
      '--rot': `${(i * 67) % 360}deg`,
      backgroundColor: COLORS[i % COLORS.length],
      animationDelay: `${(i % 4) * 28}ms`,
    },
  }
})
</script>

<style scoped>
.confetti { position: absolute; left: 50%; top: 50%; pointer-events: none; }
.confetti i {
  position: absolute; height: 7px; width: 7px; border-radius: 2px;
  animation: pop 860ms cubic-bezier(.16, .84, .34, 1) forwards;
}
@keyframes pop {
  0% { opacity: 1; transform: translate(-50%, -50%) scale(.4) rotate(0); }
  75% { opacity: 1; }
  100% { opacity: 0; transform: translate(calc(-50% + var(--dx)), calc(-50% + var(--dy))) scale(1) rotate(var(--rot)); }
}
@media (prefers-reduced-motion: reduce) { .confetti { display: none; } }
</style>

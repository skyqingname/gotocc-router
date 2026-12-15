<template>
  <!-- 充值台吉祥物：趴在键帽上，前爪搭过键帽上沿。y=80 是键帽上沿，父级按这个位置摆放。
       挂载时从上方落到键上；平时呼吸、眨眼、摇尾巴；sleeping 时闭眼打呼。 -->
  <svg class="mascot" :class="{ 'is-sleeping': sleeping }" viewBox="0 0 120 100" aria-hidden="true" focusable="false">
    <defs>
      <radialGradient :id="`${uid}-body`" cx="34%" cy="26%" r="82%">
        <stop offset="0%" stop-color="#b9adff" />
        <stop offset="52%" stop-color="#7f6cf3" />
        <stop offset="100%" stop-color="#5440cc" />
      </radialGradient>
      <linearGradient :id="`${uid}-paw`" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="#ada0ff" />
        <stop offset="100%" stop-color="#7a68ee" />
      </linearGradient>
    </defs>
    <ellipse cx="60" cy="81" rx="36" ry="4" fill="#2a1d00" opacity=".12" />
    <g class="mascot-tail">
      <path d="M95 72 C110 68 115 54 107 43" fill="none" stroke="#6754e2" stroke-width="9" stroke-linecap="round" />
      <circle cx="107" cy="41" r="6.5" fill="#cfc7ff" />
    </g>
    <g class="mascot-body">
      <path d="M31 47 L26 17 Q26.5 11 32 13.5 L54 36 Z" fill="#6a57e4" />
      <path d="M33 40 L30.5 22 L45 35 Z" fill="#ffa8cb" opacity=".85" />
      <path d="M89 47 L94 17 Q93.5 11 88 13.5 L66 36 Z" fill="#6a57e4" />
      <path d="M87 40 L89.5 22 L75 35 Z" fill="#ffa8cb" opacity=".85" />
      <ellipse cx="60" cy="60" rx="46" ry="27" :fill="`url(#${uid}-body)`" />
      <ellipse cx="42" cy="43" rx="14" ry="5.5" fill="#ffffff" opacity=".3" transform="rotate(-16 42 43)" />
      <path d="M56.5 37.5 L62.5 41.5 L56.5 45.5" fill="none" stroke="#ece8ff" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" />
      <g v-if="!sleeping" class="mascot-eyes">
        <ellipse cx="46" cy="60" rx="8.5" ry="9.5" fill="#ffffff" />
        <ellipse cx="74" cy="60" rx="8.5" ry="9.5" fill="#ffffff" />
        <ellipse cx="47.5" cy="62" rx="5" ry="6" fill="#221748" />
        <ellipse cx="72.5" cy="62" rx="5" ry="6" fill="#221748" />
        <circle cx="45.6" cy="59" r="2" fill="#ffffff" />
        <circle cx="70.6" cy="59" r="2" fill="#ffffff" />
      </g>
      <g v-else fill="none" stroke="#221748" stroke-width="2.6" stroke-linecap="round">
        <path d="M38 60 Q46 66.5 54 60" />
        <path d="M66 60 Q74 66.5 82 60" />
      </g>
      <ellipse cx="33" cy="70" rx="6.2" ry="3.4" fill="#ff8fbb" opacity=".6" />
      <ellipse cx="87" cy="70" rx="6.2" ry="3.4" fill="#ff8fbb" opacity=".6" />
      <path v-if="!sleeping" d="M54.5 71.5 Q57.25 75 60 71.5 Q62.75 75 65.5 71.5" fill="none" stroke="#221748" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" />
      <ellipse v-else cx="60" cy="73" rx="2.6" ry="2.2" fill="#221748" />
    </g>
    <g class="mascot-paws">
      <ellipse cx="40" cy="86" rx="11.5" ry="8.5" :fill="`url(#${uid}-paw)`" />
      <ellipse cx="80" cy="86" rx="11.5" ry="8.5" :fill="`url(#${uid}-paw)`" />
      <path d="M35.5 89.5 v3.2 M40 90.5 v3.2 M44.5 89.5 v3.2 M75.5 89.5 v3.2 M80 90.5 v3.2 M84.5 89.5 v3.2" stroke="#4d3bbf" stroke-width="1.5" stroke-linecap="round" opacity=".5" />
    </g>
    <g v-if="sleeping" class="mascot-snore" fill="#7f6cf3" font-weight="800" font-family="ui-rounded, system-ui, sans-serif">
      <text x="94" y="28" font-size="12">z</text>
      <text x="103" y="15" font-size="15">Z</text>
    </g>
  </svg>
</template>

<script lang="ts">
let mascotSeed = 0
</script>

<script setup lang="ts">
withDefaults(defineProps<{ sleeping?: boolean }>(), { sleeping: false })

// 同一时刻可能有两只（换键时新旧交替），渐变 id 各用各的。
const uid = `gc-mascot-${++mascotSeed}`
</script>

<style scoped>
.mascot { display: block; width: 100%; height: auto; overflow: visible; animation: mascot-drop 560ms cubic-bezier(.34, 1.56, .64, 1) both; transform-origin: 50% 80%; }
.mascot-body { transform-box: fill-box; transform-origin: 50% 100%; animation: mascot-breathe 2.8s ease-in-out infinite; }
.mascot-eyes { transform-box: fill-box; transform-origin: 50% 50%; animation: mascot-blink 4.8s infinite; }
.mascot-tail { transform-box: fill-box; transform-origin: 0% 100%; animation: mascot-wag 1.8s ease-in-out infinite; }
.mascot.is-sleeping .mascot-body { animation-duration: 4.2s; }
.mascot.is-sleeping .mascot-tail { animation: none; }
.mascot-snore text { animation: mascot-snore 2.6s ease-in-out infinite; }
.mascot-snore text + text { animation-delay: .9s; }

@keyframes mascot-drop {
  0% { opacity: 0; transform: translateY(-46%) scale(.92, 1.08); }
  55% { opacity: 1; transform: translateY(3%) scale(1.08, .9); }
  78% { transform: translateY(-3%) scale(.98, 1.03); }
  100% { opacity: 1; transform: none; }
}
@keyframes mascot-breathe { 0%, 100% { transform: scale(1, 1); } 50% { transform: scale(1.012, 1.04); } }
@keyframes mascot-blink { 0%, 91%, 97%, 100% { transform: scaleY(1); } 94% { transform: scaleY(.1); } }
@keyframes mascot-wag { 0%, 100% { transform: rotate(-9deg); } 50% { transform: rotate(9deg); } }
@keyframes mascot-snore { 0% { opacity: 0; transform: translate(0, 4px); } 30% { opacity: 1; } 100% { opacity: 0; transform: translate(5px, -8px); } }

@media (prefers-reduced-motion: reduce) {
  .mascot, .mascot * { animation: none !important; }
}
</style>

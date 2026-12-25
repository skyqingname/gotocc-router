<template>
  <div class="ws" :data-festive="festive || undefined" :data-static="!animate || undefined" :data-doubled="doubled || undefined">
    <template v-if="festive === 'christmas'">
      <span class="ws-moon" aria-hidden="true"></span>
      <svg class="ws-hills" viewBox="0 0 520 90" preserveAspectRatio="none" aria-hidden="true">
        <path d="M0 46C70 12 150 18 226 44s170 30 294-14V90H0z" fill="#dfeaf6" />
        <path d="M0 66c90-26 176-20 262-2s168 14 258-12V90H0z" fill="#ffffff" />
      </svg>
      <ChristmasTree class="ws-tree" />
      <SnowFall contained />
      <p class="ws-greeting">{{ t('welfare.festive.greeting') }}</p>
    </template>
    <template v-else>
      <span class="ws-rays" aria-hidden="true"></span>
      <span v-for="piece in confetti" :key="piece.id" class="ws-confetti" :style="piece.style" aria-hidden="true"></span>
    </template>

    <div class="ws-stage" aria-hidden="true">
      <WelfareTicket v-if="doubled" class="ws-ticket" data-order="second" :label="label" :festive="festive" />
      <WelfareTicket class="ws-ticket" data-order="first" :label="label" :festive="festive" />
      <span v-if="doubled" class="ws-double">×2</span>
      <svg class="ws-box" viewBox="0 0 150 116">
        <g class="ws-lid">
          <path d="M75 26C52 24 42 4 56 2c11-1 17 12 19 24zm0 0c23-2 33-22 19-24-11-1-17 12-19 24z" class="ws-ribbon" />
          <rect x="7" y="25" width="136" height="24" rx="6" class="ws-box-lid" />
          <rect x="64" y="25" width="22" height="24" class="ws-ribbon" />
        </g>
        <path d="M16 49h118v53a12 12 0 0 1-12 12H28a12 12 0 0 1-12-12z" class="ws-box-body" />
        <rect x="64" y="49" width="22" height="65" class="ws-ribbon" />
      </svg>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import ChristmasTree from '@/components/gotocc/festive/ChristmasTree.vue'
import SnowFall from '@/components/gotocc/festive/SnowFall.vue'
import type { FestiveTheme } from '@/components/gotocc/festive/festive'
import WelfareTicket from './WelfareTicket.vue'

// 领取弹窗的上半幅：礼盒落下、掀盖、额度卡飞出来，翻倍时第二张从后面滑出再盖上 ×2。
// 圣诞当天换成雪夜：月亮、雪坡、圣诞树和飘雪。animate 为 false 时直接停在最后一帧。
defineProps<{ label: string; doubled: boolean; festive: FestiveTheme | null; animate: boolean }>()
const { t } = useI18n()

const COLORS = ['#f97316', '#fbbf24', '#ffffff', '#fb7185', '#7dd3fc']
const confetti = Array.from({ length: 22 }, (_, id) => ({
  id,
  style: {
    left: `${(id * 37 + 5) % 100}%`,
    backgroundColor: COLORS[id % COLORS.length],
    animationDelay: `${900 + (id * 173) % 1300}ms`,
    animationDuration: `${2200 + (id * 211) % 1500}ms`,
  },
}))
</script>

<style scoped>
/* --t 是时间倍率：静态展示时为 0，所有入场动画立刻到终点。 */
.ws { --t: 1; position: relative; height: 256px; overflow: hidden; --console-scene: linear-gradient(180deg, #ffd9b8 0%, #ffb27a 100%); background: var(--console-scene); }
.ws[data-static] { --t: 0; }
.ws[data-festive='christmas'] { --console-scene: linear-gradient(180deg, #0c2547 0%, #17456b 58%, #2f6c84 100%); }

.ws-rays { position: absolute; left: 50%; top: 58%; height: 640px; width: 640px; margin: -320px 0 0 -320px; background: repeating-conic-gradient(rgb(255 255 255 / 30%) 0 10deg, transparent 10deg 20deg); mask: radial-gradient(circle, #000 8%, transparent 62%); animation: ws-spin 46s linear infinite; }
@keyframes ws-spin { to { transform: rotate(360deg); } }
.ws-confetti { position: absolute; top: -14px; height: 11px; width: 6px; border-radius: 2px; opacity: 0; animation: ws-confetti linear infinite; }
.ws[data-static] .ws-confetti { display: none; }
@keyframes ws-confetti { 0% { opacity: 1; transform: translateY(0) rotate(0); } 85% { opacity: 1; } 100% { opacity: 0; transform: translateY(280px) rotate(560deg); } }

.ws-moon { --console-moon: #fff3cf; position: absolute; left: 47%; top: 26px; height: 30px; width: 30px; border-radius: 9999px; background: var(--console-moon); box-shadow: 0 0 30px 9px rgb(255 243 207 / 32%); }
.ws-hills { position: absolute; inset: auto 0 0; height: 78px; width: 100%; }
.ws-tree { position: absolute; bottom: 10px; left: 24px; height: 178px; width: 150px; }
.ws-greeting { position: absolute; left: 24px; top: 18px; font-size: 22px; font-weight: 750; letter-spacing: .04em; color: #ffffff; text-shadow: 0 2px 12px rgb(0 0 0 / 35%); }

.ws-stage { position: absolute; bottom: 18px; left: 50%; height: 116px; width: 150px; transform: translateX(-50%); }
.ws[data-festive='christmas'] .ws-stage { left: 64%; }
.ws-box { position: absolute; inset: 0; z-index: 3; overflow: visible; filter: drop-shadow(0 14px 16px rgb(70 20 0 / 26%)); animation: ws-drop calc(760ms * var(--t)) var(--motion-ease-fluid) both; }
.ws-box-body { fill: var(--console-wf-main); }
.ws-box-lid { fill: var(--console-wf-main-2); }
.ws-ribbon { fill: #ffe08a; }
@keyframes ws-drop { 0% { opacity: 0; transform: translateY(-170px) rotate(-10deg); } 55% { opacity: 1; transform: translateY(0) scale(1.08, .88); } 75% { transform: translateY(-9px) scale(.97, 1.04); } 100% { transform: none; } }
.ws-lid { transform-box: fill-box; transform-origin: 100% 100%; animation: ws-lid calc(620ms * var(--t)) var(--motion-ease-fluid) calc(840ms * var(--t)) both; }
@keyframes ws-lid { 0% { transform: none; } 25% { transform: rotate(-4deg); } 45% { transform: translate(46px, -34px) rotate(40deg); } 100% { transform: translate(88px, 58px) rotate(18deg); } }

.ws-ticket { position: absolute; left: 50%; bottom: 40px; z-index: 2; width: 132px; margin-left: -66px; filter: drop-shadow(0 10px 14px rgb(60 20 0 / 30%)); }
.ws-ticket[data-order='first'] { --x: 0px; --y: -66px; --r: -5deg; animation: ws-rise calc(820ms * var(--t)) var(--motion-ease-fluid) calc(1060ms * var(--t)) both; }
.ws[data-doubled] .ws-ticket[data-order='first'] { --x: -34px; --r: -12deg; }
.ws-ticket[data-order='second'] { --x: 38px; --y: -70px; --r: 11deg; animation: ws-rise calc(760ms * var(--t)) var(--motion-ease-fluid) calc(1720ms * var(--t)) both; }
@keyframes ws-rise { 0% { opacity: 0; transform: translateY(30px) scale(.45); } 35% { opacity: 1; } 65% { transform: translate(var(--x), calc(var(--y) - 14px)) rotate(var(--r)) scale(1.05); } 100% { opacity: 1; transform: translate(var(--x), var(--y)) rotate(var(--r)); } }
.ws-double {
  position: absolute; right: -62px; top: -74px; z-index: 4; display: grid; height: 46px; width: 46px; place-items: center; border-radius: 9999px;
  font-size: 21px; font-weight: 800; color: #3b2000; --console-badge: #ffd34d; background: var(--console-badge); box-shadow: 0 0 0 4px rgb(255 255 255 / 85%), 0 10px 20px -8px rgb(80 40 0 / 60%);
  animation: ws-stamp calc(520ms * var(--t)) var(--motion-ease-fluid) calc(2260ms * var(--t)) both;
}
@keyframes ws-stamp { 0% { opacity: 0; transform: scale(3) rotate(-40deg); } 60% { opacity: 1; transform: scale(.88) rotate(12deg); } 100% { opacity: 1; transform: scale(1) rotate(8deg); } }

@media (max-width: 640px) {
  .ws { height: 224px; }
  .ws-tree { left: -8px; height: 138px; width: 116px; }
  .ws[data-festive='christmas'] .ws-stage { left: 63%; }
  .ws-stage { zoom: .84; }
  .ws-greeting { font-size: 19px; }
}
@media (prefers-reduced-motion: reduce) {
  .ws { --t: 0; }
  .ws-rays { animation: none; }
  .ws-confetti { display: none; }
}
</style>

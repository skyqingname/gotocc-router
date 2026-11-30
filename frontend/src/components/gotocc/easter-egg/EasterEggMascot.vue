<template>
  <div ref="hostRef" class="egg-host">
    <!-- 舞台贴着某块面板的一条边，靠面板那一侧裁掉：小家伙从边后面探头、走出来、招手，没人点就缩回去。 -->
    <div v-if="spot" class="egg-stage" :data-edge="spot.edge" :data-facing="spot.facing" :data-phase="phase" :style="stageVars">
      <button
        ref="moverRef"
        type="button"
        class="egg-mover"
        :aria-label="t('checkin.easterEgg.label')"
        :disabled="!clickable"
        @click="claim"
        @transitionend.self="advance"
        @animationend.self="onCheerEnd"
      >
        <PixelMascot :walking="walking" :waving="waving" :smiling="smiling" :hanging="spot.edge === 'top'" :mirrored="spot.facing === 'left'" />
      </button>
    </div>
    <!-- 像素彩蛋：从小家伙身上弹出来，晃两下裂开，冒出彩纸。 -->
    <div v-if="burst" class="egg-burst" :data-dir="burst.dir" :style="{ left: `${burst.x}px`, top: `${burst.y}px` }" aria-hidden="true">
      <svg class="egg-pop" viewBox="0 0 8 10" @animationend.self="burst = null">
        <g class="egg-top">
          <rect class="egg-shell-edge" x="2" y="0" width="4" height="1" />
          <rect class="egg-shell-edge" x="1" y="1" width="1" height="2" />
          <rect class="egg-shell-edge" x="6" y="1" width="1" height="2" />
          <rect class="egg-shell-edge" x="0" y="3" width="1" height="2" />
          <rect class="egg-shell-edge" x="7" y="3" width="1" height="2" />
          <rect class="egg-shell" x="2" y="1" width="4" height="2" />
          <rect class="egg-shell" x="1" y="3" width="6" height="2" />
          <rect class="egg-spot" x="3" y="2" width="1" height="1" />
          <rect class="egg-spot" x="5" y="4" width="1" height="1" />
          <rect class="egg-shine" x="2" y="1" width="1" height="1" />
        </g>
        <g class="egg-bottom">
          <rect class="egg-shell-edge" x="0" y="5" width="1" height="3" />
          <rect class="egg-shell-edge" x="7" y="5" width="1" height="3" />
          <rect class="egg-shell-edge" x="1" y="8" width="1" height="1" />
          <rect class="egg-shell-edge" x="6" y="8" width="1" height="1" />
          <rect class="egg-shell-edge" x="2" y="9" width="4" height="1" />
          <rect class="egg-shell" x="1" y="5" width="6" height="3" />
          <rect class="egg-shell" x="2" y="8" width="4" height="1" />
          <rect class="egg-spot" x="2" y="6" width="1" height="1" />
          <rect class="egg-spot" x="5" y="7" width="1" height="1" />
        </g>
        <g class="egg-crack">
          <rect x="1" y="5" width="1" height="1" />
          <rect x="2" y="4" width="1" height="1" />
          <rect x="3" y="5" width="1" height="1" />
          <rect x="4" y="4" width="1" height="1" />
          <rect x="5" y="5" width="1" height="1" />
          <rect x="6" y="4" width="1" height="1" />
        </g>
      </svg>
      <i v-for="piece in confetti" :key="piece.key" class="egg-confetti" :style="piece.style"></i>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import PixelMascot from './PixelMascot.vue'
import { easterEggAPI } from '@/api/easterEgg'
import { easterEggCadence, useEasterEggSchedule } from '@/composables/useEasterEggSchedule'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatCurrency } from '@/utils/format'

// 控制台彩蛋：节奏和能不能出现见 useEasterEggSchedule。被叫出来时随机挑一块面板的一条边：
// 大屏（与 console-glass.css 三块浮板同一断点）是侧栏右边、顶栏下边、正文纸面的底边和左右两边，
// 先挑面板再挑边；窄屏只用正文区的边。点中后笑、招手，后端发额度成功就弹彩蛋和提示框。
// 位置、尺寸、动作时长都在下面的样式令牌里，这里只给面板边的坐标和随机落点。

type Edge = 'left' | 'right' | 'top' | 'bottom'
type Phase = 'hidden' | 'peek' | 'out' | 'walk' | 'wave' | 'claiming' | 'cheer' | 'retreat'
interface Spot { edge: Edge; line: number; start: number; length: number; t: number; facing: 'left' | 'right' }

const CONFETTI = 12

const { t } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const { summons, setOnStage } = useEasterEggSchedule()

const hostRef = ref<HTMLElement | null>(null)
const moverRef = ref<HTMLElement | null>(null)
const spot = shallowRef<Spot | null>(null)
const phase = ref<Phase>('hidden')
const burst = shallowRef<{ x: number; y: number; dir: 'up' | 'down' } | null>(null)
let stayTimer = 0

const walking = computed(() => phase.value === 'walk' || phase.value === 'retreat')
const waving = computed(() => phase.value === 'wave' || phase.value === 'claiming' || phase.value === 'cheer')
const smiling = computed(() => phase.value === 'claiming' || phase.value === 'cheer')
const clickable = computed(() => ['peek', 'out', 'walk', 'wave'].includes(phase.value))
const stageVars = computed(() => ({
  '--line': `${spot.value!.line}px`,
  '--span-start': `${spot.value!.start}px`,
  '--span-length': `${spot.value!.length}px`,
  '--t': String(spot.value!.t),
}))

const colors = ['#f59e0b', '#6366f1', '#8b5cf6', '#38bdf8', '#10b981', '#f43f5e']
const confetti = Array.from({ length: CONFETTI }, (_, i) => {
  const angle = (i / CONFETTI) * Math.PI * 2
  const distance = i % 2 ? 58 : 40
  return {
    key: i,
    style: {
      '--dx': `${Math.round(Math.cos(angle) * distance)}px`,
      '--dy': `${Math.round(Math.sin(angle) * distance)}px`,
      '--r': `${(i % 3) * 90 + 45}deg`,
      '--c': colors[i % colors.length],
    },
  }
})

const pick = <T,>(items: readonly T[]): T => items[Math.floor(Math.random() * items.length)]!

function pickSpot(): Spot {
  const layout = hostRef.value!.closest('.app-layout')!
  const rect = (selector: string) => layout.querySelector(selector)!.getBoundingClientRect()
  const main = rect('.app-main')
  const header = rect('.app-header')
  // 窄屏顶栏浮在正文上，正文的可见范围从顶栏下面算到屏幕底。
  const top = Math.max(main.top, header.bottom)
  const bottom = Math.min(main.bottom, window.innerHeight)
  const panels: Omit<Spot, 't' | 'facing'>[][] = [[
    { edge: 'bottom', line: bottom, start: main.left, length: main.width },
    { edge: 'left', line: main.left, start: top, length: bottom - top },
    { edge: 'right', line: main.right, start: top, length: bottom - top },
  ]]
  if (window.matchMedia('(min-width: 1024px)').matches) {
    const sidebar = rect('.sidebar')
    panels.push([{ edge: 'left', line: sidebar.right, start: header.bottom, length: sidebar.bottom - header.bottom }])
    panels.push([{ edge: 'top', line: header.bottom, start: header.left, length: header.width }])
  }
  const chosen = pick(pick(panels))
  const facing = chosen.edge === 'left' ? 'right' : chosen.edge === 'right' ? 'left' : pick(['left', 'right'] as const)
  return { ...chosen, t: Math.random(), facing }
}

async function appear() {
  spot.value = pickSpot()
  phase.value = 'hidden'
  setOnStage(true)
  await nextTick()
  // 先按藏好的位置排一次版，再换到探头，过渡才会播。
  moverRef.value!.getBoundingClientRect()
  phase.value = 'peek'
}

function leave() {
  if (phase.value === 'wave') phase.value = 'retreat'
}

function advance(event: TransitionEvent) {
  if (event.propertyName !== 'translate') return
  if (phase.value === 'peek') phase.value = 'out'
  else if (phase.value === 'out') phase.value = 'walk'
  else if (phase.value === 'walk') {
    phase.value = 'wave'
    stayTimer = window.setTimeout(leave, easterEggCadence.stay_seconds * 1000)
  } else if (phase.value === 'retreat') finish()
}

function finish() {
  spot.value = null
  phase.value = 'hidden'
  setOnStage(false)
}

function popEgg() {
  const rect = moverRef.value!.getBoundingClientRect()
  const down = spot.value!.edge === 'top'
  burst.value = { x: rect.left + rect.width / 2, y: down ? rect.bottom : rect.top, dir: down ? 'down' : 'up' }
}

async function claim() {
  window.clearTimeout(stayTimer)
  phase.value = 'claiming'
  try {
    const result = await easterEggAPI.claim()
    phase.value = 'cheer'
    if (!result.found) {
      app.showInfo(t('checkin.easterEgg.taken'))
      return
    }
    popEgg()
    app.showSuccess(t('checkin.easterEgg.found', { amount: formatCurrency(result.reward) }))
    if (auth.user) auth.user = { ...auth.user, balance: result.balance }
    void auth.refreshUser()
  } catch (err) {
    app.showError(extractApiErrorMessage(err, t('checkin.easterEgg.failed')))
    phase.value = 'retreat'
  }
}

function onCheerEnd() {
  if (phase.value === 'cheer') phase.value = 'retreat'
}

watch(summons, () => { void appear() })

onBeforeUnmount(() => {
  window.clearTimeout(stayTimer)
  if (spot.value) setOnStage(false)
})
</script>

<style scoped>
.egg-host {
  /* 小家伙 64×48（16×12 格，每格 4 像素），走出来的距离、离面板拐角的留白，各段动作的时长。 */
  --egg-w: 64px;
  --egg-h: 48px;
  --egg-walk: 44px;
  --egg-pad: 28px;
  --egg-peek: 700ms;
  --egg-peek-hold: 650ms;
  --egg-out: 420ms;
  --egg-stroll: 1300ms;
  --egg-retreat: 900ms;
  --egg-cheer: 2400ms;
  --egg-burst: 2200ms;
  --egg-rise: 30px;
  --egg-gap: 6px;
  display: contents;
}

.egg-stage {
  position: fixed;
  z-index: 25;
  overflow: hidden;
  pointer-events: none;
  width: calc(var(--egg-w) + var(--egg-walk));
  height: var(--egg-h);
}
.egg-stage[data-edge='left'],
.egg-stage[data-edge='right'] { top: calc(var(--span-start) + var(--egg-pad) + (var(--span-length) - var(--egg-pad) * 2 - var(--egg-h)) * var(--t)); }
.egg-stage[data-edge='left'] { left: var(--line); }
.egg-stage[data-edge='right'] { left: calc(var(--line) - var(--egg-w) - var(--egg-walk)); }
.egg-stage[data-edge='top'],
.egg-stage[data-edge='bottom'] { left: calc(var(--span-start) + var(--egg-pad) + (var(--span-length) - var(--egg-pad) * 2 - var(--egg-w) - var(--egg-walk)) * var(--t)); }
.egg-stage[data-edge='top'] { top: var(--line); }
.egg-stage[data-edge='bottom'] { top: calc(var(--line) - var(--egg-h)); }

.egg-mover {
  --hide-x: 0px;
  --hide-y: 0px;
  --peek-x: 0px;
  --peek-y: 0px;
  --walk-x: var(--egg-walk);
  --back-x: 0px;
  --hop: -6px;
  --move: var(--egg-peek);
  position: absolute;
  top: 0;
  left: 0;
  width: var(--egg-w);
  height: var(--egg-h);
  padding: 0;
  border: 0;
  background: none;
  cursor: pointer;
  pointer-events: auto;
  transform-origin: 50% 100%;
  translate: var(--hide-x) var(--hide-y);
  transition: translate var(--move) var(--motion-ease-fluid);
}
.egg-mover:disabled { cursor: default; }
.egg-mover:focus-visible { outline: 2px solid rgb(217 119 87 / 70%); outline-offset: 2px; border-radius: 6px; }
/* 朝哪边走：从左边出来的往右走，从右边出来的往左走；上下两条边随机朝向，沿着边走。 */
.egg-stage[data-facing='left'] .egg-mover { left: auto; right: 0; --walk-x: calc(var(--egg-walk) * -1); }
.egg-stage[data-edge='left'] .egg-mover { --hide-x: -100%; --peek-x: -58%; --back-x: -100%; }
.egg-stage[data-edge='right'] .egg-mover { --hide-x: 100%; --peek-x: 58%; --back-x: 100%; }
.egg-stage[data-edge='bottom'] .egg-mover { --hide-y: 100%; --peek-y: 52%; --back-x: var(--walk-x); }
.egg-stage[data-edge='top'] .egg-mover { --hide-y: -100%; --peek-y: -52%; --back-x: var(--walk-x); --hop: 6px; transform-origin: 50% 0; }

.egg-stage[data-phase='peek'] .egg-mover { translate: var(--peek-x) var(--peek-y); }
.egg-stage[data-phase='out'] .egg-mover { --move: var(--egg-out); translate: 0 0; transition-delay: var(--egg-peek-hold); }
.egg-stage:is([data-phase='walk'], [data-phase='wave'], [data-phase='claiming'], [data-phase='cheer']) .egg-mover {
  --move: var(--egg-stroll);
  translate: var(--walk-x) 0;
  transition-timing-function: linear;
}
.egg-stage[data-phase='retreat'] .egg-mover { --move: var(--egg-retreat); translate: var(--back-x) var(--hide-y); transition-timing-function: ease-in; }
.egg-stage[data-phase='cheer'] .egg-mover { animation: egg-cheer var(--egg-cheer) var(--motion-ease-fluid); }
@keyframes egg-cheer {
  0%, 30%, 60%, 100% { transform: none; }
  15%, 45% { transform: translateY(var(--hop)) scale(1.04, .96); }
}

.egg-burst { position: fixed; z-index: 26; width: 0; height: 0; pointer-events: none; }
.egg-pop {
  --from: var(--egg-rise);
  position: absolute;
  left: -16px;
  bottom: var(--egg-gap);
  width: 32px;
  height: 40px;
  overflow: visible;
  shape-rendering: crispEdges;
  transform-origin: 50% 100%;
  animation: egg-pop var(--egg-burst) var(--motion-ease-fluid) both;
}
.egg-burst[data-dir='down'] .egg-pop { --from: calc(var(--egg-rise) * -1); bottom: auto; top: var(--egg-gap); }
.egg-shell { fill: #fff6e6; }
.egg-shell-edge { fill: #d9a066; }
.egg-spot { fill: #d97757; }
.egg-shine { fill: #ffffff; }
.egg-crack { fill: #8a5a32; opacity: 0; animation: egg-crack var(--egg-burst) linear both; }
.egg-top { transform-box: fill-box; transform-origin: 20% 100%; animation: egg-top var(--egg-burst) ease-out both; }
.egg-confetti {
  position: absolute;
  left: -3px;
  top: calc(var(--egg-gap) * -1 - 20px);
  width: 6px;
  height: 6px;
  background: var(--c);
  opacity: 0;
  animation: egg-confetti var(--egg-burst) cubic-bezier(.2, .7, .3, 1) both;
}
.egg-burst[data-dir='down'] .egg-confetti { top: calc(var(--egg-gap) + 20px); }
@keyframes egg-pop {
  0% { opacity: 0; transform: translateY(var(--from)) scale(.2); }
  16% { opacity: 1; transform: translateY(0) scale(1.08); }
  22% { transform: scale(1); }
  28% { transform: rotate(-9deg); }
  34% { transform: rotate(8deg); }
  40% { transform: rotate(-5deg); }
  46% { transform: rotate(0); }
  84% { opacity: 1; }
  100% { opacity: 0; }
}
@keyframes egg-crack { 0%, 33% { opacity: 0; } 34%, 46% { opacity: 1; } 47%, 100% { opacity: 0; } }
@keyframes egg-top {
  0%, 46% { transform: none; }
  60% { transform: translate(-1px, -4px) rotate(-32deg); }
  100% { transform: translate(-2px, -5px) rotate(-40deg); }
}
@keyframes egg-confetti {
  0%, 46% { opacity: 0; transform: translate(0, 0) rotate(0); }
  50% { opacity: 1; }
  82% { opacity: 1; }
  100% { opacity: 0; transform: translate(var(--dx), var(--dy)) rotate(var(--r)); }
}

/* 减少动态效果：不滑不跳，直接出现和离开，彩蛋只闪现一下。 */
@media (prefers-reduced-motion: reduce) {
  .egg-host { --egg-peek: 1ms; --egg-peek-hold: 0ms; --egg-out: 1ms; --egg-stroll: 1ms; --egg-retreat: 1ms; }
  .egg-stage[data-phase='cheer'] .egg-mover { animation-name: egg-still; }
  .egg-top, .egg-confetti, .egg-crack { animation: none; }
  .egg-pop { animation-name: egg-still; }
  @keyframes egg-still { from, to { transform: none; } }
}
</style>

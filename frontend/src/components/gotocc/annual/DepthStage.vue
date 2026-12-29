<template>
  <!-- 清新淡紫青绿四层纵深舞台：远景水彩画、通透色彩雾层、漂浮光尘星点，最前面承托页面内容。 -->
  <div ref="stageRef" class="stage" :data-tone="tone" :style="stageVars" aria-hidden="true">
    <div class="stage-sky"></div>
    <div class="stage-painting" :style="{ opacity: scene.paint }">
      <Transition name="stage-art">
        <img :key="src" :src="src" :style="{ objectPosition: scene.focus }" alt="" draggable="false" />
      </Transition>
    </div>
    <div class="stage-veil"></div>
    <div class="stage-haze" :data-haze="scene.haze"></div>
    <div class="stage-beams"><i></i><i></i><i></i></div>

    <div class="stage-stars" :data-on="starry || undefined">
      <i v-for="star in STARS" :key="star.key" :style="star.style"></i>
      <b></b><b></b>
    </div>
    <div class="stage-motes">
      <i v-for="mote in MOTES" :key="mote.key" :data-near="mote.near || undefined" :style="mote.style"></i>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { artUrl } from './editions'
import type { Scene, Sky, Tone } from './scenes'

const props = defineProps<{ year: number; scene: Scene; sky: Sky; tone: Tone; starry: boolean }>()

const src = computed(() => artUrl(props.year, props.scene.art))
const stageVars = computed(() => ({
  ...Object.fromEntries(props.sky.map((color, index) => [`--sky-${index + 1}`, color])),
  '--light-x': `${props.scene.light[0]}%`,
  '--light-y': `${props.scene.light[1]}%`,
}))

const spread = (index: number, step: number) => ((index * step) % 1) * 100
const MOTES = Array.from({ length: 24 }, (_, i) => {
  const near = i % 6 === 0
  const size = near ? 11 + (i % 4) * 4 : 2.5 + (i % 3) * 1.2
  return {
    key: i,
    near,
    style: {
      left: `${spread(i + 1, .618)}%`,
      top: `${16 + spread(i + 1, .377) * .78}%`,
      width: `${size}px`,
      height: `${size}px`,
      animationDuration: `${16 + (i % 7) * 3}s`,
      animationDelay: `${-(i * 2.1)}s`,
    },
  }
})
const STARS = Array.from({ length: 46 }, (_, i) => ({
  key: i,
  style: {
    left: `${spread(i + 1, .618)}%`,
    top: `${spread(i + 1, .277) * .62}%`,
    width: `${1.5 + (i % 3)}px`,
    height: `${1.5 + (i % 3)}px`,
    animationDuration: `${3 + (i % 5)}s`,
    animationDelay: `${-(i * .7)}s`,
  },
}))

const stageRef = ref<HTMLElement | null>(null)
let targetX = 0, targetY = 0, x = 0, y = 0, frame = 0
function follow() {
  x += (targetX - x) * .06
  y += (targetY - y) * .06
  const root = stageRef.value?.parentElement
  if (root) {
    root.style.setProperty('--px', x.toFixed(4))
    root.style.setProperty('--py', y.toFixed(4))
  }
  frame = Math.abs(targetX - x) + Math.abs(targetY - y) > .002 ? requestAnimationFrame(follow) : 0
}
function onPointer(event: PointerEvent) {
  if (event.pointerType === 'touch') return
  targetX = (event.clientX / window.innerWidth) * 2 - 1
  targetY = (event.clientY / window.innerHeight) * 2 - 1
  if (!frame) frame = requestAnimationFrame(follow)
}
onMounted(() => {
  if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) window.addEventListener('pointermove', onPointer, { passive: true })
})
onBeforeUnmount(() => {
  window.removeEventListener('pointermove', onPointer)
  cancelAnimationFrame(frame)
})
</script>

<style scoped>
.stage {
  position: absolute; inset: 0; z-index: -1; overflow: hidden; pointer-events: none;
  transition: --sky-1 1200ms ease, --sky-2 1200ms ease, --sky-3 1200ms ease, --sky-4 1200ms ease, --sky-5 1200ms ease;
}
.stage > * { position: absolute; inset: 0; }
.stage-sky { background-image: linear-gradient(180deg, var(--sky-1), var(--sky-2) 26%, var(--sky-3) 52%, var(--sky-4) 76%, var(--sky-5)); }

.stage-painting { inset: -3%; transform: translate3d(calc(var(--px, 0) * -9px), calc(var(--py, 0) * -6px), 0); transition: opacity 900ms ease; }
.stage-painting img { position: absolute; inset: 0; height: 100%; width: 100%; object-fit: cover; animation: stage-breathe 36s ease-in-out infinite alternate; }
.stage-art-enter-active, .stage-art-leave-active { transition: opacity 900ms ease; }
.stage-art-enter-from, .stage-art-leave-to { opacity: 0; }
@keyframes stage-breathe { from { transform: scale(1.03) translate3d(-.5%, .3%, 0); } to { transform: scale(1.08) translate3d(.6%, -.5%, 0); } }

/* 通透的淡紫青绿大气纵深光雾，不发灰、不偏橙 */
.stage-veil {
  background-image:
    radial-gradient(50% 54% at var(--light-x) var(--light-y), rgb(255 255 255 / 44%), rgb(208 242 246 / 16%) 48%, transparent 76%),
    linear-gradient(180deg, color-mix(in srgb, var(--sky-1) 34%, transparent), transparent 36%, transparent 66%, color-mix(in srgb, var(--sky-5) 38%, transparent));
}
.stage[data-tone='cream'] .stage-veil {
  background-image:
    radial-gradient(50% 54% at var(--light-x) var(--light-y), rgb(176 236 240 / 20%), transparent 68%),
    linear-gradient(180deg, rgb(24 24 62 / 46%), rgb(36 36 86 / 16%) 46%, rgb(22 30 62 / 44%));
}

.stage-haze[data-haze='left'] {
  background-image: linear-gradient(102deg, rgb(250 253 255 / 66%) 0%, rgb(244 248 255 / 38%) 34%, transparent 64%);
}
.stage-haze[data-haze='center'] {
  background-image: radial-gradient(64% 66% at 50% 48%, rgb(252 254 255 / 42%), transparent 76%);
}
.stage-haze[data-haze='full'] {
  background-image: linear-gradient(180deg, rgb(250 253 255 / 36%), rgb(244 251 252 / 22%) 50%, rgb(250 253 255 / 34%));
}
.stage[data-tone='cream'] .stage-haze {
  background-image: radial-gradient(76% 68% at 50% 48%, rgb(24 26 68 / 26%), rgb(20 22 58 / 48%));
}

/* 柔和的清晨光柱 */
.stage-beams { opacity: .34; mix-blend-mode: screen; transform: translate3d(calc(var(--px, 0) * 6px), 0, 0); }
.stage-beams i {
  position: absolute; top: -20%; width: 22%; height: 140%;
  background-image: linear-gradient(180deg, rgb(255 255 255 / 55%), rgb(200 245 240 / 16%) 55%, transparent);
  transform: rotate(-16deg); filter: blur(22px);
}
.stage-beams i:nth-child(1) { left: 14%; }
.stage-beams i:nth-child(2) { left: 44%; width: 16%; opacity: .7; }
.stage-beams i:nth-child(3) { left: 70%; width: 18%; opacity: .55; }
.stage[data-tone='cream'] .stage-beams { opacity: .14; }

/* 漂浮的淡紫与薄荷光尘 */
.stage-motes { transform: translate3d(calc(var(--px, 0) * 14px), calc(var(--py, 0) * 10px), 0); }
.stage-motes i {
  position: absolute; border-radius: 50%;
  background-image: radial-gradient(circle, rgb(255 255 255 / 92%), rgb(196 244 238 / 48%) 55%, transparent);
  animation: mote-float linear infinite;
}
.stage-motes i[data-near] { filter: blur(3px); opacity: .55; background-image: radial-gradient(circle, rgb(232 224 255 / 80%), rgb(186 242 234 / 30%) 60%, transparent); }
@keyframes mote-float {
  0% { transform: translate3d(0, 18px, 0); opacity: 0; }
  18% { opacity: .82; }
  82% { opacity: .72; }
  100% { transform: translate3d(16px, -68px, 0); opacity: 0; }
}

/* 星夜与流星 */
.stage-stars { opacity: 0; transition: opacity 1000ms ease; }
.stage-stars[data-on] { opacity: 1; }
.stage-stars i {
  position: absolute; border-radius: 50%; background-color: #f4faff;
  box-shadow: 0 0 8px rgb(196 240 255 / 85%);
  animation: star-twinkle ease-in-out infinite alternate;
}
@keyframes star-twinkle { from { opacity: .28; transform: scale(.75); } to { opacity: 1; transform: scale(1.25); } }
.stage-stars b {
  position: absolute; top: 14%; right: 20%; width: 140px; height: 2px; border-radius: 2px;
  background-image: linear-gradient(90deg, transparent, rgb(216 250 252 / 92%));
  transform: rotate(-24deg); opacity: 0;
  animation: meteor 8s 2.2s ease-in infinite;
}
.stage-stars b:nth-of-type(2) { top: 28%; right: 44%; width: 100px; animation-delay: 6.4s; }
@keyframes meteor {
  0%, 84% { opacity: 0; transform: translate3d(80px, -36px, 0) rotate(-24deg); }
  89% { opacity: .9; }
  100% { opacity: 0; transform: translate3d(-240px, 108px, 0) rotate(-24deg); }
}
@media (prefers-reduced-motion: reduce) {
  .stage-painting img, .stage-motes i, .stage-stars i, .stage-stars b { animation: none; }
}
</style>

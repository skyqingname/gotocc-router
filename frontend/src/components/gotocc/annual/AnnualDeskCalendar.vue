<template>
  <div class="desk">
    <div class="desk-stand" aria-hidden="true"></div>
    <div class="desk-stack">
      <span class="desk-sheet" data-depth="3" aria-hidden="true"></span>
      <span class="desk-sheet" data-depth="2" aria-hidden="true"></span>
      <span class="desk-sheet" data-depth="1" aria-hidden="true"></span>
      <div class="desk-page" :data-final="!running || undefined">
        <div class="desk-head"><span>{{ monthName(date.getMonth() + 1) }}</span><span>{{ weekdayName(date.getDay()) }}</span></div>
        <strong class="an-figure">{{ date.getDate() }}</strong>
        <span class="desk-year">{{ date.getFullYear() }}</span>
      </div>
      <span v-if="torn" :key="torn.key" class="desk-torn" :data-left="torn.key % 2 || undefined" aria-hidden="true"><i></i><b class="an-figure">{{ torn.date.getDate() }}</b></span>
      <span class="desk-ring" aria-hidden="true"></span><span class="desk-ring" aria-hidden="true"></span>
      <span v-if="!running" class="desk-stamp an-serif">{{ t('annualReport.journey.stamp') }}</span>
    </div>
    <button type="button" class="desk-replay" :disabled="running" @click="play">{{ t('annualReport.journey.replay') }}</button>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAnnual } from './context'
import { monthName, toDate, weekdayName } from './format'

const props = defineProps<{ target: string; start: string }>()
const { t } = useI18n()
const { audio } = useAnnual()
const SHEETS = 6

const target = computed(() => toDate(props.target))
const pages = computed(() => {
  const from = toDate(props.start)
  const days = Math.round((target.value.getTime() - from.getTime()) / 864e5)
  return Array.from({ length: SHEETS }, (_, i) => {
    const eased = 1 - (1 - i / (SHEETS - 1)) ** 1.7
    return new Date(from.getFullYear(), from.getMonth(), from.getDate() + Math.round(days * eased))
  })
})
const index = ref(0)
const running = ref(true)
const torn = ref<{ key: number; date: Date } | null>(null)
const date = computed(() => pages.value[index.value]!)
let timer = 0

function play() {
  window.clearTimeout(timer)
  index.value = 0
  torn.value = null
  running.value = true
  timer = window.setTimeout(tear, 260)
}
function tear() {
  torn.value = { key: index.value, date: date.value }
  index.value += 1
  audio.playPaperFlip()
  if (index.value === SHEETS - 1) {
    running.value = false
    return
  }
  timer = window.setTimeout(tear, 110 + index.value * 26)
}
onMounted(() => {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    index.value = SHEETS - 1
    running.value = false
  } else play()
})
onBeforeUnmount(() => window.clearTimeout(timer))
</script>

<style scoped>
.desk { position: relative; display: grid; justify-items: center; gap: 26px; perspective: 1200px; }
.desk-stack { position: relative; width: 248px; transform: rotateX(5deg) rotateY(calc(-7deg + var(--px, 0) * 4deg)) rotate(-2.5deg); transform-style: preserve-3d; }
.desk-stand { position: absolute; left: 50%; top: 38px; height: 276px; width: 284px; margin-left: -134px; border-radius: 18px; background-image: linear-gradient(148deg, #8677e8, #369f9a); box-shadow: 0 42px 56px -28px rgb(54 62 126 / 48%); transform: rotate(-2.5deg) skewX(-2.5deg); }
.desk-sheet, .desk-page, .desk-torn { border-radius: 12px; color: var(--an-ink); background-color: #fbfdff; background-image: var(--an-fiber); box-shadow: 0 0 0 1px rgb(120 112 204 / 22%); }
.desk-sheet { position: absolute; inset: 0; }
.desk-sheet[data-depth='1'] { transform: translate(3px, 5px); }
.desk-sheet[data-depth='2'] { transform: translate(6px, 10px); }
.desk-sheet[data-depth='3'] { transform: translate(9px, 15px); box-shadow: 0 0 0 1px rgb(120 112 204 / 22%), 0 24px 38px -12px rgb(64 74 134 / 36%); }
.desk-page { position: relative; display: grid; justify-items: center; padding-bottom: 22px; }
.desk-head { display: flex; width: 100%; justify-content: space-between; border-radius: 12px 12px 0 0; padding: 20px 20px 9px; font-family: var(--an-serif); font-size: 15.5px; font-weight: 700; color: #ffffff; background-image: linear-gradient(125deg, #7c6ae6, #32b5a4); }
.desk-page strong { margin-top: 24px; font-size: 124px; color: #303b5e; }
.desk-page[data-final] strong { background-image: linear-gradient(140deg, #6452cf, #1e9e8e); background-clip: text; -webkit-background-clip: text; color: transparent; }
.desk-year { margin-top: 12px; font-family: var(--an-serif); font-size: 15px; color: var(--an-ink-soft); }
.desk-torn { position: absolute; inset: 0; z-index: 3; display: grid; place-items: center; overflow: hidden; transform-origin: 82% 0; animation: desk-tear 660ms cubic-bezier(.4, 0, .8, .6) forwards; pointer-events: none; }
.desk-torn i { position: absolute; inset: 0 0 auto; height: 48px; background-image: linear-gradient(125deg, #7c6ae6, #32b5a4); }
.desk-torn b { margin-top: 24px; font-size: 124px; opacity: .7; }
@keyframes desk-tear {
  0% { transform: rotate(0) translateY(0); opacity: 1; }
  100% { transform: rotate(-28deg) translate(-120px, 190px) scale(.86); opacity: 0; }
}
.desk-torn[data-left] { transform-origin: 18% 0; animation-name: desk-tear-r; }
@keyframes desk-tear-r {
  0% { transform: rotate(0) translateY(0); opacity: 1; }
  100% { transform: rotate(24deg) translate(110px, 190px) scale(.86); opacity: 0; }
}
.desk-ring { position: absolute; top: -11px; left: 52px; z-index: 4; height: 24px; width: 9px; border-radius: 5px; background-image: linear-gradient(90deg, #d7e3f5, #ffffff 50%, #9fb3d4); box-shadow: 0 3px 6px rgb(46 54 102 / 34%); }
.desk-ring + .desk-ring { left: auto; right: 52px; }
.desk-stamp {
  position: absolute; right: -16px; bottom: 26px; z-index: 4; display: grid; height: 74px; width: 74px; place-items: center;
  border: 2px solid #6b59d6; border-radius: 50%; box-shadow: inset 0 0 0 3px #fafdff, inset 0 0 0 4.5px #32b5a4;
  font-size: 13.5px; font-weight: 700; color: #5242b8; background-color: rgb(248 252 255 / 94%);
  transform: rotate(-14deg); animation: stamp-in 420ms var(--an-ease) both;
}
@keyframes stamp-in { from { opacity: 0; transform: scale(1.7) rotate(-24deg); } }
.desk-replay { font-size: 13.5px; color: var(--an-fg-soft); text-decoration: underline; text-underline-offset: 4px; text-shadow: var(--an-shade); }
.desk-replay:disabled { opacity: .45; }
</style>

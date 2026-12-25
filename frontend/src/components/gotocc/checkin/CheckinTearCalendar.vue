<template>
  <div class="tear" :data-state="state" :data-just="justSigned || undefined">
    <div class="tear-tilt">
      <span class="tear-sheet" data-depth="3" aria-hidden="true"></span>
      <span class="tear-sheet" data-depth="2" aria-hidden="true"></span>
      <span class="tear-sheet" data-depth="1" aria-hidden="true"></span>
      <!-- 签到那一下撕走的旧页 -->
      <span v-if="justSigned" class="tear-off" aria-hidden="true"><i></i><b>{{ day }}</b></span>

      <div class="tear-page">
        <span class="tear-ring" aria-hidden="true"></span>
        <span class="tear-ring" aria-hidden="true"></span>
        <div class="tear-head">
          <span>{{ monthLabel }}</span>
          <span>{{ weekdayLabel }}</span>
        </div>
        <div class="tear-body">
          <strong>{{ day }}</strong>
          <span>TODAY</span>
        </div>
        <slot />
      </div>

      <span v-if="state === 'done'" class="tear-medal" aria-hidden="true"><Icon name="check" size="md" :stroke-width="3" /></span>

      <svg v-if="festive === 'christmas'" class="tear-hat" viewBox="0 0 90 70" aria-hidden="true">
        <path d="M14 52C18 24 40 6 62 12c10 3 17 13 18 26-6-7-12-9-18-8 4 6 6 13 6 22z" fill="#d6202f" />
        <path d="M14 52C20 30 36 14 56 12 42 20 32 34 30 52z" fill="#ef4b4f" opacity=".6" />
        <rect x="8" y="47" width="66" height="16" rx="8" fill="#ffffff" />
        <circle cx="80" cy="42" r="8" fill="#ffffff" />
      </svg>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import type { FestiveTheme } from '@/components/gotocc/festive/festive'
import { getLocale } from '@/i18n'

// 斜放的手撕台历：印今天的日期，底部一条由插槽放签到按钮。签到成功时旧页撕走飞落、盖上勾章；
// 圣诞当天页角戴一顶圣诞帽。日期是站点时区的日历日，只拿来排版。
const props = defineProps<{ today: string; state: 'ready' | 'done' | 'locked'; justSigned: boolean; festive: FestiveTheme | null }>()

const date = computed(() => {
  const [year, month, day] = props.today.split('-').map(Number) as [number, number, number]
  return new Date(year, month - 1, day)
})
const day = computed(() => date.value.getDate())
const monthLabel = computed(() => `${date.value.getFullYear()} · ${new Intl.DateTimeFormat(getLocale(), { month: 'short' }).format(date.value)}`)
const weekdayLabel = computed(() => new Intl.DateTimeFormat(getLocale(), { weekday: 'short' }).format(date.value))
</script>

<style scoped>
.tear { --console-page: #ffffff; --page-edge: #dcd6cf; --page-text: #1f1b17; display: grid; width: 216px; flex: none; place-items: center; padding: 18px 12px 22px; perspective: 900px; }
.dark .tear { --console-page: #f6f2ed; }
.tear-tilt { position: relative; width: 176px; transform: rotate(-7deg); transition: transform 420ms var(--motion-ease-fluid); }
.tear:hover .tear-tilt { transform: rotate(-3.5deg) translateY(-3px); }
.tear-sheet { position: absolute; inset: 0; border-radius: 12px; background: var(--console-page); box-shadow: 0 0 0 1px var(--page-edge); }
.tear-sheet[data-depth='1'] { transform: translate(2px, 4px); }
.tear-sheet[data-depth='2'] { transform: translate(4px, 8px); }
.tear-sheet[data-depth='3'] { transform: translate(6px, 12px); background: var(--console-wf-main); box-shadow: 0 26px 36px -20px rgb(60 30 10 / 45%); }
.tear-page {
  position: relative; display: flex; flex-direction: column; border-radius: 12px; color: var(--page-text);
  background: var(--console-page); box-shadow: 0 0 0 1px var(--page-edge);
}
.tear-ring {
  position: absolute; top: -11px; z-index: 2; height: 24px; width: 10px; border-radius: 6px;
  --console-metal: linear-gradient(90deg, #55585e, #e9ebee 45%, #8b8f96 70%, #4b4e54); background: var(--console-metal); box-shadow: 0 2px 4px rgb(0 0 0 / 30%);
}
.tear-ring:nth-of-type(1) { left: 36px; }
.tear-ring:nth-of-type(2) { right: 36px; }
.tear-head {
  display: flex; justify-content: space-between; border-radius: 12px 12px 0 0; padding: 17px 14px 7px;
  font-size: 12.5px; font-weight: 700; color: var(--console-wf-paper-ink); background: var(--console-wf-paper-soft);
}
.tear-body { display: flex; flex-direction: column; align-items: center; padding: 8px 0 12px; line-height: 1; }
.tear-body strong { font-size: 54px; font-weight: 750; letter-spacing: -.035em; }
.tear-body span { margin-top: 5px; font-size: 11px; font-weight: 650; letter-spacing: .12em; color: #77706a; }
.tear-medal {
  position: absolute; right: -20px; top: 74px; z-index: 3; display: grid; height: 44px; width: 44px; place-items: center; border-radius: 9999px;
  color: var(--wf-on); background: var(--console-wf-main); box-shadow: 0 0 0 4px var(--console-page), 0 10px 20px -8px rgb(60 30 10 / 55%);
}
.tear[data-just] .tear-medal { animation: tear-stamp 560ms var(--motion-ease-fluid) 520ms both; }
@keyframes tear-stamp { 0% { opacity: 0; transform: scale(2.4) rotate(-30deg); } 60% { opacity: 1; transform: scale(.9) rotate(4deg); } 100% { transform: scale(1) rotate(0); } }
.tear-off {
  position: absolute; inset: 0; z-index: 4; display: grid; place-items: center; overflow: hidden; border-radius: 12px; pointer-events: none;
  color: var(--page-text); background: var(--console-page); box-shadow: 0 0 0 1px var(--page-edge), 0 20px 30px -18px rgb(60 30 10 / 50%);
  transform-origin: 20% 0; animation: tear-away 980ms cubic-bezier(.45, .05, .7, .4) both;
}
.tear-off i { position: absolute; inset: 0 0 auto; height: 38px; background: var(--console-wf-paper-soft); }
.tear-off b { font-size: 54px; font-weight: 750; letter-spacing: -.035em; }
@keyframes tear-away {
  0% { transform: none; opacity: 1; }
  28% { transform: rotateX(-24deg) rotate(5deg) translateY(4px); opacity: 1; }
  100% { transform: translate(70px, 210px) rotate(38deg) rotateX(40deg); opacity: 0; }
}
.tear-hat { position: absolute; left: -26px; top: -38px; z-index: 5; width: 74px; transform: rotate(-16deg); filter: drop-shadow(0 6px 8px rgb(60 10 10 / 28%)); }
@media (prefers-reduced-motion: reduce) {
  .tear-tilt { transition: none; }
  .tear-off { display: none; }
  .tear[data-just] .tear-medal { animation: none; }
}
</style>

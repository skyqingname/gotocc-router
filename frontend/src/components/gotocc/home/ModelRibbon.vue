<template>
  <!-- 模型环带：一条斜贴在页面上的长带，各家模型的图标和名字用星标隔开，持续横向滚动；鼠标停在上面时暂停。 -->
  <div ref="stageRef" class="ribbon-stage" :aria-label="t('home.ribbon.label')" role="img">
    <div class="ribbon" :style="ribbonStyle">
      <div class="ribbon-track" :class="{ 'ribbon-track-paused': !active }">
        <div v-for="copy in 2" :key="copy" class="ribbon-copy" :aria-hidden="true">
          <span v-for="(item, index) in items" :key="`${copy}-${index}`" class="ribbon-item">
            <ProviderIcon :brand="item.brand" size="1.1em" color="currentColor" />
            <span>{{ item.name }}</span>
            <span class="ribbon-star">✦</span>
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ProviderIcon from '@/components/common/ProviderIcon.vue'
import { homeLoginMotion } from '@/components/gotocc/motion/homeMotion'
import { useViewportActive } from './useViewportActive'

// 模型名单、倾斜角度、滚完一圈的时长和每份重复几遍，都在根目录 home-login-motion.json 的 model_ribbon。
const cfg = homeLoginMotion.model_ribbon
const { t } = useI18n()

const stageRef = ref<HTMLElement | null>(null)
// 滚出视口、切到后台或开启「减少动态效果」时停住。
const { active } = useViewportActive(stageRef)

// 一份里把名单重复几遍，保证一份的长度超过最宽的屏幕，两份首尾相接时看不到缝。
const items = computed(() => Array.from({ length: cfg.repeat }, () => cfg.models).flat())

const ribbonStyle = computed(() => ({
  '--ribbon-tilt': `${cfg.tilt_deg}deg`,
  '--ribbon-loop': `${cfg.loop_seconds}s`,
}))
</script>

<style scoped>
.ribbon-stage {
  position: relative;
  overflow: hidden;
  padding: clamp(28px, 4vw, 52px) 0;
}

/* 浅色页面上是一条近黑的带子配白字，深色页面上反过来；上下各有一道细线隔着一点距离，像压在纸上的胶带。 */
.ribbon {
  --ribbon-bg: #121118;
  --ribbon-ink: #f6f5fb;
  --ribbon-line: #121118;
  position: relative;
  left: -5%;
  width: 110%;
  transform: rotate(var(--ribbon-tilt));
  background: var(--ribbon-bg);
  color: var(--ribbon-ink);
  box-shadow: 0 18px 40px -24px rgb(18 17 24 / 55%);
}

:global(.dark) .ribbon {
  --ribbon-bg: #ececf1;
  --ribbon-ink: #121118;
  --ribbon-line: #ececf1;
  box-shadow: 0 18px 40px -24px rgb(0 0 0 / 70%);
}

.ribbon::before,
.ribbon::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  height: 1px;
  background: var(--ribbon-line);
  opacity: 0.8;
}

.ribbon::before {
  top: -6px;
}

.ribbon::after {
  bottom: -6px;
}

.ribbon-track {
  display: flex;
  width: max-content;
  animation: ribbon-scroll var(--ribbon-loop) linear infinite;
}

.ribbon:hover .ribbon-track,
.ribbon-track-paused {
  animation-play-state: paused;
}

.ribbon-copy {
  display: flex;
  flex-shrink: 0;
}

.ribbon-item {
  display: inline-flex;
  align-items: center;
  gap: 0.55em;
  padding: clamp(10px, 1.4vw, 15px) 0;
  font-size: clamp(14px, 1.5vw, 18px);
  font-weight: 700;
  letter-spacing: 0.01em;
  white-space: nowrap;
}

.ribbon-star {
  margin: 0 1.4em;
  font-size: 0.85em;
  opacity: 0.9;
}

@keyframes ribbon-scroll {
  from { transform: translateX(0); }
  to { transform: translateX(-50%); }
}

@media (prefers-reduced-motion: reduce) {
  .ribbon-track {
    animation: none;
  }
}
</style>

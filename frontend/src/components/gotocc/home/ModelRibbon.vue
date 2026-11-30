<template>
  <!-- 模型环带：一条斜贴在页面上的长带，各家模型的图标和名字用星标隔开，持续横向滚动；鼠标停在上面时暂停。 -->
  <div ref="stageRef" class="ribbon-stage" :aria-label="t('home.ribbon.label')" role="img">
    <div class="ribbon" :style="ribbonStyle">
      <div class="ribbon-track" :class="{ 'ribbon-track-paused': !active }">
        <div v-for="copy in 2" :key="copy" class="ribbon-copy" :aria-hidden="true">
          <span v-for="(item, index) in items" :key="`${copy}-${index}`" class="ribbon-item">
            <!-- 各家 logo 用原本的品牌配色；Gemini 用四色的 Google「G」。 -->
            <GoogleMark v-if="item.brand === 'gemini'" class="ribbon-mark" />
            <ProviderIcon v-else :brand="item.brand" size="1.1em" />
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
import GoogleMark from '@/components/auth/GoogleMark.vue'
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
/* 舞台按整个视口宽度铺开（纸面在视口里居中），带子两头伸出屏幕，由舞台裁齐。 */
.ribbon-stage {
  position: relative;
  left: 50%;
  width: 100vw;
  margin-left: -50vw;
  overflow: hidden;
  padding: clamp(28px, 4vw, 52px) 0;
}

/* 浅色长带配深色字，各家 logo 保留原本的品牌配色；上下各有一道细线隔着一点距离，像压在页面上的胶带。
   深色模式下也用浅色带（稍暗一点不刺眼），黑色的 OpenAI、Grok 标志才看得见。 */
.ribbon {
  position: relative;
  left: -5%;
  width: 110%;
  transform: rotate(var(--ribbon-tilt));
  background-color: #ffffff;
  color: #1c1b24;
  box-shadow: 0 0 0 1px rgb(28 27 36 / 6%), 0 16px 36px -20px rgb(60 50 120 / 32%);
}

.dark .ribbon {
  background-color: #eeedf3;
  box-shadow: 0 16px 36px -20px rgb(0 0 0 / 70%);
}

.ribbon::before,
.ribbon::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  height: 1px;
  background-color: rgb(28 27 36 / 22%);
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

.ribbon-mark {
  width: 1.1em;
  height: 1.1em;
  flex-shrink: 0;
}

.dark .ribbon::before,
.dark .ribbon::after {
  background-color: rgb(238 237 243 / 40%);
}

/* 星标用品牌紫，和各家 logo 一起点缀颜色。 */
.ribbon-star {
  color: #7c3aed;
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

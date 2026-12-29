<template>
  <!-- 极简浮动翻页：只留上一页和下一页，把整个画布还给手绘风景 -->
  <footer class="an-footer">
    <button v-if="index > 0" type="button" class="foot-btn foot-prev" @click="emit('go', index - 1)">
      <Icon name="chevronLeft" size="sm" />
      <span>{{ t('annualReport.chrome.prev') }}</span>
    </button>
    <span v-else aria-hidden="true"></span>

    <button v-if="!last" type="button" class="foot-btn foot-next" @click="emit('go', index + 1)">
      <span>{{ t('annualReport.chrome.next') }}</span>
      <Icon name="arrowRight" size="sm" />
    </button>
    <button v-else type="button" class="foot-btn foot-next" @click="emit('go', 0)">
      <Icon name="refresh" size="sm" />
      <span>{{ t('annualReport.chrome.replay') }}</span>
    </button>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { ChapterId } from './context'

const props = defineProps<{ chapters: ChapterId[]; index: number }>()
const emit = defineEmits<{ go: [index: number] }>()
const { t } = useI18n()
const last = computed(() => props.index === props.chapters.length - 1)
</script>

<style scoped>
.an-footer {
  position: relative;
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 6px 26px calc(18px + env(safe-area-inset-bottom));
  pointer-events: none;
}
.foot-btn {
  pointer-events: auto;
  display: inline-flex;
  min-height: 44px;
  align-items: center;
  gap: 8px;
  border-radius: 999px;
  padding: 0 22px;
  font-size: 14.5px;
  font-weight: 600;
  white-space: nowrap;
  backdrop-filter: blur(16px) saturate(1.3);
  transition: transform 200ms var(--an-ease), background-color 200ms, box-shadow 200ms, filter 200ms;
}
.foot-prev {
  border: 1px solid var(--an-chrome-line);
  color: var(--an-fg);
  background-color: var(--an-chrome);
  box-shadow: 0 8px 20px -10px rgb(60 66 122 / 24%);
}
.foot-prev:hover { transform: translateX(-2px); filter: brightness(1.04); }
.foot-next {
  border: 1px solid rgb(255 255 255 / 34%);
  color: #ffffff;
  background-image: linear-gradient(122deg, #7c6ae6 0%, #44b5a6 100%);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 45%), 0 10px 24px -10px rgb(78 72 184 / 52%);
}
.foot-next:hover { transform: translateY(-1px); filter: brightness(1.06); }
.foot-next:active, .foot-prev:active { transform: translateY(1px); }
.foot-next :deep(svg) { transition: transform 240ms var(--an-ease); }
.foot-next:hover :deep(svg) { transform: translateX(3px); }
@media (max-width: 767px) {
  .an-footer { padding: 4px 14px calc(14px + env(safe-area-inset-bottom)); }
  .foot-btn { min-height: 42px; padding: 0 18px; font-size: 14px; }
}
</style>

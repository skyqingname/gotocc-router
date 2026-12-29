<template>
  <div class="an-modal" @click.self="emit('close')">
    <article ref="panelRef" class="an-paper letter" role="dialog" aria-modal="true" tabindex="-1" :aria-label="t('annualReport.letter.title', { year: report.year })">
      <button type="button" class="an-close" :aria-label="t('annualReport.common.close')" @click="emit('close')"><Icon name="x" size="md" /></button>
      <div class="stamp" aria-hidden="true">
        <span class="stamp-paper">
          <span class="stamp-art">
            <svg viewBox="0 0 48 48" fill="none">
              <path d="M24 6 C25.6 18 30 22.4 42 24 C30 25.6 25.6 30 24 42 C22.4 30 18 25.6 6 24 C18 22.4 22.4 18 24 6Z" fill="#ffffff" opacity=".94" />
              <circle cx="35" cy="13" r="2.2" fill="#d9f9f2" />
              <circle cx="13" cy="35" r="1.8" fill="#ede9fe" />
            </svg>
          </span>
          <b class="an-figure">{{ report.year }}</b>
        </span>
        <svg class="stamp-mark" viewBox="0 0 120 80"><g fill="none" stroke="#6251c8" stroke-width="1.8"><circle cx="38" cy="40" r="30" /><circle cx="38" cy="40" r="23" stroke-width="1.1" /><path d="M66 26q12-6 24 0t26 0M68 40q12-6 24 0t24 0M66 54q12-6 24 0t26 0" /></g><text x="38" y="45" text-anchor="middle" font-size="13" font-weight="700" fill="#5242b8">12.31</text></svg>
      </div>
      <h2 class="an-serif">{{ t('annualReport.letter.title', { year: report.year }) }}</h2>
      <div class="letter-body">
        <p>{{ t('annualReport.letter.to', { name: report.user.display_name }) }}</p>
        <p>{{ t('annualReport.letter.p1', { days: full(report.user.days_since_join) }) }}</p>
        <p>{{ t('annualReport.letter.p2') }}</p>
        <p>{{ t('annualReport.letter.p3', { next: report.year + 1 }) }}</p>
      </div>
      <p class="letter-sign">{{ report.site_name }}<br />{{ t('annualReport.letter.date', { year: report.year }) }}</p>
    </article>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useDialogFocus } from '@/composables/useDialogFocus'
import { useAnnual } from './context'
import { full } from './format'

const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const annual = useAnnual()
const report = computed(() => annual.report.value!)
const panelRef = ref<HTMLElement | null>(null)
useDialogFocus(() => true, panelRef, () => emit('close'))
</script>

<style scoped>
.letter { width: min(610px, 100%); padding: 44px 48px 38px; outline: none; border-radius: 12px; }
.letter::before { content: ''; position: absolute; inset: 0 0 auto; height: 8px; border-radius: 12px 12px 0 0; background-image: repeating-linear-gradient(116deg, #8676eb 0 22px, #fafdff 22px 34px, #3bc4b0 34px 56px, #fafdff 56px 68px); }
.letter h2 { padding-right: 146px; font-size: 28px; font-weight: 700; line-height: 1.35; color: var(--an-ink); }
.letter-body { display: grid; gap: 14px; margin-top: 24px; }
.letter-body, .letter-sign { font-family: "Kaiti SC", "STKaiti", "KaiTi", "LXGW WenKai", Georgia, serif; font-size: 18px; line-height: 1.95; color: #2b3858; }
.letter-sign { margin-top: 24px; text-align: right; color: #475878; }
.stamp { position: absolute; right: 44px; top: 36px; rotate: 4deg; }
.stamp-paper {
  display: grid; width: 92px; justify-items: center; gap: 4px; padding: 10px; background-color: #ffffff;
  -webkit-mask: radial-gradient(circle 3px, transparent 92%, #000 98%) -5px -5px / 10px 10px, linear-gradient(#000 0 0) 50% / calc(100% - 8px) calc(100% - 8px) no-repeat;
  mask: radial-gradient(circle 3px, transparent 92%, #000 98%) -5px -5px / 10px 10px, linear-gradient(#000 0 0) 50% / calc(100% - 8px) calc(100% - 8px) no-repeat;
  filter: drop-shadow(0 4px 8px rgb(74 84 146 / 26%));
}
.stamp-art { display: grid; height: 74px; width: 72px; place-items: center; border-radius: 4px; background-image: linear-gradient(148deg, #8a7af0, #5c9be6 55%, #38c5b2); }
.stamp-art svg { height: 42px; width: 42px; }
.stamp-paper b { font-size: 14.5px; color: #5446ba; }
.stamp-mark { position: absolute; left: -60px; top: 32px; width: 110px; opacity: .66; rotate: -13deg; }
@media (max-width: 639px) { .letter { padding: 34px 24px 28px; } .letter h2 { padding-right: 104px; font-size: 23px; } .stamp { right: 20px; top: 50px; scale: .84; } .letter-body { margin-top: 40px; } .letter-body, .letter-sign { font-size: 16.5px; } }
</style>

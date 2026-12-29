<template>
  <div class="gift-wrap">
    <button
      type="button"
      class="gift-btn"
      :data-ready="canClaim || undefined"
      :data-opened="claimed || undefined"
      :data-soldout="soldOut || undefined"
      :disabled="submitting || soldOut"
      @click="onTap"
    >
      <span class="gift-icon" aria-hidden="true">
        <svg v-if="!claimed" viewBox="0 0 44 44" fill="none">
          <!-- 礼盒盒身 -->
          <rect x="7" y="20" width="30" height="19" rx="4.5" fill="url(#gb-body)" />
          <rect x="20" y="20" width="4" height="19" fill="#ffffff" fill-opacity=".86" />
          <!-- 礼盒盒盖（悬停与待拆时微微抬起） -->
          <g class="gift-lid">
            <rect x="5" y="13" width="34" height="8" rx="3.2" fill="url(#gb-lid)" />
            <rect x="20" y="13" width="4" height="8" fill="#ffffff" fill-opacity=".92" />
            <!-- 蝴蝶结 -->
            <path d="M22 13 C18 7.5 11.5 7.5 12.5 11.5 C13.2 13.8 18.2 13.4 22 13 Z" fill="#fefeff" stroke="#7c6ae6" stroke-width="1.4" stroke-linejoin="round" />
            <path d="M22 13 C26 7.5 32.5 7.5 31.5 11.5 C30.8 13.8 25.8 13.4 22 13 Z" fill="#fefeff" stroke="#28b09d" stroke-width="1.4" stroke-linejoin="round" />
            <circle cx="22" cy="12.6" r="2.3" fill="#ffffff" stroke="#6c5cd8" stroke-width="1.2" />
          </g>
          <!-- 星光闪点 -->
          <path class="gift-spark" d="M38 6 L39 8.5 L41.5 9.5 L39 10.5 L38 13 L37 10.5 L34.5 9.5 L37 8.5 Z" fill="#7c6ae6" />
          <path class="gift-spark s2" d="M7 5 L7.7 6.8 L9.5 7.5 L7.7 8.2 L7 10 L6.3 8.2 L4.5 7.5 L6.3 6.8 Z" fill="#28b09d" />
          <defs>
            <linearGradient id="gb-body" x1="7" y1="20" x2="37" y2="39" gradientUnits="userSpaceOnUse">
              <stop stop-color="#8b7af0" />
              <stop offset="1" stop-color="#36bca9" />
            </linearGradient>
            <linearGradient id="gb-lid" x1="5" y1="13" x2="39" y2="21" gradientUnits="userSpaceOnUse">
              <stop stop-color="#7663e0" />
              <stop offset="1" stop-color="#2ca898" />
            </linearGradient>
          </defs>
        </svg>
        <svg v-else viewBox="0 0 44 44" fill="none">
          <rect x="7" y="21" width="30" height="18" rx="4.5" fill="url(#gb-open)" />
          <rect x="20" y="21" width="4" height="18" fill="#ffffff" fill-opacity=".86" />
          <path d="M16 14 L20.5 18.5 L29 10" stroke="#24a896" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round" />
          <defs>
            <linearGradient id="gb-open" x1="7" y1="21" x2="37" y2="39" gradientUnits="userSpaceOnUse">
              <stop stop-color="#a89cf6" />
              <stop offset="1" stop-color="#6fd3c4" />
            </linearGradient>
          </defs>
        </svg>
      </span>
      <span class="gift-copy">
        <strong v-if="claimed">{{ t('annualReport.gift.claimedTitle', { amount: withCreditUnit(claimedAmount.toFixed(2)) }) }}</strong>
        <strong v-else-if="soldOut">{{ t('annualReport.gift.soldOutTitle') }}</strong>
        <strong v-else>{{ submitting ? t('annualReport.gift.opening') : t('annualReport.gift.readyTitle', { year: report.year }) }}</strong>
        <span v-if="claimed">{{ doubled ? t('annualReport.gift.claimedDoubleSub') : t('annualReport.gift.claimedSub') }}</span>
        <span v-else-if="soldOut">{{ t('annualReport.gift.soldOutSub') }}</span>
        <span v-else>{{ t('annualReport.gift.readySub') }}</span>
      </span>
    </button>
    <p v-if="errorMsg" class="gift-err" role="alert">{{ errorMsg }}</p>

    <Teleport to="#an-modals">
      <Transition name="an-modal">
        <div v-if="modalOpen" class="an-modal" @click.self="modalOpen = false">
          <div class="an-paper gift-dialog" role="dialog" aria-modal="true" :aria-label="t('annualReport.gift.dialogTitle')">
            <AnnualConfetti v-if="burst" :burst="burst" />
            <button type="button" class="an-close" :aria-label="t('annualReport.common.close')" @click="modalOpen = false"><Icon name="x" size="md" /></button>
            <span class="gift-badge">{{ doubled ? t('annualReport.gift.doubledBadge') : t('annualReport.gift.normalBadge', { year: report.year }) }}</span>
            <h3 class="an-serif">{{ t('annualReport.gift.dialogTitle') }}</h3>
            <p class="gift-amount an-figure">+{{ withCreditUnit(claimedAmount.toFixed(2)) }}</p>
            <p class="gift-desc">
              {{ balanceAfter !== null
                ? t('annualReport.gift.creditedBalance', { balance: withCreditUnit(balanceAfter.toFixed(2)) })
                : t('annualReport.gift.creditedSimple') }}
            </p>
            <p class="gift-thanks an-serif">{{ t('annualReport.persona.back.thanks') }}</p>
            <button type="button" class="gift-ok" @click="modalOpen = false">{{ t('annualReport.gift.accept') }}</button>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { claimAnnualReportEasterEgg } from '@/api/annualReport'
import Icon from '@/components/icons/Icon.vue'
import { markAnnualReportEggClaimed } from '@/composables/useAnnualReportMeta'
import { useAuthStore } from '@/stores/auth'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { withCreditUnit } from '@/utils/credits'
import AnnualConfetti from './AnnualConfetti.vue'
import { useAnnual } from './context'

const { t } = useI18n()
const annual = useAnnual()
const auth = useAuthStore()

const report = computed(() => annual.report.value!)
const egg = computed(() => report.value.easter_egg)
const claimed = computed(() => egg.value.claimed)
const soldOut = computed(() => !claimed.value && egg.value.sold_out)
const canClaim = computed(() => !claimed.value && !soldOut.value && egg.value.eligible)
const claimedAmount = computed(() => egg.value.claimed_amount)
const doubled = computed(() => egg.value.claimed_doubled)

const submitting = ref(false)
const errorMsg = ref('')
const modalOpen = ref(false)
const burst = ref(0)
const balanceAfter = ref<number | null>(null)

async function onTap() {
  if (claimed.value) {
    modalOpen.value = true
    return
  }
  if (!canClaim.value || submitting.value) return
  submitting.value = true
  errorMsg.value = ''
  annual.audio.playKeycapClick()
  try {
    const res = await claimAnnualReportEasterEgg(report.value.year, [])
    if (res.sold_out) {
      report.value.easter_egg.sold_out = true
      return
    }
    if (res.claimed) {
      report.value.easter_egg.claimed = true
      report.value.easter_egg.claimed_amount = res.reward_amount
      report.value.easter_egg.claimed_doubled = res.doubled
      balanceAfter.value = res.balance
      markAnnualReportEggClaimed(report.value.year)
      void auth.refreshUser()
      annual.audio.playSuccessFanfare()
      burst.value += 1
      modalOpen.value = true
    }
  } catch (cause) {
    errorMsg.value = extractI18nErrorMessage(cause, t, 'annualReport.errors', t('annualReport.common.failed'))
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.gift-wrap { display: grid; gap: 6px; padding-top: 10px; border-top: 1px dashed var(--an-line); }
.gift-btn {
  position: relative;
  display: flex;
  width: 100%;
  align-items: center;
  gap: 12px;
  border-radius: 14px;
  padding: 10px 14px;
  text-align: left;
  border: 1px solid rgb(124 106 230 / 28%);
  background-image: linear-gradient(125deg, rgb(244 240 255 / 92%), rgb(230 250 245 / 92%));
  box-shadow: 0 8px 20px -12px rgb(92 80 198 / 42%);
  transition: transform 200ms var(--an-ease), box-shadow 200ms, filter 200ms;
  overflow: hidden;
}
.gift-btn[data-ready]::after {
  content: '';
  position: absolute;
  inset: 0;
  background-image: linear-gradient(110deg, transparent 20%, rgb(255 255 255 / 62%) 50%, transparent 80%);
  transform: translateX(-120%);
  animation: gift-sheen 2.8s ease-in-out infinite;
  pointer-events: none;
}
@keyframes gift-sheen {
  0%, 40% { transform: translateX(-120%); }
  85%, 100% { transform: translateX(130%); }
}
.gift-btn[data-ready]:hover { transform: translateY(-2px); box-shadow: 0 12px 26px -12px rgb(76 68 188 / 52%); }
.gift-btn[data-ready]:hover .gift-lid { transform: translateY(-2px) rotate(-3deg); }
.gift-btn[data-opened] { border-color: rgb(36 168 150 / 32%); background-image: linear-gradient(125deg, rgb(234 250 246 / 90%), rgb(245 244 255 / 90%)); box-shadow: none; }
.gift-btn[data-soldout] { opacity: .68; cursor: not-allowed; box-shadow: none; }

.gift-icon { display: grid; height: 42px; width: 42px; flex: none; place-items: center; }
.gift-icon svg { height: 42px; width: 42px; }
.gift-btn[data-ready] .gift-icon { animation: gift-wiggle 2.2s ease-in-out infinite; }
.gift-lid { transform-origin: 22px 18px; transition: transform 220ms var(--an-ease); }
.gift-spark { animation: gift-twinkle 1.8s ease-in-out infinite alternate; }
.gift-spark.s2 { animation-delay: .6s; }
@keyframes gift-wiggle {
  0%, 62%, 100% { transform: rotate(0) scale(1); }
  70% { transform: rotate(-7deg) scale(1.06); }
  78% { transform: rotate(7deg) scale(1.06); }
  86% { transform: rotate(-4deg) scale(1.03); }
  93% { transform: rotate(3deg) scale(1.02); }
}
@keyframes gift-twinkle { from { opacity: .35; transform: scale(.8); } to { opacity: 1; transform: scale(1.15); } }

.gift-copy { display: grid; gap: 2px; min-width: 0; }
.gift-copy strong { font-size: 14px; font-weight: 700; color: #362e7a; }
.gift-btn[data-opened] .gift-copy strong { color: #167c70; }
.gift-copy span { font-size: 12px; color: var(--an-ink-soft); }
.gift-err { font-size: 12px; color: #b9384a; }

.gift-dialog { position: relative; display: grid; width: min(420px, 100%); justify-items: center; gap: 14px; padding: 34px 30px 28px; text-align: center; overflow: hidden; }
.gift-badge { border-radius: 999px; padding: 4px 14px; font-size: 12.5px; font-weight: 700; color: #5242b8; background-color: rgb(124 106 230 / 12%); }
.gift-dialog h3 { font-size: 24px; font-weight: 700; color: var(--an-ink); }
.gift-amount { font-size: 54px; background-image: linear-gradient(125deg, #6b59d6, #22a896); background-clip: text; -webkit-background-clip: text; color: transparent; margin: 4px 0; }
.gift-desc { font-size: 14px; color: var(--an-ink-soft); }
.gift-thanks { font-size: 15px; color: #473da8; margin-top: 2px; }
.gift-ok { margin-top: 8px; min-height: 44px; min-width: 148px; border-radius: 999px; padding: 0 26px; font-size: 15px; font-weight: 600; color: #ffffff; background-image: linear-gradient(120deg, #7c6ae6, #32b5a4); box-shadow: 0 10px 24px -10px rgb(86 76 196 / 52%); transition: transform 180ms, filter 180ms; }
.gift-ok:hover { transform: translateY(-1px); filter: brightness(1.06); }

@media (prefers-reduced-motion: reduce) {
  .gift-btn[data-ready]::after, .gift-btn[data-ready] .gift-icon, .gift-spark { animation: none; }
}
</style>

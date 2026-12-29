<template>
  <section class="an-chapter">
    <div class="an-wrap quiz">
      <div class="quiz-head">
        <span class="quiz-spark an-rise" :data-mood="mood" aria-hidden="true">
          <svg viewBox="0 0 40 40" fill="none">
            <path d="M20 3 C21.8 14 26 18.2 37 20 C26 21.8 21.8 26 20 37 C18.2 26 14 21.8 3 20 C14 18.2 18.2 14 20 3Z" fill="url(#quizSparkGrad)" />
            <defs><linearGradient id="quizSparkGrad" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#8b7af0" /><stop offset="100%" stop-color="#2bb8a4" /></linearGradient></defs>
          </svg>
          <AnnualConfetti v-if="mood === 'right'" />
        </span>
        <h2 class="an-title an-rise" :style="{ '--i': 1 }">{{ t(`annualReport.quiz.question.${quiz.kind}`) }}</h2>
        <p class="an-lead an-rise" :style="{ '--i': 2 }">{{ t('annualReport.quiz.lead') }}</p>
      </div>
      <div class="quiz-tiles">
        <button
          v-for="(option, index) in quiz.options"
          :key="option"
          type="button"
          class="an-paper quiz-tile an-rise"
          :style="{ '--i': index + 3 }"
          :data-state="stateOf(index)"
          :disabled="picked !== null"
          @click="pick(index)"
        >
          <span class="quiz-no an-serif" aria-hidden="true">{{ ['A', 'B', 'C'][index] }}</span>
          <strong class="an-serif">{{ optionText(option) }}</strong>
          <span v-if="picked !== null && index === quiz.answer_index" class="quiz-stamp an-serif">{{ t('annualReport.quiz.answer') }}</span>
        </button>
      </div>
      <div class="quiz-foot" aria-live="polite">
        <p v-if="picked !== null" class="quiz-reveal an-serif an-rise">{{ t(`annualReport.quiz.${mood}`) }}{{ t(`annualReport.quiz.fact.${quiz.kind}`, { value: optionText(quiz.fact_value) }) }}</p>
        <button v-else type="button" class="quiz-skip an-rise" :style="{ '--i': 6 }" @click="annual.next()">{{ t('annualReport.quiz.skip') }}</button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AnnualConfetti from '../AnnualConfetti.vue'
import { useAnnual } from '../context'
import { hourRange, monthName } from '../format'

const { t } = useI18n()
const annual = useAnnual()
const quiz = computed(() => annual.data.value.quiz)
const picked = ref<number | null>(null)
const mood = computed(() => (picked.value === null ? 'idle' : picked.value === quiz.value.answer_index ? 'right' : 'wrong'))

function optionText(raw: string): string {
  const number = Number.parseInt(raw, 10)
  if (quiz.value.kind === 'peak_hour') return hourRange(number)
  if (quiz.value.kind === 'busiest_month') return monthName(number)
  return raw
}
function stateOf(index: number) {
  if (picked.value === null) return undefined
  return index === quiz.value.answer_index ? 'answer' : index === picked.value ? 'missed' : 'rest'
}
function pick(index: number) {
  picked.value = index
  if (index === quiz.value.answer_index) annual.audio.playSuccessFanfare()
  else annual.audio.playPaperFlip()
}
</script>

<style scoped>
.quiz { max-width: 980px; text-align: center; gap: 34px; }
.quiz-head { display: grid; justify-items: center; gap: 12px; }
.quiz-spark { position: relative; display: grid; height: 46px; width: 46px; place-items: center; }
.quiz-spark svg { height: 38px; width: 38px; filter: drop-shadow(0 6px 14px rgb(124 106 230 / 34%)); transition: transform 420ms var(--an-ease); }
.quiz-spark[data-mood='right'] svg { transform: scale(1.22) rotate(45deg); }
.quiz-tiles { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 22px; }
.quiz-tile { display: grid; min-height: 196px; place-content: center; justify-items: center; gap: 14px; padding: 24px 20px; transition: transform 340ms var(--an-ease), opacity 340ms, box-shadow 340ms, border-color 340ms; }
.quiz-tile:not(:disabled):hover { transform: translateY(-7px); border-color: rgb(124 106 230 / 48%); box-shadow: 0 22px 44px -20px rgb(92 80 184 / 36%); }
.quiz-tile strong { font-size: clamp(19px, 2.1vw, 26px); line-height: 1.3; overflow-wrap: anywhere; color: var(--an-ink); }
.quiz-no { font-size: 15px; font-weight: 700; color: var(--an-accent); }
.quiz-tile[data-state='answer'] {
  transform: translateY(-7px);
  background-image: linear-gradient(150deg, rgb(242 238 255 / 96%), rgb(224 248 243 / 94%));
  box-shadow: 0 0 0 2px #5c4bc4, 0 24px 48px -20px rgb(80 72 178 / 38%);
}
.quiz-tile[data-state='missed'] { opacity: .82; }
.quiz-tile[data-state='rest'] { opacity: .55; }
.quiz-stamp { position: absolute; right: 14px; top: 14px; border: 1.5px solid #24a896; border-radius: 999px; padding: 2px 10px; font-size: 12.5px; font-weight: 700; color: #167a6e; background-color: rgb(218 248 241 / 92%); animation: quiz-stamp 400ms var(--an-ease) both; }
@keyframes quiz-stamp { from { opacity: 0; transform: scale(1.4); } to { opacity: 1; transform: none; } }
.quiz-foot { min-height: 48px; }
.quiz-reveal { font-size: clamp(17px, 1.5vw, 21px); font-weight: 600; color: var(--an-ink); text-shadow: var(--an-shade); }
.quiz-skip { font-size: 14px; color: var(--an-fg-soft); text-decoration: underline; text-underline-offset: 4px; opacity: .84; }
.quiz-skip:hover { opacity: 1; }
@media (max-width: 767px) { .quiz { gap: 22px; } .quiz-tiles { grid-template-columns: minmax(0, 1fr); gap: 14px; } .quiz-tile { min-height: 92px; padding: 18px; } }
</style>

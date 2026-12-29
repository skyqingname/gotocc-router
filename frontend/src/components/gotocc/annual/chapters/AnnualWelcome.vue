<template>
  <section class="an-chapter">
    <div class="an-wrap welcome">
      <div class="welcome-head">
        <h2 class="an-title an-rise">{{ t('annualReport.welcome.title', { year: report.year }) }}</h2>
        <p class="an-lead an-rise" :style="{ '--i': 1 }">{{ t('annualReport.welcome.lead') }}</p>
      </div>
      <div class="an-paper welcome-pulse an-rise" :style="{ '--i': 2 }">
        <p class="pulse-head an-serif">{{ t('annualReport.welcome.pulse', { site: report.site_name }) }}</p>
        <dl>
          <div><dt>{{ t('annualReport.welcome.tokens') }}</dt><dd class="an-figure"><AnnualCount :value="pulse.total_tokens" /></dd></div>
          <div><dt>{{ t('annualReport.welcome.requests') }}</dt><dd class="an-figure"><AnnualCount :value="pulse.total_requests" /></dd></div>
          <div><dt>{{ t('annualReport.welcome.models') }}</dt><dd class="an-figure">{{ pulse.active_models }}</dd></div>
        </dl>
        <div v-if="pulse.top_model_names.length" class="pulse-models">
          <span class="an-label">{{ t('annualReport.welcome.topModels') }}</span>
          <span v-for="model in pulse.top_model_names" :key="model" class="an-tag">{{ model }}</span>
        </div>
      </div>
      <div class="welcome-actions an-rise" :style="{ '--i': 3 }">
        <AnnualKeycap data-tint="violet" @click="router.push('/keys')"><b>{{ t('annualReport.welcome.start') }}</b></AnnualKeycap>
        <AnnualKeycap @click="router.push('/model-plaza')"><b>{{ t('annualReport.welcome.plaza') }}</b></AnnualKeycap>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import AnnualCount from '../AnnualCount.vue'
import AnnualKeycap from '../AnnualKeycap.vue'
import { useAnnual } from '../context'

const { t } = useI18n()
const router = useRouter()
const annual = useAnnual()
const report = computed(() => annual.report.value!)
const pulse = computed(() => report.value.site_pulse)
</script>

<style scoped>
.welcome { max-width: 780px; gap: 28px; }
.welcome-head { display: grid; gap: 14px; }
.welcome-pulse { display: grid; gap: 20px; padding: 28px 32px; }
.pulse-head { font-size: 19px; font-weight: 700; color: var(--an-ink); }
.welcome-pulse dl { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 18px; }
.welcome-pulse dt { font-size: 13px; color: var(--an-ink-soft); }
.welcome-pulse dd {
  margin-top: 8px; font-size: clamp(28px, 3.6vw, 44px);
  background-image: linear-gradient(125deg, #6856d6, #24a896);
  background-clip: text; -webkit-background-clip: text; color: transparent;
}
.pulse-models { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; border-top: 1px dashed var(--an-line); padding-top: 16px; }
.welcome-actions { display: flex; flex-wrap: wrap; gap: 14px; }
@media (max-width: 767px) { .welcome-pulse { padding: 22px; } .welcome-pulse dl { grid-template-columns: minmax(0, 1fr); } }
</style>

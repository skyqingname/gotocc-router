<template>
  <BaseDialog :show="show" :title="t('keyRoute.title')" width="narrow" :close-on-escape="!probing" :show-close-button="!probing" @close="emit('close')">
    <div class="rc" data-test="route-check">
      <div class="rc-head" aria-live="polite">
        <h4 :key="headline" class="rc-headline gc-reveal">{{ headline }}</h4>
        <p :key="lead" class="rc-lead gc-reveal">{{ lead }}</p>
      </div>

      <ul class="rc-lanes">
        <li v-for="lane in lanes" :key="lane.url" class="rc-lane" :data-state="lane.state" :data-chosen="lane.chosen || undefined">
          <div class="rc-lane-top">
            <span class="rc-name">{{ lane.name }}<span v-if="lane.chosen" class="rc-tag">{{ t('keyRoute.chosen') }}</span></span>
            <span class="rc-ms">{{ lane.label }}</span>
          </div>
          <span class="rc-track"><i :style="lane.width === null ? undefined : { width: `${lane.width}%` }"></i></span>
        </li>
      </ul>
    </div>

    <template #footer>
      <div class="rc-foot">
        <button v-if="settled && alternative" type="button" class="rc-switch" data-test="route-switch" @click="useAlternative">{{ t('keyRoute.useOther', { name: nameOf(alternative) }) }}</button>
        <button v-if="settled && failed" type="button" class="btn btn-secondary" @click="run">{{ t('keyRoute.retry') }}</button>
        <button type="button" ref="confirmButton" class="btn btn-primary" data-test="route-confirm" :disabled="!settled" @click="emit('confirm')">{{ settled ? confirmText : t('keyRoute.testing') }}</button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useApiEndpoint, type ApiEndpointOption, type EndpointChoice } from '@/composables/useApiEndpoint'
import type { PublicSettings } from '@/types'
import keyConsole from '../../../../key-console.json'

// 选线路：打开就测，测完直接替用户选好并说清为什么，用户只需要点一个按钮。
// 首次进密钥页自动打开；之后从页面上的「重新测速」打开。
const props = defineProps<{ show: boolean; settings: PublicSettings | null; hasKeys: boolean }>()
const emit = defineEmits<{ close: []; confirm: [] }>()
const { t } = useI18n()
const { endpoints, current, select, probes, probing, probeAll } = useApiEndpoint(toRef(props, 'settings'))
const { min_visible_ms: minVisible } = keyConsole.endpoint_probe

const settled = ref(false)
const confirmButton = ref<HTMLButtonElement | null>(null)
const best = ref<EndpointChoice | null>(null)
const failed = computed(() => best.value === null)

const nameOf = (endpoint: ApiEndpointOption) => endpoint.primary ? t('keyConsole.endpoint.primary') : endpoint.name
const msOf = (endpoint: ApiEndpointOption) => {
  const probe = probes[endpoint.url]
  return probe?.state === 'ok' ? probe.ms : null
}

async function run() {
  settled.value = false
  const [result] = await Promise.all([probeAll(), new Promise(resolve => setTimeout(resolve, minVisible))])
  best.value = result
  settled.value = true
  await nextTick()
  confirmButton.value?.focus({ preventScroll: true })
}

// 另一条也通的线路里最快的，留给想自己换的人。
const alternative = computed(() => endpoints.value
  .filter(endpoint => endpoint.url !== current.value.url && msOf(endpoint) !== null)
  .sort((a, b) => msOf(a)! - msOf(b)!)[0] ?? null)

function useAlternative() {
  select(alternative.value!.url)
  emit('confirm')
}

const headline = computed(() => {
  if (!settled.value) return t('keyRoute.headline.testing')
  return failed.value ? t('keyRoute.headline.failed') : t('keyRoute.headline.chosen', { name: nameOf(best.value!.endpoint) })
})
const lead = computed(() => {
  if (!settled.value) return t('keyRoute.lead.testing')
  if (failed.value) return t('keyRoute.lead.failed')
  const other = alternative.value
  if (!other) return t('keyRoute.lead.only')
  const saved = msOf(other)! - best.value!.ms
  return saved > keyConsole.endpoint_probe.prefer_primary_within_ms ? t('keyRoute.lead.faster', { name: nameOf(other), ms: saved }) : t('keyRoute.lead.similar')
})
const confirmText = computed(() => t(props.hasKeys ? 'keyRoute.done' : 'keyRoute.next'))

const lanes = computed(() => {
  const slowest = Math.max(1, ...endpoints.value.map(endpoint => msOf(endpoint) ?? 0))
  return endpoints.value.map(endpoint => {
    const ms = settled.value ? msOf(endpoint) : null
    return {
      url: endpoint.url,
      name: nameOf(endpoint),
      chosen: settled.value && !failed.value && endpoint.url === best.value!.endpoint.url,
      state: settled.value ? (ms === null ? 'failed' : 'ok') : 'probing',
      label: !settled.value ? '' : ms === null ? t('keyRoute.unreachable') : `${ms} ms`,
      // 条越短越快；测速中由动画接管。
      width: settled.value ? (ms === null ? 100 : Math.max(6, (ms / slowest) * 100)) : null,
    }
  })
})

watch(() => props.show, open => { if (open) void run() }, { immediate: true })
</script>

<style scoped>
.rc { display: flex; flex-direction: column; gap: 20px; }
.rc-headline { font-size: 18px; font-weight: 700; letter-spacing: -.01em; color: var(--surface-text); }
.rc-lead { margin-top: 5px; font-size: 14px; line-height: 1.65; color: var(--surface-muted); }
.rc-lanes { display: flex; flex-direction: column; gap: 10px; }
.rc-lane { border-radius: var(--surface-radius-card); padding: 13px 15px 15px; background: var(--surface-soft); box-shadow: inset 0 0 0 1px var(--surface-edge); transition: box-shadow var(--motion-hover) var(--motion-ease); }
.rc-lane[data-chosen] { box-shadow: inset 0 0 0 2px rgb(var(--console-accent-500)); }
.rc-lane-top { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.rc-name { display: inline-flex; align-items: center; gap: 8px; font-size: 14px; font-weight: 650; color: var(--surface-text); }
.rc-tag { border-radius: var(--surface-radius-tag); padding: 1px 7px; font-size: 11px; font-weight: 650; color: #ffffff; --console-tag: rgb(var(--console-accent-600)); background: var(--console-tag); }
.rc-ms { font-size: 14px; font-weight: 700; font-variant-numeric: tabular-nums; color: var(--surface-muted); }
.rc-lane[data-chosen] .rc-ms { color: #047857; }
.rc-lane[data-state='failed'] .rc-ms { color: #b91c1c; }
.dark .rc-lane[data-chosen] .rc-ms { color: #34d399; }
.dark .rc-lane[data-state='failed'] .rc-ms { color: #f87171; }
.rc-track { position: relative; display: block; height: 6px; margin-top: 11px; overflow: hidden; border-radius: 9999px; background: color-mix(in srgb, var(--surface-muted) 14%, transparent); }
.rc-track > i { --console-bar: rgb(var(--console-accent-500)); display: block; height: 100%; border-radius: inherit; background: var(--console-bar); transition: width 700ms var(--motion-ease-fluid); }
.rc-lane:not([data-chosen])[data-state='ok'] .rc-track > i { --console-bar: color-mix(in srgb, var(--surface-muted) 55%, transparent); }
.rc-lane[data-state='failed'] .rc-track > i { --console-bar: rgb(220 38 38 / 30%); }
.rc-lane[data-state='probing'] .rc-track > i { width: 34%; animation: rc-run 1.1s ease-in-out infinite alternate; }
.rc-lane[data-state='probing']:nth-child(2) .rc-track > i { animation-duration: .85s; }
@keyframes rc-run { from { transform: translateX(-20%); } to { transform: translateX(215%); } }
.rc-foot { display: flex; align-items: center; justify-content: flex-end; gap: 14px; }
.rc-switch { margin-right: auto; font-size: 13px; color: var(--surface-muted); text-decoration: underline; text-underline-offset: 3px; }
.rc-switch:hover { color: var(--surface-text); }
@media (prefers-reduced-motion: reduce) { .rc-lane[data-state='probing'] .rc-track > i { animation: none; } }
</style>

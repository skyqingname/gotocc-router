<template>
  <section class="es" data-tour="keys-endpoint" :aria-label="t('keyConsole.endpoint.title')">
    <span class="es-label">{{ t('keyRoute.strip.label') }}</span>
    <button type="button" class="es-url" :data-tip="t('keyRoute.strip.tip')" data-test="endpoint-copy" @click="copyToClipboard(rootUrl, t('keyConsole.copied'))">
      <code :key="rootUrl" class="gc-reveal">{{ rootUrl }}</code><Icon name="copy" size="sm" />
    </button>
    <button v-if="endpoints.length > 1" type="button" class="es-route" data-test="endpoint-probe" @click="emit('check')">
      <Icon name="bolt" size="sm" />
      <span>{{ routeText }}</span>
      <span class="es-again">{{ t('keyRoute.strip.again') }}</span>
    </button>
  </section>
</template>

<script setup lang="ts">
import { computed, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useApiEndpoint } from '@/composables/useApiEndpoint'
import { useClipboard } from '@/composables/useClipboard'
import type { PublicSettings } from '@/types'

// 接入地址一行：地址点一下就复制，右边写明现在走哪条线路，想换就重新测一次。
const props = defineProps<{ settings: PublicSettings | null }>()
const emit = defineEmits<{ check: [] }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const { endpoints, current, rootUrl, probes } = useApiEndpoint(toRef(props, 'settings'))

const routeText = computed(() => {
  const name = current.value.primary ? t('keyConsole.endpoint.primary') : current.value.name
  const probe = probes[current.value.url]
  return probe?.state === 'ok' ? `${name} · ${probe.ms} ms` : name
})
</script>

<style scoped>
.es { display: flex; flex: 1; min-width: 0; flex-wrap: wrap; align-items: center; gap: 8px 12px; font-size: 13px; }
.es-label { color: var(--surface-muted); font-weight: 500; }
.es-url { display: inline-flex; min-width: 0; align-items: center; gap: 10px; min-height: var(--control-height); max-width: 100%; border-radius: var(--surface-radius-control); padding: 6px 12px; color: var(--surface-text); background: var(--surface-soft); box-shadow: inset 0 0 0 1px var(--surface-edge); transition: box-shadow var(--motion-hover) var(--motion-ease); }
.es-url:hover { box-shadow: inset 0 0 0 1px var(--field-hover-edge); }
.es-url code { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 14px; font-weight: 600; }
.es-url :deep(svg) { flex: none; color: var(--surface-muted); }
.es-route { display: inline-flex; align-items: center; gap: 6px; min-height: var(--control-height); border-radius: var(--surface-radius-control); padding: 5px 8px; text-align: left; overflow-wrap: anywhere; font-variant-numeric: tabular-nums; color: var(--surface-muted); transition: background-color var(--motion-hover) var(--motion-ease); }
.es-route:hover { background: var(--surface-hover); }
.es-route :deep(svg) { color: #10b981; }
.es-again { margin-left: 4px; color: theme('colors.primary.600'); }
.dark .es-again { color: theme('colors.primary.300'); }
@container keys (max-width: 40rem) {
  .es { flex-basis: 100%; gap: 6px 10px; }
  .es-url { flex: 1; justify-content: space-between; padding-inline: 10px; }
  .es-url code { font-size: 13px; overflow-wrap: anywhere; white-space: normal; text-align: left; }
  .es-route { flex-basis: 100%; min-height: 32px; padding-inline: 0; }
  .es-again { margin-left: auto; flex: none; }
}
@container keys (max-width: 22rem) {
  .es { column-gap: 6px; }
  .es-label, .es-url code { font-size: 12px; }
  .es-url { padding-inline: 6px; gap: 6px; }
}
</style>

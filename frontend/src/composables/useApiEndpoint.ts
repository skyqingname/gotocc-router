import { computed, reactive, ref, type Ref } from 'vue'
import type { PublicSettings } from '@/types'
import { gatewayRoot } from '@/utils/ccswitchImport'
import keyConsole from '../../../key-console.json'

// The request entry a user copies into clients. Latency depends on the user's own
// network, so the choice lives in this browser and is shared by every view that
// shows or copies a Base URL.

export interface ApiEndpointOption {
  url: string
  name: string
  description: string
  probeUrl: string
  primary: boolean
}

export type EndpointProbe =
  | { state: 'probing' }
  | { state: 'ok'; ms: number }
  | { state: 'failed' }

export interface EndpointChoice {
  endpoint: ApiEndpointOption
  ms: number
}

const probeConfig = keyConsole.endpoint_probe
const selectedUrl = ref(localStorage.getItem(probeConfig.storage_key) ?? '')
const probes = reactive<Record<string, EndpointProbe>>({})
const probing = ref(false)

/** 取几次往返的中位数，偶尔一次抖动不会左右结论。 */
async function timeProbe(url: string): Promise<number> {
  const request = () => fetch(url, { mode: 'no-cors', cache: 'no-store', credentials: 'omit', signal: AbortSignal.timeout(probeConfig.timeout_ms) })
  // The first request pays DNS, TCP and TLS setup; the later ones measure the round trip.
  await request()
  const samples: number[] = []
  for (let index = 0; index < probeConfig.samples; index++) {
    const started = performance.now()
    await request()
    samples.push(performance.now() - started)
  }
  return Math.round(samples.sort((a, b) => a - b)[Math.floor(samples.length / 2)]!)
}

export function useApiEndpoint(settings: Ref<PublicSettings | null>) {
  const endpoints = computed<ApiEndpointOption[]>(() => {
    const primaryUrl = settings.value?.api_base_url || window.location.origin
    const primary: ApiEndpointOption = {
      url: primaryUrl,
      name: '',
      description: '',
      probeUrl: new URL(probeConfig.primary_probe_path, primaryUrl).toString(),
      primary: true
    }
    return [
      primary,
      ...(settings.value?.custom_endpoints ?? []).map(endpoint => ({
        url: endpoint.endpoint,
        name: endpoint.name,
        description: endpoint.description,
        probeUrl: endpoint.endpoint,
        primary: false
      }))
    ]
  })

  const current = computed(() => endpoints.value.find(endpoint => endpoint.url === selectedUrl.value) ?? endpoints.value[0])
  const baseUrl = computed(() => current.value.url)
  /** 给人看和复制的地址：去掉末尾的 /v1，几条线路写法一致，各类客户端都从它拼起。 */
  const rootUrl = computed(() => gatewayRoot(baseUrl.value))

  function select(url: string) {
    selectedUrl.value = url
    localStorage.setItem(probeConfig.storage_key, url)
  }

  /** Probes every entry in parallel and selects the best one; returns it, or null when all fail. */
  async function probeAll(): Promise<EndpointChoice | null> {
    probing.value = true
    const list = endpoints.value
    for (const endpoint of list) probes[endpoint.url] = { state: 'probing' }
    const results = await Promise.allSettled(list.map(endpoint => timeProbe(endpoint.probeUrl)))
    const reachable: EndpointChoice[] = []
    for (const [index, result] of results.entries()) {
      const endpoint = list[index]!
      if (result.status === 'fulfilled') {
        probes[endpoint.url] = { state: 'ok', ms: result.value }
        reachable.push({ endpoint, ms: result.value })
      } else {
        probes[endpoint.url] = { state: 'failed' }
      }
    }
    probing.value = false
    if (reachable.length === 0) return null
    const fastest = reachable.reduce((best, item) => (item.ms < best.ms ? item : best))
    // 差距小到感觉不出来时留在主站，不为一点抖动来回换。
    const primary = reachable.find(item => item.endpoint.primary)
    const best = primary && primary.ms - fastest.ms <= probeConfig.prefer_primary_within_ms ? primary : fastest
    select(best.endpoint.url)
    return best
  }

  return { endpoints, current, baseUrl, rootUrl, select, probes, probing, probeAll }
}

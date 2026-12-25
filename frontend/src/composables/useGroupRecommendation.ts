import { computed, shallowRef, type Ref } from 'vue'
import { serviceStatusAPI, type GroupStatus } from '@/api/serviceStatus'
import type { Group } from '@/types'
import { getKeyGroupProvider, type KeyGroupProvider } from '@/utils/keyGroupProviders'

// 替用户挑分组：同一家模型里先排除专门生图的，有生效订阅的优先（不花余额），然后是当前状态正常的、用的人最多的；
// 都没有数据时按管理员排好的顺序。依据来自服务状态接口，只有名次，没有人数。

const HEALTH_ORDER = { normal: 0, degraded: 1, outage: 2 } as const

export function useGroupRecommendation(groups: Ref<Group[]>) {
  const statuses = shallowRef(new Map<number, GroupStatus>())
  const loaded = shallowRef(false)

  async function load() {
    try {
      const snapshot = await serviceStatusAPI.getSnapshot()
      statuses.value = new Map(snapshot.groups.map(group => [group.id, group]))
    } catch (error) {
      console.error('Failed to load group status:', error)
    } finally {
      loaded.value = true
    }
  }

  const rank = (group: Group) => statuses.value.get(group.id)?.popular_rank || Number.MAX_SAFE_INTEGER
  const health = (group: Group) => HEALTH_ORDER[statuses.value.get(group.id)?.status ?? 'normal']
  // 按张计费的是专门生图的分组，写代码、聊天用不了，排到最后。
  const better = (a: Group, b: Group) =>
    Number(a.image_count_billing) - Number(b.image_count_billing) ||
    Number(b.subscription_type === 'subscription') - Number(a.subscription_type === 'subscription') || health(a) - health(b) || rank(a) - rank(b)

  function recommend(provider: KeyGroupProvider): Group | null {
    return groups.value.filter(group => getKeyGroupProvider(group.platform) === provider).sort(better)[0] ?? null
  }

  /** 全站用的人最多的那一家，新建时默认选中。 */
  const topProvider = computed<KeyGroupProvider | null>(() => {
    const top = [...groups.value].sort((a, b) => rank(a) - rank(b))[0]
    return top ? getKeyGroupProvider(top.platform) : null
  })

  const statusOf = (id: number) => statuses.value.get(id)?.status ?? null
  const popular = (id: number) => (statuses.value.get(id)?.popular_rank ?? 0) > 0

  return { load, loaded, recommend, topProvider, statusOf, popular }
}

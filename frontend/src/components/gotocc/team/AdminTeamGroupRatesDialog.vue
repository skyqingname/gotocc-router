<template>
  <BaseDialog :show="team !== null" :title="team ? t('team.groupRates.title', { name: team.name }) : ''" width="wide" @close="close">
    <div v-if="team" class="space-y-4">
      <p class="text-sm leading-6 surface-muted">{{ t('team.groupRates.hint') }}</p>
      <div v-if="loading" class="flex justify-center py-12"><LoadingSpinner /></div>
      <form v-else id="admin-team-group-rates" class="divide-y divide-gray-100 overflow-hidden rounded-md border border-gray-200 dark:divide-dark-700 dark:border-dark-700" @submit.prevent="save">
        <div v-for="group in groups" :key="group.id" class="flex items-center gap-4 px-4 py-3">
          <div class="min-w-0 flex-1">
            <p class="truncate font-medium text-gray-900 dark:text-white">{{ group.name }}</p>
            <p class="mt-0.5 flex items-center gap-1.5 text-xs surface-muted">
              <PlatformIcon :platform="group.platform" size="xs" />
              <span>{{ group.platform }}</span>
              <span>·</span>
              <span>{{ t('team.groupRates.defaultRate', { rate: group.rate_multiplier }) }}</span>
            </p>
          </div>
          <label class="flex shrink-0 items-center gap-2 text-sm surface-muted">
            <span>{{ t('team.groupRates.teamRate') }}</span>
            <input
              v-model="drafts[group.id]"
              class="input w-24 text-right"
              type="number"
              min="0"
              step="any"
              :placeholder="String(group.rate_multiplier)"
              :disabled="saving"
            />
          </label>
        </div>
      </form>
      <p v-if="invalid" class="text-xs text-red-600 dark:text-red-400">{{ t('team.groupRates.invalid') }}</p>
    </div>
    <template #footer>
      <div class="flex justify-end gap-3">
        <button class="btn btn-secondary" :disabled="saving" @click="close">{{ t('common.cancel') }}</button>
        <button form="admin-team-group-rates" type="submit" class="btn btn-primary" :disabled="loading || saving || invalid">{{ t('common.save') }}</button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { adminAPI } from '@/api/admin'
import type { AdminTeam } from '@/api/admin/teams'
import type { Group } from '@/types'
import { useAppStore } from '@/stores/app'

// 团队专属分组倍率：团队密钥按这里的倍率计费，与所有者个人的专属倍率互不影响；留空即按分组默认倍率。
const props = defineProps<{ team: AdminTeam | null }>()
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const appStore = useAppStore()

const groups = ref<Group[]>([])
// 输入框的值：空字符串表示不设团队倍率。
const drafts = ref<Record<number, string | number>>({})
const saved = ref<Record<number, number>>({})
const loading = ref(false)
const saving = ref(false)

const parsed = computed(() => Object.fromEntries(groups.value.map((group) => {
  const raw = drafts.value[group.id]
  return [group.id, raw === '' || raw === undefined ? null : Number(raw)]
})) as Record<number, number | null>)
const invalid = computed(() => Object.values(parsed.value).some((rate) => rate !== null && !(rate > 0)))

watch(() => props.team, async (team) => {
  if (!team) return
  loading.value = true
  try {
    const [groupPage, rates] = await Promise.all([adminAPI.groups.list(1, 1000), adminAPI.teams.groupRates(team.id)])
    groups.value = groupPage.items.filter((group) => group.subscription_type === 'standard' && group.status === 'active')
    saved.value = rates
    drafts.value = Object.fromEntries(groups.value.map((group) => [group.id, rates[group.id] ?? '']))
  } catch (error: any) {
    appStore.showError(error?.message || t('common.error'))
  } finally {
    loading.value = false
  }
})

const close = () => emit('close')

// 只提交有变化的分组：新填或改过的写入，清空了原有倍率的提交 null。
const save = async () => {
  if (!props.team || invalid.value) return
  const changes: Record<number, number | null> = {}
  for (const [id, rate] of Object.entries(parsed.value)) {
    const groupID = Number(id)
    if (rate !== (saved.value[groupID] ?? null)) changes[groupID] = rate
  }
  saving.value = true
  try {
    await adminAPI.teams.updateGroupRates(props.team.id, changes)
    appStore.showSuccess(t('team.groupRates.saved'))
    close()
  } catch (error: any) {
    appStore.showError(error?.message || t('common.error'))
  } finally {
    saving.value = false
  }
}
</script>

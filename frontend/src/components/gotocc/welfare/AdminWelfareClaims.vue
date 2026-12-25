<template>
  <BaseDialog :show="pack !== null" :title="t('welfare.admin.claimList.title', { n: pack?.issue_no })" width="extra-wide" @close="emit('close')">
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <div v-else-if="!loaded" class="flex justify-center py-10"><LoadingSpinner /></div>
    <p v-else-if="!items.length" class="py-10 text-center text-sm surface-muted">{{ t('welfare.admin.claimList.empty') }}</p>
    <div v-else class="record-table-scroll overflow-x-auto">
      <table class="record-table w-full min-w-max text-left text-sm" data-test="admin-welfare-claims">
        <thead><tr class="surface-muted">
          <th class="px-4 py-2 font-medium">{{ t('welfare.admin.claimList.user') }}</th>
          <th class="px-4 py-2 font-medium">{{ t('welfare.admin.claimList.result') }}</th>
          <th class="px-4 py-2 font-medium">{{ t('welfare.admin.claimList.codes') }}</th>
          <th class="px-4 py-2 font-medium">{{ t('welfare.admin.claimList.time') }}</th>
        </tr></thead>
        <tbody>
          <tr v-for="item in items" :key="item.id">
            <td class="px-4 py-3">{{ item.user_email }}<span class="ml-2 text-xs surface-muted">#{{ item.user_id }}</span></td>
            <td class="px-4 py-3 gc-num">{{ formatPackAmount(item.total_amount) }}<span v-if="item.doubled" class="badge badge-warning ml-2">{{ t('welfare.admin.claimList.doubled') }}</span></td>
            <td class="px-4 py-3">
              <p v-for="code in item.codes" :key="code.code" class="flex items-center gap-2">
                <code class="text-xs">{{ code.code }}</code>
                <span class="badge" :class="code.used ? 'badge-success' : 'badge-gray'">{{ t(code.used ? 'welfare.admin.claimList.used' : 'welfare.admin.claimList.unused') }}</span>
              </p>
            </td>
            <td class="px-4 py-3 gc-num">{{ formatZonedShort(item.claimed_at, timezone) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <Pagination v-if="total > PAGE_SIZE" class="mt-4" embedded :page="page" :total="total" :page-size="PAGE_SIZE" :show-page-size-selector="false" @update:page="turn" />
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'
import { listWelfareClaims, type AdminWelfareClaim, type AdminWelfarePack } from '@/api/admin/welfare'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatPackAmount, formatZonedShort } from './welfareFormat'

// 某一期的领取明细：谁领的、有没有翻倍、码兑没兑。
const PAGE_SIZE = 20
const props = defineProps<{ pack: AdminWelfarePack | null; timezone: string }>()
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const items = ref<AdminWelfareClaim[]>([])
const total = ref(0)
const page = ref(1)
const loaded = ref(false)
const error = ref('')

async function load() {
  error.value = ''
  try {
    const result = await listWelfareClaims(props.pack!.id, page.value, PAGE_SIZE)
    items.value = result.items
    total.value = result.total
    loaded.value = true
  } catch (err) {
    error.value = extractApiErrorMessage(err, t('welfare.admin.loadFailed'))
  }
}

function turn(next: number) {
  page.value = next
  void load()
}

watch(() => props.pack, pack => {
  loaded.value = false
  if (pack) turn(1)
})
</script>

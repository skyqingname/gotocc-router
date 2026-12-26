<template>
  <div class="workspace-scroll wallet-scroll">
    <!-- Top underline tab bar + invoicing guide button -->
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--surface-edge)]">
      <div class="flex items-center gap-6" role="tablist" :aria-label="t('invoiceCenter.title')">
        <button
          v-for="item in tabs"
          :key="item.key"
          type="button"
          role="tab"
          :aria-selected="activeTab === item.key"
          class="-mb-px border-b-2 pb-3 text-sm font-medium transition-colors"
          :class="activeTab === item.key
            ? 'border-primary-600 text-gray-900 dark:border-primary-400 dark:text-white'
            : 'border-transparent surface-muted hover:text-gray-800 dark:hover:text-dark-100'"
          @click="activeTab = item.key"
        >
          {{ item.label }}
        </button>
      </div>

      <button
        type="button"
        class="mb-2 inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs font-medium surface-muted transition-colors hover:surface-hover hover:text-gray-900 dark:hover:text-white"
        @click="noticeOpen = true"
      >
        <Icon name="infoCircle" size="sm" />
        <span>{{ t('invoiceCenter.noticeButton') }}</span>
      </button>
    </div>

    <div v-if="configFailed" class="flex items-center gap-3 py-2 text-sm" role="alert">
      <span>{{ t('invoiceCenter.configFailed') }}</span>
      <button type="button" class="btn btn-secondary btn-sm" @click="loadConfig">{{ t('common.retry') }}</button>
    </div>

    <!-- Active section -->
    <InvoiceOrdersTab
      v-if="activeTab === 'orders'"
      :min-amount="minAmount"
      :max-orders="config?.max_orders_per_request ?? 0"
      :titles="titles"
      :default-email="userEmail"
      :refresh-tick="ordersRefreshTick"
      @submitted="handleInvoiceSubmitted"
    />
    <InvoiceRecordsTab
      v-else-if="activeTab === 'records'"
      :refresh-tick="recordsRefreshTick"
      @cancelled="ordersRefreshTick += 1"
    />
    <InvoiceTitlesTab
      v-else
      :titles="titles"
      :loading="titlesLoading"
      :max-titles="maxTitles"
      :default-email="userEmail"
      @refresh="loadTitles"
    />

    <InvoiceNoticeDialog
      :show="noticeOpen"
      :notice="resolvedNotice"
      :min-amount="minAmount"
      @close="noticeOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { invoiceAPI, type InvoiceConfig, type InvoiceRequest, type InvoiceTitle } from '@/api/invoices'
import { useUserView } from '@/composables/useUserView'
import InvoiceNoticeDialog from '@/components/gotocc/invoices/InvoiceNoticeDialog.vue'
import InvoiceOrdersTab from '@/components/gotocc/invoices/InvoiceOrdersTab.vue'
import InvoiceRecordsTab from '@/components/gotocc/invoices/InvoiceRecordsTab.vue'
import InvoiceTitlesTab from '@/components/gotocc/invoices/InvoiceTitlesTab.vue'

type SectionTab = 'orders' | 'records' | 'titles'

const { t, locale } = useI18n()
const view = useUserView()

const activeTab = ref<SectionTab>('orders')
const noticeOpen = ref(false)
const config = ref<InvoiceConfig | null>(null)
const configFailed = ref(false)
const titles = ref<InvoiceTitle[]>([])
const titlesLoading = ref(false)
const ordersRefreshTick = ref(0)
const recordsRefreshTick = ref(0)

const tabs = computed(() => [
  { key: 'orders' as const, label: t('invoiceCenter.tabs.orders') },
  { key: 'records' as const, label: t('invoiceCenter.tabs.records') },
  { key: 'titles' as const, label: t('invoiceCenter.tabs.titles') },
])

const minAmount = computed(() => config.value?.min_amount ?? 100)
const maxTitles = computed(() => config.value?.max_titles_per_user ?? 20)
const userEmail = computed(() => view.user?.email || '')

const resolvedNotice = computed(() => {
  if (!config.value) return ''
  const custom = config.value.notice?.trim() || ''
  if (locale.value.startsWith('en') && (!custom || custom === config.value.default_notice)) {
    return config.value.default_notice_en || custom
  }
  return custom || config.value.default_notice
})

async function loadConfig() {
  configFailed.value = false
  try {
    config.value = await invoiceAPI.getConfig()
  } catch {
    configFailed.value = true
  }
}

async function loadTitles() {
  titlesLoading.value = true
  try {
    titles.value = await invoiceAPI.listTitles()
  } catch {
    titles.value = []
  } finally {
    titlesLoading.value = false
  }
}

function handleInvoiceSubmitted(_request: InvoiceRequest, savedNewTitle: boolean) {
  recordsRefreshTick.value += 1
  if (savedNewTitle) {
    void loadTitles()
  }
  activeTab.value = 'records'
}

onMounted(() => {
  void loadConfig()
  void loadTitles()
})
</script>

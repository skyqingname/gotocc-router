<template>
  <AppLayout appearance="user">
    <div class="usage-page">
      <div class="card usage-toolbar">
        <WorkspaceTabs v-model="workspaceTab" embedded :tabs="workspaceTabs" :label="t('usage.tabs.usage')" />
        <p class="usage-trace-hint" data-test="usage-trace-hint">
          <Icon name="infoCircle" size="sm" class="flex-none" />
          {{ t('consoleGuide.usage.traceHint') }}
        </p>
        <div v-show="activeTab !== 'live'" class="usage-toolbar-range">
          <div class="filter-pair">
            <span class="text-sm font-medium surface-muted">{{ t('admin.dashboard.timeRange') }}:</span>
            <DateRangePicker
              v-model:start-date="startDate"
              v-model:end-date="endDate"
              @change="onDateRangeChange"
            />
          </div>
          <div v-show="workspaceTab === 'charts'" class="filter-pair">
            <span class="text-sm font-medium surface-muted">{{ t('admin.dashboard.granularity') }}:</span>
            <div class="w-28">
              <Select v-model="granularity" :options="granularityOptions" @change="loadChartData" />
            </div>
          </div>
        </div>
      </div>

      <section v-if="activeTab !== 'live'" v-show="workspaceTab === 'charts'" class="space-y-4" data-testid="usage-charts-panel">
      <UsageStatsCards :stats="usageStats" :show-account-cost="false" :strike-standard-cost="true" />
        <div class="grid grid-cols-1 gap-6 2xl:grid-cols-2">
          <ModelDistributionChart
            v-model:metric="modelDistributionMetric"
            :model-stats="requestedModelStats"
            :loading="modelStatsLoading"
            :show-source-toggle="false"
            :show-metric-toggle="true"
            :enable-breakdown="false"
            :show-account-cost="false"
            :start-date="startDate"
            :end-date="endDate"
          />
          <GroupDistributionChart
            v-model:metric="groupDistributionMetric"
            :group-stats="groupStats"
            :loading="chartsLoading"
            :show-metric-toggle="true"
            :enable-breakdown="false"
            :show-account-cost="false"
            :start-date="startDate"
            :end-date="endDate"
          />
        </div>

        <div class="grid grid-cols-1 gap-6 2xl:grid-cols-2">
          <EndpointDistributionChart
            v-model:source="endpointDistributionSource"
            v-model:metric="endpointDistributionMetric"
            :endpoint-stats="inboundEndpointStats"
            :upstream-endpoint-stats="upstreamEndpointStats"
            :endpoint-path-stats="endpointPathStats"
            :loading="endpointStatsLoading"
            :show-source-toggle="false"
            :show-metric-toggle="true"
            :enable-breakdown="false"
            :title="t('usage.endpointDistribution')"
            :start-date="startDate"
            :end-date="endDate"
          />
          <TokenUsageTrend :trend-data="trendData" :loading="chartsLoading" />
        </div>

        <div v-if="isTeamOwner" data-tour="team-member-usage-charts">
          <TeamMemberUsageCharts
            :series="teamMemberSeries"
            :loading="teamChartsLoading"
          />
        </div>
      </section>
      <section v-show="workspaceTab === 'records'" class="usage-records" data-testid="usage-records-panel">
      <div class="card usage-records-head">
      <div class="usage-records-bar">
      <div v-slide-mark class="usage-detail-tabs card-tabs" role="tablist" :aria-label="t('usage.tabs.usage')">
        <button type="button" role="tab" class="card-tab" :aria-selected="activeTab === 'live'" @click="selectRecordTab('live')">{{ t('inspection.live') }}</button>
        <button type="button" role="tab" class="card-tab" :aria-selected="activeTab === 'usage'" @click="selectRecordTab('usage')">
          {{ t('usage.tabs.usage') }}
        </button>
        <button v-if="errorViewEnabled" type="button" role="tab" class="card-tab" :aria-selected="activeTab === 'errors'" @click="switchToErrors">
          {{ t('usage.tabs.errors') }}
        </button>
      </div>
      <div v-if="activeTab === 'usage'" class="usage-history-refresh">
        <RefreshControl :state="historyRefresh" switch-visible manual />
        <button v-if="newRecordsAvailable" type="button" class="btn btn-secondary" @click="showLatestRecords">{{ t('inspection.newRecords') }}</button>
      </div>
      </div>

      <div v-if="activeTab !== 'live'" class="usage-workspace-filters border-t border-gray-100 p-4 dark:border-dark-700/50">
        <div class="usage-filter-layout flex flex-wrap items-end justify-between gap-4">
          <div v-if="activeTab === 'errors'" class="usage-filter-fields filter-bar flex-1">
            <div class="filter-field filter-field--search">
              <label class="input-label">{{ t('consoleGuide.usage.requestId') }}</label>
              <SearchInput v-model="errorRequestId" :placeholder="t('consoleGuide.usage.requestIdPlaceholder')" data-test="error-request-id" @search="applyErrorFilters" />
            </div>
            <div class="filter-field">
              <label class="input-label">{{ t('usage.errors.keyName') }}</label>
              <Select v-model="errorFilter.api_key_id" :options="errorKeyOptions" @change="applyErrorFilters" />
            </div>
            <div class="filter-field">
              <label class="input-label">{{ t('usage.errors.model') }}</label>
              <Select
                v-model="errorFilter.model"
                :options="errorModelOptions"
                searchable
                creatable
                clearable
                :placeholder="t('usage.errors.modelPlaceholder')"
                @change="applyErrorFilters"
              />
            </div>
            <div class="filter-field">
              <label class="input-label">{{ t('usage.errors.category') }}</label>
              <Select v-model="errorFilter.category" :options="errorCategoryOptions" @change="applyErrorFilters" />
            </div>
            <div class="filter-field">
              <label class="input-label">{{ t('usage.errors.status') }}</label>
              <Select v-model="errorFilter.status_code" :options="errorStatusOptions" @change="applyErrorFilters" />
            </div>
          </div>
          <div v-else class="usage-filter-fields filter-bar flex-1">
            <div class="filter-field filter-field--search">
              <label class="input-label">{{ t('consoleGuide.usage.requestId') }}</label>
              <SearchInput v-model="usageRequestId" :placeholder="t('consoleGuide.usage.requestIdPlaceholder')" data-test="usage-request-id" @search="applyRequestIdSearch" />
            </div>
            <div class="filter-field">
              <label class="input-label">{{ t('usage.apiKeyFilter') }}</label>
              <Select v-model="filters.api_key_id" :options="apiKeyOptions" @change="applyFilters" />
            </div>
            <div class="filter-field">
              <label class="input-label">{{ t('usage.model') }}</label>
              <Select v-model="filters.model" :options="modelOptions" searchable @change="applyFilters" />
            </div>
            <div class="filter-field">
              <label class="input-label">{{ t('admin.usage.group') }}</label>
              <Select v-model="filters.group_id" :options="groupOptions" searchable @change="applyFilters" />
            </div>
            <div class="filter-field">
              <label class="input-label">{{ t('usage.type') }}</label>
              <Select v-model="filters.request_type" :options="requestTypeOptions" @change="applyFilters" />
            </div>
            <div class="filter-field">
              <label class="input-label">{{ t('usage.compactionFilter') }}</label>
              <Select v-model="filters.native_compaction_v2" :options="compactionOptions" @change="applyFilters" />
            </div>
            <div v-if="subscriptionFeatureEnabled" class="filter-field">
              <label class="input-label">{{ t('admin.usage.billingType') }}</label>
              <Select v-model="filters.billing_type" :options="billingTypeOptions" @change="applyFilters" />
            </div>
            <div class="filter-field">
              <label class="input-label">{{ t('admin.usage.billingMode') }}</label>
              <Select v-model="filters.billing_mode" :options="billingModeOptions" @change="applyFilters" />
            </div>
          </div>

          <div class="usage-filter-actions flex w-full flex-wrap items-center justify-end gap-3 sm:w-auto">
            <button type="button" @click="refreshData" :disabled="activeTab === 'errors' ? errorLoading : loading" class="btn btn-secondary">
              {{ t('common.refresh') }}
            </button>
            <button type="button" @click="resetFilters" class="btn btn-secondary">
              {{ t('common.reset') }}
            </button>
            <div class="relative" ref="columnDropdownRef">
              <button
                type="button"
                data-testid="usage-column-settings"
                @click="showColumnDropdown = !showColumnDropdown"
                @keydown.esc.stop.prevent="showColumnDropdown = false"
                class="btn btn-secondary px-2 md:px-3"
                :title="t('admin.users.columnSettings')"
              >
                <Icon name="grid" size="sm" />
                <span class="hidden sm:inline">{{ t('admin.users.columnSettings') }}</span>
              </button>
              <Teleport to="body">
              <div
                v-if="showColumnDropdown"
                class="absolute right-0 top-full z-50 mt-1 max-h-80 w-48 space-y-0.5 overflow-y-auto border border-gray-200 p-1 shadow-lg dark:border-dark-600 surface-panel"
                :style="columnDropdownStyle"
                data-testid="usage-column-menu"
                @click.stop
                @keydown.esc.stop.prevent="showColumnDropdown = false"
              >
                <button
                  v-for="col in currentToggleableColumns"
                  :key="col.key"
                  type="button"
                  :data-testid="`usage-column-toggle-${col.key}`"
                  @click="toggleCurrentColumn(col.key)"
                  class="flex w-full items-center justify-between rounded-[var(--surface-radius-item)] px-3 py-2 text-left text-sm hover:surface-hover surface-control surface-muted"
                >
                  <span>{{ col.label }}</span>
                  <Icon v-if="isCurrentColumnVisible(col.key)" name="check" size="sm" class="text-primary-500" />
                </button>
                <button type="button" class="w-full rounded-[var(--surface-radius-item)] border-t px-3 py-2 text-left text-sm text-primary-600 hover:surface-hover surface-control" @click="restoreRecommendedColumns">{{ t('inspection.resetColumns') }}</button>
              </div>
              </Teleport>
            </div>
            <button v-if="activeTab !== 'errors'" type="button" @click="exportToCSV" :disabled="exporting" class="btn btn-primary">
              {{ exporting ? t('usage.exporting') : t('usage.exportCsv') }}
            </button>
          </div>
        </div>
      </div>
      </div>

      <div v-if="activeTab === 'usage'" ref="usageList" class="usage-records">
        <UsageTable
          native-table
          :data="usageLogs"
          :loading="loading"
          :columns="visibleColumns"
          :server-side-sort="true"
          :show-account-billing="false"
          :show-upstream-endpoint="false"
          model-metadata
          :user-clickable="false"
          :compact-user-column="isTeamOwner"
          default-sort-key="created_at"
          default-sort-order="desc"
          @sort="handleSort"
          @ipGeoBatchFailed="handleIpGeoBatchFailed"
        />

        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
      </div>

      <LiveRequestsPanel v-else-if="activeTab === 'live'" native-table mode="user" />
      <UserErrorRequestsTable
        v-else-if="errorViewEnabled"
        native-table
        :rows="errorRows"
        :total="errorTotal"
        :loading="errorLoading"
        :page="errorPage"
        :page-size="errorPageSize"
        :visible-column-keys="errVisibleColumnKeys"
        @sort="onErrorSort"
        @update:page="onErrorPage"
        @update:pageSize="onErrorPageSize"
        @ipGeoBatchFailed="handleIpGeoBatchFailed"
      />
      </section>
    </div>
  </AppLayout>

</template>

<script setup lang="ts">
import { useLocaleRefresh } from '@/utils/localeRefresh'
import { firstByteMs, strictFirstTokenMs, averageTps, tpsNote } from '@/utils/usageTiming'
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { keysAPI, usageAPI, userGroupsAPI } from '@/api'
import { teamAPI, type TeamAPIKey, type TeamContext, type TeamMembership, type TeamUsageSummary } from '@/api/team'
import WorkspaceTabs from '@/components/common/WorkspaceTabs.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import UsageStatsCards from '@/components/admin/usage/UsageStatsCards.vue'
import UsageTable from '@/components/admin/usage/UsageTable.vue'
import { vSlideMark } from '@/components/gotocc/vSlideMark'
import ModelDistributionChart from '@/components/charts/ModelDistributionChart.vue'
import GroupDistributionChart from '@/components/charts/GroupDistributionChart.vue'
import EndpointDistributionChart from '@/components/charts/EndpointDistributionChart.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import TeamMemberUsageCharts from '@/components/charts/TeamMemberUsageCharts.vue'
import Icon from '@/components/icons/Icon.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import UserErrorRequestsTable from '@/components/user/UserErrorRequestsTable.vue'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { formatReasoningEffort } from '@/utils/format'
import { getBillingModeLabel, getDisplayBillingMode as resolveDisplayBillingMode } from '@/utils/billingMode'
import { resolveUsageRequestType, requestTypeToLegacyStream } from '@/utils/usageRequestType'
import type {
  EndpointStat,
  GroupStat,
  ModelStat,
  TrendDataPoint,
  UsageLog,
  UsageQueryParams,
  UsageStatsResponse,
  UserErrorRequest,
} from '@/types'
import type { Column } from '@/components/common/types'
import { useColumnPreferenceKey } from '@/composables/useColumnPreferenceKey'
import { useAnchoredDropdown } from '@/composables/useAnchoredDropdown'
import { useAutoRefresh } from '@/composables/useAutoRefresh'
import { useUsageSnapshot } from '@/composables/useUsageSnapshot'
import RefreshControl from '@/components/common/RefreshControl.vue'
import LiveRequestsPanel from '@/components/usage/LiveRequestsPanel.vue'
import { COMMON_ERROR_STATUS_CODES } from '@/utils/errorBadges'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workspaceTab = ref(Object.keys(route.query).length ? 'records' : 'charts')
const workspaceTabs = computed(() => [
  { value: 'charts', label: t('workspace.charts') },
  { value: 'records', label: t('workspace.usageRecords') },
])
const appStore = useAppStore()

type DistributionMetric = 'tokens' | 'actual_cost'
type EndpointSource = 'inbound' | 'upstream' | 'path'

const usageStats = ref<UsageStatsResponse | null>(null)
const usageLogs = ref<UsageLog[]>([])
const trendData = ref<TrendDataPoint[]>([])
const requestedModelStats = ref<ModelStat[]>([])
const groupStats = ref<GroupStat[]>([])
const inboundEndpointStats = ref<EndpointStat[]>([])
const upstreamEndpointStats = ref<EndpointStat[]>([])
const endpointPathStats = ref<EndpointStat[]>([])
const teamContext = ref<TeamContext | null>(null)
const teamMembers = ref<TeamMembership[]>([])
const teamMemberSeries = ref<Array<{ userID: number; label: string; summary: TeamUsageSummary }>>([])

const loading = ref(false)
const chartsLoading = ref(false)
const modelStatsLoading = ref(false)
const endpointStatsLoading = ref(false)
const teamChartsLoading = ref(false)
const exporting = ref(false)
const errorRows = ref<UserErrorRequest[]>([])
const errorLoading = ref(false)
const errorPage = ref(1)
const errorPageSize = ref(20)
const errorSortBy = ref('created_at')
const errorSortOrder = ref<'asc' | 'desc'>('desc')
const errorTotal = ref(0)
// 请求号精确查找：填了就只按请求号查，不受时间范围和其他筛选影响。
const usageRequestId = ref('')
const errorRequestId = ref('')
const errorFilter = ref<{ model: string | null; category: string; api_key_id: number | null; status_code: number | null }>({
  model: '',
  category: '',
  api_key_id: null,
  status_code: null,
})

const errorKeyOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.errors.allKeys') },
  ...apiKeys.value.map((k) => ({ value: k.id, label: k.name })),
])

// 模型候选取自当前已加载错误中出现过的模型；creatable 允许输入任意片段做后端模糊。
const errorModelOptions = computed<SelectOption[]>(() => {
  const seen = new Set<string>()
  const opts: SelectOption[] = []
  for (const r of errorRows.value) {
    if (r.model && !seen.has(r.model)) {
      seen.add(r.model)
      opts.push({ value: r.model, label: r.model })
    }
  }
  return opts
})

const errorCategoryCodes = ['auth', 'rate_limit', 'quota', 'invalid_request', 'service_unavailable', 'upstream', 'internal', 'cyber', 'security_audit']

const errorCategoryOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('usage.errors.allCategories') },
  ...errorCategoryCodes.map((c) => ({ value: c, label: t('usage.errors.categories.' + c) })),
])

// 状态码候选用固定常用列表(与管理端 UsageFilters 共用常量),不受当前页数据限制:
// 后端 status_code 过滤对全量生效,若只列当前页出现过的码,用户就选不到仅在后续页的码。
const errorStatusOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.errors.allStatuses') },
  ...COMMON_ERROR_STATUS_CODES.map((c) => ({ value: c, label: String(c) })),
])

const applyErrorFilters = () => {
  errorPage.value = 1
  void loadErrors()
}

let abortController: AbortController | null = null
let chartReqSeq = 0
let teamStatsReqSeq = 0
let statsReqSeq = 0
let modelStatsReqSeq = 0
let errorReqSeq = 0
const formatLocalDate = (date: Date): string =>
  `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`

const getLast24HoursRangeDates = () => {
  const end = new Date()
  const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
  return { start: formatLocalDate(start), end: formatLocalDate(end) }
}

const getGranularityForRange = (start: string, end: string): 'day' | 'hour' => {
  const startTime = new Date(`${start}T00:00:00`).getTime()
  const endTime = new Date(`${end}T00:00:00`).getTime()
  return Math.ceil((endTime - startTime) / (1000 * 60 * 60 * 24)) <= 1 ? 'hour' : 'day'
}

const defaultRange = getLast24HoursRangeDates()
const startDate = ref(defaultRange.start)
const endDate = ref(defaultRange.end)
const granularity = ref<'day' | 'hour'>(getGranularityForRange(startDate.value, endDate.value))

const modelDistributionMetric = ref<DistributionMetric>('tokens')
const groupDistributionMetric = ref<DistributionMetric>('tokens')
const endpointDistributionMetric = ref<DistributionMetric>('tokens')
const endpointDistributionSource = ref<EndpointSource>('inbound')
const activeTab = ref<'usage' | 'errors' | 'live'>('usage')
let lastHistoryTab: typeof activeTab.value = 'usage'
watch(activeTab, (tab) => { if (tab !== 'live') lastHistoryTab = tab })
watch(workspaceTab, async (tab) => {
  if (tab === 'charts' && activeTab.value === 'live') activeTab.value = lastHistoryTab
  await nextTick()
  window.dispatchEvent(new Event('resize'))
})
function selectRecordTab(tab: 'usage' | 'live') {
  workspaceTab.value = 'records'
  activeTab.value = tab
}
const errorViewEnabled = computed(() => appStore.cachedPublicSettings?.allow_user_view_error_requests ?? false)

const filters = ref<UsageQueryParams>({
  start_date: startDate.value,
  end_date: endDate.value,
  // 从 API 密钥详情「查看日志」进入时带上该密钥，打开即按它筛好。
  api_key_id: route.query.api_key_id ? Number(route.query.api_key_id) : undefined,
  request_type: undefined,
  native_compaction_v2: null,
  billing_type: null,
  billing_mode: null,
})

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
})
const sortState = reactive({
  sort_by: 'created_at',
  sort_order: 'desc' as 'asc' | 'desc',
})

const granularityOptions = computed<SelectOption[]>(() => [
  { value: 'day', label: t('admin.dashboard.day') },
  { value: 'hour', label: t('admin.dashboard.hour') },
])
const requestTypeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allTypes') },
  { value: 'ws_v2', label: t('usage.ws') },
  { value: 'live', label: t('usage.live') },
  { value: 'stream', label: t('usage.stream') },
  { value: 'sync', label: t('usage.sync') },
])
const compactionOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.allCompactionTypes') },
  { value: true, label: t('usage.compactionOnly') },
])
// 订阅功能关闭后只剩余额计费，「计费类型」筛选（余额/订阅）失去意义，整块隐藏。
const subscriptionFeatureEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))
const billingTypeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allBillingTypes') },
  { value: 0, label: t('admin.usage.billingTypeBalance') },
  { value: 1, label: t('admin.usage.billingTypeSubscription') },
])
const billingModeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allBillingModes') },
  { value: 'token', label: t('admin.usage.billingModeToken') },
  { value: 'per_request', label: t('admin.usage.billingModePerRequest') },
  { value: 'image', label: t('admin.usage.billingModeImage') },
  { value: 'video', label: t('admin.usage.billingModeVideo') },
])

type UsageKeyOption = Pick<TeamAPIKey, 'id' | 'name'>
type UsageGroupOption = { id: number; name: string }
const apiKeys = ref<UsageKeyOption[]>([])
const groups = ref<UsageGroupOption[]>([])
const modelOptionValues = ref<string[]>([])
const isTeamOwner = computed(() => teamContext.value?.membership.role === 'owner')

const apiKeyOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.allApiKeys') },
  ...apiKeys.value.map((key) => ({ value: key.id, label: key.name })),
])
const groupOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allGroups') },
  ...groups.value.map((group) => ({ value: group.id, label: group.name })),
])
const modelOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allModels') },
  ...modelOptionValues.value.map((model) => ({ value: model, label: model })),
])

const normalizedFilters = computed<UsageQueryParams>(() => {
  const requestType = filters.value.request_type
  const legacyStream = requestType ? requestTypeToLegacyStream(requestType) : filters.value.stream
  return {
    ...filters.value,
    start_date: startDate.value,
    end_date: endDate.value,
    stream: legacyStream === null ? undefined : legacyStream,
  }
})

const historySnapshot = useUsageSnapshot()
// 请求号原样发给后端：后端同时匹配原号、"client:" 和 "local:" 前缀，
// 表里复制的上游号和「错误」标签页复制来的请求号都能查到。
const buildUsageListParams = (page: number, pageSize: number): UsageQueryParams => usageRequestId.value.trim()
  ? { page, page_size: pageSize, request_id: usageRequestId.value.trim() }
  : {
      page,
      page_size: pageSize,
      ...normalizedFilters.value,
      snapshot_max_id: historySnapshot.forFilters(normalizedFilters.value),
      sort_by: sortState.sort_by,
      sort_order: sortState.sort_order,
    }

const applyRequestIdSearch = () => {
  pagination.page = 1
  void loadLogs()
}

const loadLogs = async () => {
  abortController?.abort()
  const controller = new AbortController()
  abortController = controller
  loading.value = true
  try {
    const res = await usageAPI.query(buildUsageListParams(pagination.page, pagination.page_size), {
      signal: controller.signal,
    })
    if (!controller.signal.aborted) {
      usageLogs.value = res.items
      historySnapshot.accept(res, !usageRequestId.value.trim() && pagination.page === 1 && sortState.sort_by === 'created_at' && sortState.sort_order === 'desc')
      pagination.total = res.total
    }
  } catch (error: any) {
    if (error?.name !== 'AbortError' && error?.code !== 'ERR_CANCELED') {
      appStore.showError(t('usage.failedToLoad'))
    }
  } finally {
    if (abortController === controller) loading.value = false
  }
}

const loadStats = async () => {
  const seq = ++statsReqSeq
  endpointStatsLoading.value = true
  try {
    const stats = await usageAPI.getStats(normalizedFilters.value)
    if (seq !== statsReqSeq) return
    usageStats.value = stats
    inboundEndpointStats.value = stats.endpoints || []
    upstreamEndpointStats.value = []
    endpointPathStats.value = []
  } catch (error) {
    if (seq !== statsReqSeq) return
    console.error('Failed to load usage stats:', error)
    inboundEndpointStats.value = []
    upstreamEndpointStats.value = []
    endpointPathStats.value = []
  } finally {
    if (seq === statsReqSeq) endpointStatsLoading.value = false
  }
}

const loadModelStats = async () => {
  const seq = ++modelStatsReqSeq
  modelStatsLoading.value = true
  try {
    const response = await usageAPI.getDashboardModels({
      ...normalizedFilters.value,
      model_source: 'requested',
    })
    if (seq !== modelStatsReqSeq) return
    requestedModelStats.value = response.models || []
    refreshModelOptions(response.models || [])
  } catch (error) {
    if (seq !== modelStatsReqSeq) return
    console.error('Failed to load model stats:', error)
    requestedModelStats.value = []
  } finally {
    if (seq === modelStatsReqSeq) modelStatsLoading.value = false
  }
}

const loadChartData = async () => {
  const seq = ++chartReqSeq
  chartsLoading.value = true
  try {
    const snapshot = await usageAPI.getDashboardSnapshotV2({
      ...normalizedFilters.value,
      granularity: granularity.value,
      include_trend: true,
      include_model_stats: false,
      include_group_stats: true,
    })
    if (seq !== chartReqSeq) return
    trendData.value = snapshot.trend || []
    groupStats.value = snapshot.groups || []
  } catch (error) {
    if (seq !== chartReqSeq) return
    console.error('Failed to load chart data:', error)
    trendData.value = []
    groupStats.value = []
  } finally {
    if (seq === chartReqSeq) chartsLoading.value = false
  }
}

const refreshModelOptions = (models: ModelStat[]) => {
  const current = filters.value.model
  const set = new Set(modelOptionValues.value)
  models.forEach((item) => {
    if (item.model) set.add(item.model)
  })
  if (current) set.add(current)
  modelOptionValues.value = Array.from(set).sort()
}

const applyFilters = () => {
  pagination.page = 1
  void loadLogs()
  void loadStats()
  void loadModelStats()
  void loadChartData()
  void loadTeamMemberUsage()
  resetErrorRows()
}

const refreshData = async () => {
  historySnapshot.reset()
  await Promise.all([loadLogs(), loadStats(), loadModelStats(), loadChartData(), loadTeamMemberUsage(), ...(activeTab.value === 'errors' ? [loadErrors()] : [])])
}

const resetFilters = () => {
  const range = getLast24HoursRangeDates()
  startDate.value = range.start
  endDate.value = range.end
  filters.value = {
    start_date: range.start,
    end_date: range.end,
    request_type: undefined,
    native_compaction_v2: null,
    billing_type: null,
    billing_mode: null,
  }
  granularity.value = getGranularityForRange(range.start, range.end)
  usageRequestId.value = ''
  applyFilters()
  if (activeTab.value === 'errors') {
    errorRequestId.value = ''
    errorFilter.value = { model: '', category: '', api_key_id: null, status_code: null }
    applyErrorFilters()
  }
}

const onDateRangeChange = (range: { startDate: string; endDate: string; preset: string | null }) => {
  startDate.value = range.startDate
  endDate.value = range.endDate
  filters.value.start_date = range.startDate
  filters.value.end_date = range.endDate
  granularity.value = getGranularityForRange(range.startDate, range.endDate)
  applyFilters()
}

const usageList = ref<HTMLElement | null>(null)
const handlePageChange = async (page: number) => {
  pagination.page = page
  await loadLogs()
  await nextTick()
  usageList.value?.scrollIntoView({ block: 'start' })
}

const handlePageSizeChange = (pageSize: number) => {
  pagination.page_size = pageSize
  pagination.page = 1
  void loadLogs()
}

const handleSort = (key: string, order: 'asc' | 'desc') => {
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  void loadLogs()
}

const handleIpGeoBatchFailed = () => {
  appStore.showError(t('usage.ipGeo.batchFailed'))
}

const getRequestTypeExportText = (log: UsageLog): string => {
  const requestType = resolveUsageRequestType(log)
  if (requestType === 'cyber') return 'Cyber'
  if (requestType === 'live') return 'Live'
  if (requestType === 'ws_v2') return 'WS'
  if (requestType === 'stream') return 'Stream'
  if (requestType === 'sync') return 'Sync'
  return 'Unknown'
}

const getDisplayBillingMode = (
  row: Pick<UsageLog, 'billing_mode' | 'image_count'> | null | undefined
): string | null | undefined => resolveDisplayBillingMode(row)

const escapeCSVValue = (value: unknown): string => {
  if (value == null) return ''
  const str = String(value)
  const escaped = str.replace(/"/g, '""')
  if (/^[=+\-@\t\r]/.test(str)) return `"\'${escaped}"`
  if (/[,"\n\r]/.test(str)) return `"${escaped}"`
  return str
}

const formatTpsNote = (log: UsageLog): string => {
  const reason = tpsNote(log)
  return reason ? t(reason) : ''
}

const EXPORT_PAGE_SIZE = 1000
const EXPORT_RATE_LIMIT_MAX_RETRIES = 3
const EXPORT_RATE_LIMIT_MAX_WAIT_SECONDS = 60

// 导出逐页请求计入按用户的重查询限流；429 时按 Retry-After 等待后重试同一页。
const queryExportPage = async (params: UsageQueryParams) => {
  for (let attempt = 0; ; attempt++) {
    try {
      return await usageAPI.query(params)
    } catch (error: any) {
      if (error?.status !== 429 || attempt >= EXPORT_RATE_LIMIT_MAX_RETRIES) throw error
      const waitSeconds = Math.min(
        Math.max(error.retry_after_seconds ?? EXPORT_RATE_LIMIT_MAX_WAIT_SECONDS, 1),
        EXPORT_RATE_LIMIT_MAX_WAIT_SECONDS
      )
      appStore.showInfo(t('usage.exportRateLimited', { seconds: waitSeconds }))
      await new Promise((resolve) => setTimeout(resolve, waitSeconds * 1000))
    }
  }
}

const exportToCSV = async () => {
  if (pagination.total === 0) {
    appStore.showWarning(t('usage.noDataToExport'))
    return
  }
  exporting.value = true
  appStore.showInfo(t('usage.preparingExport'))
  try {
    const allLogs: UsageLog[] = []
    const exportParams = buildUsageListParams(1, EXPORT_PAGE_SIZE)
    const totalPages = Math.ceil(pagination.total / EXPORT_PAGE_SIZE)
    for (let page = 1; page <= totalPages; page++) {
      const response = await queryExportPage({ ...exportParams, page })
      if (page === 1 && response.snapshot_max_id != null) exportParams.snapshot_max_id = response.snapshot_max_id
      allLogs.push(...response.items)
    }
    if (allLogs.length === 0) {
      appStore.showWarning(t('usage.noDataToExport'))
      return
    }
    const headers = [
      'Time',
      'API Key Name',
      'Model',
      'Reasoning Effort',
      'Inbound Endpoint',
      'IP Address',
      'Type',
      'Billing Mode',
      'Input Tokens',
      'Output Tokens',
      'Cache Read Tokens',
      'Cache Creation Tokens',
      'Rate Multiplier',
      'Billed Cost',
      'Original Cost',
		'First Byte (ms)',
      'First Token (ms)',
      'First Output (ms)',
      'First Output Kind',
      'Duration (ms)',
      'Average TPS',
      'Average TPS note',
    ]
    const rows = allLogs.map((log) => [
      log.created_at,
      log.api_key?.name || '',
      log.model,
      formatReasoningEffort(log.reasoning_effort),
      log.inbound_endpoint || '',
      log.ip_address || '',
      getRequestTypeExportText(log),
      getBillingModeLabel(getDisplayBillingMode(log), t),
      log.input_tokens,
      log.output_tokens,
      log.cache_read_tokens,
      log.cache_creation_tokens,
      log.rate_multiplier,
      log.actual_cost.toFixed(8),
      log.total_cost.toFixed(8),
      firstByteMs(log) ?? '', strictFirstTokenMs(log) ?? '',
      log.first_output_ms ?? '',
      log.first_output_kind ?? '',
      log.duration_ms ?? '',
      averageTps(log) ?? '',
      formatTpsNote(log),
    ].map(escapeCSVValue))
    const csvContent = [
      headers.map(escapeCSVValue).join(','),
      ...rows.map((row) => row.join(',')),
    ].join('\n')
    const blob = new Blob(['\uFEFF' + csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `usage_${exportParams.start_date}_to_${exportParams.end_date}.csv`
    link.click()
    window.URL.revokeObjectURL(url)
    appStore.showSuccess(t('usage.exportSuccess'))
  } catch (error) {
    console.error('CSV Export failed:', error)
    appStore.showError(t('usage.exportFailed'))
  } finally {
    exporting.value = false
  }
}

const ALWAYS_VISIBLE = ['created_at']
const DEFAULT_HIDDEN_COLUMNS = ['user_agent']
const HIDDEN_COLUMNS_KEY = useColumnPreferenceKey('user-usage-restored-v2-hidden-columns')

const allColumns = computed<Column[]>(() => [
  ...(isTeamOwner.value ? [{ key: 'user', label: t('team.member'), sortable: false, class: 'w-36 min-w-36 max-w-36', tip: t('consoleTips.usage.columns.user') }] : []),
  { key: 'api_key', label: t('usage.apiKeyFilter'), sortable: false, tip: t('consoleTips.usage.columns.api_key') },
  { key: 'model', label: t('usage.model'), sortable: true, tip: t('consoleTips.usage.columns.model') },
  { key: 'request_id', label: t('consoleGuide.usage.requestId'), sortable: false, tip: t('consoleTips.usage.columns.request_id') },
  { key: 'reasoning_effort', label: t('usage.reasoningEffort'), sortable: false, tip: t('consoleTips.usage.columns.reasoning_effort') },
  { key: 'endpoint', label: t('usage.endpoint'), sortable: false, tip: t('consoleTips.usage.columns.endpoint') },
  { key: 'ip_address', label: 'IP', sortable: false, tip: t('consoleTips.usage.columns.ip_address') },
  { key: 'group', label: t('admin.usage.group'), sortable: false, tip: t('consoleTips.usage.columns.group') },
  { key: 'stream', label: t('usage.type'), sortable: false, tip: t('consoleTips.usage.columns.stream') },
  { key: 'billing_mode', label: t('admin.usage.billingMode'), sortable: false, tip: t('consoleTips.usage.columns.billing_mode') },
  { key: 'tokens', label: t('usage.tokens'), sortable: false, tip: t('consoleTips.usage.columns.tokens') },
  { key: 'cost', label: t('usage.cost'), sortable: false, tip: t('consoleTips.usage.columns.cost') },
  { key: 'latency', label: t('usage.latency'), sortable: false, tip: t('consoleTips.usage.columns.latency') },
  { key: 'created_at', label: t('usage.time'), sortable: true, tip: t('consoleTips.usage.columns.created_at') },
  { key: 'user_agent', label: t('usage.userAgent'), sortable: false, tip: t('consoleTips.usage.columns.user_agent') },
])

const hiddenColumns = reactive<Set<string>>(new Set())
const toggleableColumns = computed(() => allColumns.value.filter((col) => !ALWAYS_VISIBLE.includes(col.key)))
const visibleColumns = computed(() =>
  allColumns.value.filter((col) => ALWAYS_VISIBLE.includes(col.key) || !hiddenColumns.has(col.key))
)
const isColumnVisible = (key: string) => !hiddenColumns.has(key)
const toggleColumn = (key: string) => {
  if (hiddenColumns.has(key)) hiddenColumns.delete(key)
  else hiddenColumns.add(key)
  try { localStorage.setItem(HIDDEN_COLUMNS_KEY, JSON.stringify([...hiddenColumns])) } catch { /* storage unavailable */ }
}
const loadSavedColumns = () => {
  try {
    const saved = localStorage.getItem(HIDDEN_COLUMNS_KEY)
    const values = saved ? JSON.parse(saved) as string[] : DEFAULT_HIDDEN_COLUMNS
    if (!Array.isArray(values)) throw new Error('Invalid column preferences')
    values.filter(key => allColumns.value.some(col => col.key === key)).forEach((key) => hiddenColumns.add(key))
  } catch {
    DEFAULT_HIDDEN_COLUMNS.forEach((key) => hiddenColumns.add(key))
  }
}

// 错误请求 tab 独立列设置(机制同用量列设置,存储互不影响)
const ERR_ALWAYS_VISIBLE = ['status', 'created_at']
const ERR_DEFAULT_HIDDEN_COLUMNS = ['user_agent', 'endpoint', 'client_ip', 'group', 'type', 'platform', 'category']
const ERR_HIDDEN_COLUMNS_KEY = useColumnPreferenceKey('user-usage-error-hidden-columns')

// key 须与 UserErrorRequestsTable 的 allColumns 一致
const errAllColumns = computed<Column[]>(() => [
  { key: 'advice', label: t('consoleGuide.errorAdvice.column') },
  { key: 'request_id', label: t('consoleGuide.usage.requestId') },
  { key: 'key_name', label: t('usage.errors.keyName') },
  { key: 'model', label: t('usage.errors.model') },
  { key: 'endpoint', label: t('usage.errors.endpoint') },
  { key: 'client_ip', label: 'IP' },
  { key: 'group', label: t('admin.usage.group') },
  { key: 'type', label: t('usage.type') },
  { key: 'platform', label: t('usage.errors.platform') },
  { key: 'category', label: t('usage.errors.category') },
  { key: 'status', label: t('usage.errors.status') },
  { key: 'message', label: t('usage.errors.message') },
  { key: 'created_at', label: t('usage.errors.time') },
  { key: 'user_agent', label: t('usage.userAgent') },
])

const errHiddenColumns = reactive<Set<string>>(new Set())
function restoreRecommendedColumns() {
  const errors = activeTab.value === 'errors'
  const hidden = errors ? errHiddenColumns : hiddenColumns
  hidden.clear()
  ;(errors ? ERR_DEFAULT_HIDDEN_COLUMNS : DEFAULT_HIDDEN_COLUMNS).forEach(key => hidden.add(key))
  try { localStorage.setItem(errors ? ERR_HIDDEN_COLUMNS_KEY : HIDDEN_COLUMNS_KEY, JSON.stringify([...hidden])) } catch { /* storage unavailable */ }
}
const errToggleableColumns = computed(() =>
  errAllColumns.value.filter((col) => !ERR_ALWAYS_VISIBLE.includes(col.key))
)
const errVisibleColumnKeys = computed(() =>
  errAllColumns.value
    .filter((col) => ERR_ALWAYS_VISIBLE.includes(col.key) || !errHiddenColumns.has(col.key))
    .map((col) => col.key)
)
const isErrColumnVisible = (key: string) => !errHiddenColumns.has(key)
const toggleErrColumn = (key: string) => {
  if (errHiddenColumns.has(key)) errHiddenColumns.delete(key)
  else errHiddenColumns.add(key)
  localStorage.setItem(ERR_HIDDEN_COLUMNS_KEY, JSON.stringify([...errHiddenColumns]))
}
const loadSavedErrColumns = () => {
  try {
    const saved = localStorage.getItem(ERR_HIDDEN_COLUMNS_KEY)
    const values = saved ? (JSON.parse(saved) as string[]) : ERR_DEFAULT_HIDDEN_COLUMNS
    values.forEach((key) => errHiddenColumns.add(key))
  } catch {
    ERR_DEFAULT_HIDDEN_COLUMNS.forEach((key) => errHiddenColumns.add(key))
  }
}

// 列设置下拉按当前 tab 分发
const currentToggleableColumns = computed(() =>
  activeTab.value === 'errors' ? errToggleableColumns.value : toggleableColumns.value
)
const isCurrentColumnVisible = (key: string) =>
  activeTab.value === 'errors' ? isErrColumnVisible(key) : isColumnVisible(key)
const toggleCurrentColumn = (key: string) => {
  if (activeTab.value === 'errors') toggleErrColumn(key)
  else toggleColumn(key)
}

const showColumnDropdown = ref(false)
const columnDropdownRef = ref<HTMLElement | null>(null)
const columnDropdownStyle = useAnchoredDropdown(columnDropdownRef, () => showColumnDropdown.value)
const handleColumnClickOutside = (event: MouseEvent) => {
  if (columnDropdownRef.value && !columnDropdownRef.value.contains(event.target as HTMLElement)) {
    showColumnDropdown.value = false
  }
}

const loadApiKeys = async () => {
  const firstPage = await keysAPI.list(1, 100, { scope: 'personal' })
  const keys = [...firstPage.items]
  for (let page = 2; page <= firstPage.pages && keys.length > 0; page++) {
    const response = await keysAPI.list(page, 100, { scope: 'personal' })
    if (response.items.length === 0) break
    keys.push(...response.items)
  }
  return keys
}

let filterRequest = 0
const loadFilterOptions = async () => {
  const request = ++filterRequest
  try {
    const [personalKeys, availableGroups] = await Promise.all([
      loadApiKeys(),
      userGroupsAPI.getAvailable(),
    ])
    if (request !== filterRequest) return
    let teamKeys: TeamAPIKey[] = []
    try {
      const context = await teamAPI.current()
      if (request !== filterRequest) return
      teamContext.value = context
      const requests: [Promise<TeamAPIKey[]>, Promise<TeamMembership[]> | null] = [
        teamAPI.keys(),
        teamContext.value.membership.role === 'owner' ? teamAPI.members() : null,
      ]
      const [loadedKeys, loadedMembers] = await Promise.all([requests[0], requests[1]])
      if (request !== filterRequest) return
      teamKeys = loadedKeys
      teamMembers.value = loadedMembers ?? []
    } catch (error: any) {
      const noTeam = error?.reason === 'TEAM_NOT_FOUND'
        || error?.reason === 'TEAM_MEMBERSHIP_REQUIRED'
        || error?.response?.status === 404
      if (!noTeam) throw error
      if (request !== filterRequest) return
      teamContext.value = null
      teamMembers.value = []
    }
    const uniqueKeys = new Map<number, UsageKeyOption>()
    for (const key of [...personalKeys, ...teamKeys]) uniqueKeys.set(key.id, { id: key.id, name: key.name })
    apiKeys.value = [...uniqueKeys.values()]
    const uniqueGroups = new Map<number, UsageGroupOption>()
    for (const group of availableGroups) uniqueGroups.set(group.id, { id: group.id, name: group.name })
    for (const key of teamKeys) {
      if (key.group_id && key.group_name) uniqueGroups.set(key.group_id, { id: key.group_id, name: key.group_name })
    }
    groups.value = [...uniqueGroups.values()]
    await loadTeamMemberUsage()
  } catch (error) {
    console.error('Failed to load usage filter options:', error)
  }
}

const loadTeamMemberUsage = async () => {
  if (!isTeamOwner.value) {
    teamMemberSeries.value = []
    return
  }
  const seq = ++teamStatsReqSeq
  teamChartsLoading.value = true
  try {
    const series = await teamAPI.memberUsage({
      from: startDate.value,
      to: endDate.value,
    })
    if (seq !== teamStatsReqSeq) return
    teamMemberSeries.value = series.map((member) => ({
      userID: member.actor_user_id,
      label: member.display_name,
      summary: member.summary,
    }))
  } catch (error) {
    if (seq !== teamStatsReqSeq) return
    console.error('Failed to load team member usage charts:', error)
    teamMemberSeries.value = []
  } finally {
    if (seq === teamStatsReqSeq) teamChartsLoading.value = false
  }
}

const resetErrorRows = () => {
  errorPage.value = 1
  if (activeTab.value === 'errors') {
    void loadErrors()
  } else {
    ++errorReqSeq
    errorLoading.value = false
    errorRows.value = []
    errorTotal.value = 0
  }
}

const loadErrors = async () => {
  const seq = ++errorReqSeq
  errorLoading.value = true
  try {
    const requestId = errorRequestId.value.trim()
    const resp = await usageAPI.listMyErrorRequests(requestId
      ? { page: errorPage.value, page_size: errorPageSize.value, request_id: requestId }
      : {
          page: errorPage.value,
          page_size: errorPageSize.value,
          start_date: startDate.value,
          end_date: endDate.value,
          model: (errorFilter.value.model ?? '').trim() || undefined,
          category: errorFilter.value.category || undefined,
          api_key_id: errorFilter.value.api_key_id ?? undefined,
          status_code: errorFilter.value.status_code ?? undefined,
          sort_by: errorSortBy.value,
          sort_order: errorSortOrder.value,
        })
    if (seq !== errorReqSeq) return
    errorRows.value = resp.items
    errorTotal.value = resp.total
  } catch (error) {
    if (seq !== errorReqSeq) return
    errorRows.value = []
    errorTotal.value = 0
    console.error('[UsageView] loadErrors failed:', error)
    appStore.showError(t('usage.errors.failedToLoad'))
  } finally {
    if (seq === errorReqSeq) errorLoading.value = false
  }
}

const onErrorSort = (sortBy: string, sortOrder: 'asc' | 'desc') => {
  errorSortBy.value = sortBy
  errorSortOrder.value = sortOrder
  errorPage.value = 1
  void loadErrors()
}

const onErrorPage = (page: number) => {
  errorPage.value = page
  void loadErrors()
}

const onErrorPageSize = (pageSize: number) => {
  errorPageSize.value = pageSize
  errorPage.value = 1
  void loadErrors()
}

const switchToErrors = () => {
  workspaceTab.value = 'records'
  activeTab.value = 'errors'
  if (errorRows.value.length === 0) void loadErrors()
}

onMounted(() => {
  if (route.query.record != null) { const { record: _record, ...query } = route.query; void router.replace({ path: route.path, query, hash: route.hash }) }
  loadSavedColumns()
  loadSavedErrColumns()
  document.addEventListener('click', handleColumnClickOutside)
  void loadFilterOptions()
  refreshData()
  // 仪表盘「失败请求」点进来时直接打开错误请求。
  if (route.query.view === 'errors' && errorViewEnabled.value) switchToErrors()
})

onUnmounted(() => {
  ++errorReqSeq
  abortController?.abort()
  document.removeEventListener('click', handleColumnClickOutside)
})

watch(endpointDistributionSource, () => {
  // Endpoint source switching is handled by the chart component using already loaded stats.
})
useLocaleRefresh(() => Promise.all([loadLogs(), loadFilterOptions()]))

const newRecordsAvailable = ref(false)
const historyRefresh = useAutoRefresh({
  storageKey: useColumnPreferenceKey('user-usage-auto-refresh'), intervals: [15, 30, 60], defaultInterval: 30, defaultEnabled: true, temporaryPause: true,
  active: () => workspaceTab.value === 'records' && activeTab.value === 'usage',
  shouldPause: () => loading.value,
  onRefresh: async () => {
    const params = { ...buildUsageListParams(1, pagination.page_size), snapshot_max_id: 'new' as const, sort_by: 'created_at', sort_order: 'desc' as const }
    const filterKey = JSON.stringify(filters.value)
    const controller = new AbortController()
    abortController?.abort(); abortController = controller
    const res = await usageAPI.query(params, { signal: controller.signal })
    if (controller.signal.aborted || filterKey !== JSON.stringify(filters.value)) return
    const pageScrollTop = Math.max(window.scrollY, document.querySelector('.app-main')?.scrollTop ?? 0)
    const reading = pageScrollTop >= 160 || !!window.getSelection()?.toString() || !!document.querySelector('[role="dialog"], [role="tooltip"]') || !!document.activeElement?.closest('button, input, select, textarea, a, summary, [tabindex], [contenteditable="true"]')
    if (pagination.page === 1 && sortState.sort_by === 'created_at' && sortState.sort_order === 'desc' && !reading) {
      usageLogs.value = res.items; pagination.total = res.total; historySnapshot.accept(res, true)
    } else {
      const latest = new Map(res.items.map(item => [item.id, item]))
      usageLogs.value = usageLogs.value.map(item => latest.get(item.id) ?? item)
      if (historySnapshot.observe(res.items[0]?.id)) newRecordsAvailable.value = true
    }
  },
})
function showLatestRecords() {
  historySnapshot.reset()
  newRecordsAvailable.value = false
  pagination.page = 1
  sortState.sort_by = 'created_at'; sortState.sort_order = 'desc'
  void loadLogs()
}
</script>

<style scoped>
.usage-page, .usage-records { display: flex; flex-direction: column; gap: var(--shell-zone-gap); }
.usage-toolbar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 16px; padding: 6px 12px 6px 6px; }
.usage-toolbar-range { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 20px; }
.usage-toolbar-range > .filter-pair { width: auto; justify-content: flex-start; }
.usage-records-bar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px; padding: 6px 12px 6px 6px; }
.usage-history-refresh { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
.usage-filter-fields {
  display: grid;
  flex: 1 1 36rem;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 136px), 1fr));
  gap: var(--filter-gap);
}
.usage-filter-fields > * { width: auto; min-width: 0; }
.usage-filter-fields > .filter-field--search { grid-column: span 2; }
.usage-trace-hint { display: inline-flex; align-items: center; gap: 6px; padding-inline: 6px; font-size: 12px; color: var(--surface-muted); }
.usage-filter-fields :where(.input, .select-trigger, .date-picker-trigger) { width: 100%; }
@media (max-width: 1023px) {
  .usage-toolbar, .usage-records-bar { padding-right: 6px; }
}
@media (max-width: 639px) {
  .usage-toolbar-range { width: 100%; padding: 0 6px 6px; }
  .usage-toolbar-range > .filter-pair { width: 100%; justify-content: space-between; }
}
</style>

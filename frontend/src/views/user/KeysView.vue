<template>
  <AppLayout appearance="user">
    <div class="keys-page" data-test="keys-page">
      <div v-if="publicSettings || inTeam" class="card keys-top">
        <EndpointStrip v-if="publicSettings" :settings="publicSettings" @check="routeCheckOpen = true" />
        <ScopeDropdown v-if="inTeam" v-model="scope" class="keys-scope" data-tour="keys-scope-switch" @change="onScopeChange" />
      </div>

      <section v-if="loadFailed" class="card keys-failed">
        <span>{{ t('keys.failedToLoad') }}</span>
        <button type="button" class="btn btn-secondary btn-sm" @click="loadApiKeys">{{ t('common.retry') }}</button>
      </section>
      <section v-else-if="!listLoaded" class="card keys-loading">
        <div v-for="index in 3" :key="index" class="gc-skeleton h-[56px] w-full"></div>
      </section>

      <!-- 一把都没有：只告诉用户还差哪一步 -->
      <section v-else-if="apiKeys.length === 0" class="card keys-start" data-test="keys-start">
        <h2>{{ t(scope === 'team' ? 'keyList.start.teamTitle' : 'keyList.start.title') }}</h2>
        <p>{{ t(scope === 'team' ? 'keyList.start.teamLead' : 'keyList.start.lead') }}</p>
        <ol>
          <li data-state="done"><Icon name="check" size="xs" :stroke-width="3" />{{ t('keyList.start.steps.route') }}</li>
          <li data-state="current"><b>2</b>{{ t('keyList.start.steps.create') }}</li>
          <li><b>3</b>{{ t('keyList.start.steps.connect') }}</li>
        </ol>
        <button v-support-readonly type="button" class="btn btn-primary keys-start-action" data-tour="keys-create-btn" data-test="keys-create" @click="showCreateModal = true">
          <Icon name="plus" size="md" />{{ t('keys.createKey') }}
        </button>
      </section>

      <section v-else class="card keys-card">
        <header class="keys-head" :class="{ 'has-platform': showPlatformFilter }">
          <h2>
            {{ t(scope === 'team' ? 'keyList.teamTitle' : 'keyList.title') }}
            <span class="gc-num" aria-live="polite">{{ filteredKeys.length === apiKeys.length ? apiKeys.length : `${filteredKeys.length} / ${apiKeys.length}` }}</span>
          </h2>
          <div class="filter-bar keys-filters">
            <label class="filter-field filter-field--search">
              <span class="sr-only">{{ t('keys.searchPlaceholder') }}</span>
              <SearchInput v-model="filterSearch" :placeholder="t('keyList.search')" />
            </label>
            <div class="filter-field">
              <Select v-model="filterStatus" :options="statusFilterOptions" :aria-label="t('common.status')" :searchable="false" data-test="keys-status" />
            </div>
            <div v-if="showPlatformFilter" class="filter-field">
              <Select v-model="platformTab" :options="platformOptions" :aria-label="t('keyConsole.list.platformTabs')" :searchable="false" data-test="keys-platform" />
            </div>
          </div>
          <div class="keys-actions">
            <ActionMenu :items="moreItems" :label="t('keyList.more')" @select="onMore" />
            <button v-support-readonly type="button" class="btn btn-primary" data-tour="keys-create-btn" data-test="keys-create" @click="showCreateModal = true">
              <Icon name="plus" size="md" />{{ t('keyList.create') }}
            </button>
          </div>
        </header>

        <div v-if="selecting" class="keys-bulk">
          <span>{{ t('keys.bulkEdit.selectedCount', { count: selectedIds.length }) }}</span>
          <button type="button" class="btn btn-primary btn-sm" :disabled="loading || selectedIds.length === 0" data-test="bulk-edit-keys" @click="showBulkEditModal = true">{{ t('keys.bulkEdit.title') }}</button>
          <button type="button" class="btn btn-secondary btn-sm" @click="stopSelecting">{{ t('keyList.bulkDone') }}</button>
        </div>

        <div class="keys-sort" role="group" :aria-label="t('keyList.sort.label')">
          <button
            v-for="column in sortColumns"
            :key="column"
            type="button"
            :data-sort="column"
            :data-order="sortBy === column ? sortOrder : undefined"
            :aria-pressed="sortBy === column"
            :aria-label="sortLabel(column)"
            @click="toggleSort(column)"
          >
            {{ t(`keyList.sort.${column}`) }}<span class="keys-arrows" aria-hidden="true"></span>
          </button>
          <span class="keys-action-label">{{ t('common.actions') }}</span>
        </div>
        <div v-if="filteredKeys.length === 0" class="keys-none">
          <p>{{ t('keyConsole.list.noMatch') }}</p>
          <button type="button" class="btn btn-secondary btn-sm" @click="clearFilters">{{ t('keyList.clearFilters') }}</button>
        </div>
        <ul v-else>
          <KeyRow
            v-for="key in pageKeys"
            :key="key.id"
            :api-key="key"
            :today="usageStats[key.id]?.today_actual_cost ?? 0"
            :usage-loading="usageLoading && !usageStats[key.id]"
            :connectable="canUseClientConfig(key) && key.status === 'active'"
            :selecting="selecting"
            :selected="selectedIds.includes(key.id)"
            @open="openDetail(key)"
            @copy="copyKey(key)"
            @connect="connectKey(key)"
            @toggle-select="toggleSelected(key.id)"
          />
        </ul>
        <Pagination v-if="filteredKeys.length > pageSize" embedded class="keys-pager" :page="page" :total="filteredKeys.length" :page-size="pageSize" @update:page="handlePageChange" @update:pageSize="handlePageSizeChange" />
      </section>
    </div>

    <!-- Create/Edit Modal; a successful create turns into the success page in place. -->
    <BaseDialog
      :show="showCreateModal || showEditModal"
      :title="createdKey ? t('keyConsole.created.title') : showEditModal ? t('keys.editKey') : t('keys.createKey')"
      width="normal"
      @close="!submitting && closeModals()"
    >
      <div class="gc-collapse" :data-open="!createdKey" :inert="!!createdKey || undefined">
        <div>
          <form v-support-readonly id="key-form" @submit.prevent="handleSubmit" @wheel.passive="blurScrollingNumber" class="space-y-5">
            <fieldset v-if="!showEditModal && routingChoice === 'fixed'" data-tour="key-form-provider">
              <legend class="input-label">{{ t('keyCreate.provider') }}</legend>
              <div class="key-providers">
                <label v-for="provider in createProviderOptions" :key="provider.value" class="key-provider" :data-on="createProvider === provider.value || undefined">
                  <input type="radio" name="key-provider" class="sr-only" :value="provider.value" :checked="createProvider === provider.value" @change="selectCreateProvider(provider.value)" />
                  <span class="key-provider-icons" aria-hidden="true">
                    <span v-for="platform in KEY_GROUP_PROVIDER_ICONS[provider.value]" :key="platform" :class="platformBadgeLightClass(platform)"><PlatformIcon :platform="platform" size="lg" /></span>
                  </span>
                  <span class="min-w-0"><b>{{ provider.label }}</b><small>{{ t(`keyCreate.hints.${provider.value}`) }}</small></span>
                </label>
              </div>
              <p v-if="groups.length === 0" class="input-hint">{{ t('common.noGroupsAvailable') }}</p>
            </fieldset>

            <RoutingPriorityPanel
              v-if="(showCreateModal || showEditModal) && formData.group_binding_mode === 'single' && formData.routing_mode === 'auto'"
              :key="showEditModal ? selectedKey?.id : 'create'"
              ref="routingPriorityPanel"
              :key-id="showEditModal ? selectedKey?.id : undefined"
              :disabled="submitting"
              :scope="scope"
            />

            <div v-if="formData.group_binding_mode !== 'single'" class="space-y-3" data-testid="aggregate-key-fields">
              <div>
                <label class="input-label" for="key-aggregate-mode">{{ t('keys.aggregateScope') }}</label>
                <Select id="key-aggregate-mode" v-model="formData.group_binding_mode" :options="aggregateModeOptions" :searchable="false" />
              </div>
              <CheckboxDropdown v-if="formData.group_binding_mode === 'custom'" v-model="formData.aggregate_group_ids" :options="aggregateGroupOptions" :label="t('keys.selectAggregateGroups')" searchable :search-placeholder="t('keys.searchGroup')">
                <template #selected="{ options }">
                  <span class="flex min-w-0 flex-wrap gap-1.5">
                    <template v-for="option in options" :key="option.value">
                      <GroupBadge
                        v-if="option.group"
                        data-testid="aggregate-selected-group"
                        class="min-w-0 max-w-full"
                        :name="option.group.name"
                        :platform="option.group.platform"
                        :subscription-type="option.group.subscription_type"
                        :rate-multiplier="option.group.rate_multiplier"
                        :user-rate-multiplier="userGroupRates[option.value]"
                        :truncate="false"
                      />
                      <span v-else class="surface-muted">{{ option.label }}</span>
                    </template>
                  </span>
                </template>
                <template #option="{ option }">
                  <GroupBadge
                    v-if="option.group"
                    data-testid="aggregate-group-option"
                    class="min-w-0 max-w-full"
                    :name="option.group.name"
                    :platform="option.group.platform"
                    :subscription-type="option.group.subscription_type"
                    :rate-multiplier="option.group.rate_multiplier"
                    :user-rate-multiplier="userGroupRates[option.value]"
                    :truncate="false"
                  />
                  <span v-else class="surface-muted">{{ option.label }}</span>
                </template>
              </CheckboxDropdown>
              <p v-if="formData.group_binding_mode === 'custom' && aggregateGroupOptions.length === 0" class="text-sm surface-muted">{{ t('common.noGroupsAvailable') }}</p>
            </div>

            <div v-else-if="formData.routing_mode === 'fixed'" data-tour="key-form-group">
              <p class="input-label">{{ t('keyCreate.group') }}</p>
              <KeyGroupChoice
                :group="chosenGroup"
                :recommended-id="showEditModal ? null : recommendation.recommend(createProvider)?.id ?? null"
                :status="chosenGroup ? recommendation.statusOf(chosenGroup.id) : null"
                :popular="chosenGroup !== null && recommendation.popular(chosenGroup.id)"
                :rate="chosenGroup ? userGroupRates[chosenGroup.id] ?? chosenGroup.rate_multiplier : 1"
                :count="formGroupOptions.length"
              >
              <Select
                :key="showEditModal ? 'edit' : createProvider"
                id="key-form-group"
                :aria-label="t('keys.groupLabel')"
                v-model="formData.group_id"
                :options="formGroupOptions"
                :placeholder="t('keys.selectGroup')"
                :empty-text="t('common.noGroupsAvailable')"
                :searchable="true"
                :search-placeholder="t('keys.searchGroup')"
                @change="groupTouched = true"
              >
                <template #selected="{ option }">
                  <GroupBadge
                    v-if="option"
                    :name="(option as unknown as GroupOption).label"
                    :show-rate="false"
                    :platform="(option as unknown as GroupOption).platform"
                    :subscription-type="(option as unknown as GroupOption).subscriptionType"
                    :rate-multiplier="(option as unknown as GroupOption).rate"
                    :user-rate-multiplier="(option as unknown as GroupOption).userRate"
                    :peak-rate-enabled="(option as unknown as GroupOption).peakRateEnabled"
                    :peak-start="(option as unknown as GroupOption).peakStart"
                    :peak-end="(option as unknown as GroupOption).peakEnd"
                    :peak-rate-multiplier="(option as unknown as GroupOption).peakRateMultiplier"
                  />
                  <span v-else class="surface-muted">{{ t('keys.selectGroup') }}</span>
                </template>
                <template #option="{ option, selected }">
                  <GroupOptionItem
                    :name="(option as unknown as GroupOption).label"
                    :platform="(option as unknown as GroupOption).platform"
                    :subscription-type="(option as unknown as GroupOption).subscriptionType"
                    :rate-multiplier="(option as unknown as GroupOption).rate"
                    :user-rate-multiplier="(option as unknown as GroupOption).userRate"
                    :peak-rate-enabled="(option as unknown as GroupOption).peakRateEnabled"
                    :peak-start="(option as unknown as GroupOption).peakStart"
                    :peak-end="(option as unknown as GroupOption).peakEnd"
                    :peak-rate-multiplier="(option as unknown as GroupOption).peakRateMultiplier"
                    :description="(option as unknown as GroupOption).description"
                    :selected="selected"
                  >
                    <template #rates><GroupRateSummary :group="quoteFor((option as unknown as GroupOption).value)" :loading="quotesLoading" :failed="quotesFailed" compact /></template>
                  </GroupOptionItem>
                </template>
              </Select>
              </KeyGroupChoice>
            </div>

            <NativeAccessFields v-if="formData.group_binding_mode === 'single' && groups.find(group => group.id === formData.group_id)?.platform === 'composite'" ref="nativeAccessFields" v-model:conversion-enabled="formData.conversion_enabled" v-model:client="formData.default_client" v-model:endpoint="formData.default_endpoint" :group-id="formData.group_id" :base-url="endpointBaseUrl" />

            <div>
              <label class="input-label">{{ t('keyCreate.name') }}</label>
              <input
                v-model="formData.name"
                type="text"
                required
                class="input"
                :placeholder="t('keys.namePlaceholder')"
                data-tour="key-form-name"
                @input="nameTouched = true"
              />
            </div>

            <div v-if="showEditModal">
              <label class="input-label">{{ t('keys.statusLabel') }}</label>
              <Select
                v-model="formData.status"
                :options="statusOptions"
                :placeholder="t('keys.selectStatus')"
              />
            </div>

            <button type="button" class="key-more" :aria-expanded="advancedOpen" data-test="key-more" @click="advancedOpen = !advancedOpen">
              <span><b>{{ t('keyCreate.more') }}</b><small>{{ t('keyCreate.moreHint') }}</small></span>
              <Icon :name="advancedOpen ? 'chevronUp' : 'chevronDown'" size="sm" />
            </button>
            <div class="gc-collapse key-advanced" :data-open="advancedOpen" :inert="!advancedOpen || undefined"><div class="space-y-5">
            <div v-if="routingChoices.length > 1">
              <label class="input-label">{{ t('keyCreate.routing') }}</label>
              <div v-segmented class="segmented inline-flex" role="radiogroup" :aria-label="t('keyCreate.routing')">
                <button v-for="choice in routingChoices" :key="choice" type="button" role="radio" class="segmented-item h-8 px-3 text-sm font-medium" :class="routingChoice === choice && 'segmented-item-active'" :aria-checked="routingChoice === choice" :data-test="`key-routing-${choice}`" @click="setRoutingChoice(choice)">{{ t(`keyCreate.routingModes.${choice}`) }}</button>
              </div>
              <p class="input-hint">{{ t(routingChoice === 'aggregate' ? 'keys.aggregateHint' : routingChoice === 'auto' ? 'keys.routingMode.autoHint' : 'keys.routingMode.fixedHint') }}</p>
            </div>
            <!-- Custom Key Section (only for create) -->
            <div v-if="!showEditModal" class="space-y-3">
              <div class="flex items-center justify-between">
                <label class="input-label mb-0">{{ t('keys.customKeyLabel') }}</label>
                <Toggle
                  v-model="formData.use_custom_key"
                />
              </div>
              <div v-if="formData.use_custom_key">
                <input
                  v-model="formData.custom_key"
                  type="text"
                  class="input font-mono"
                  :placeholder="t('keys.customKeyPlaceholder')"
                  :class="{ 'border-red-500 dark:border-red-500': customKeyError }"
                />
                <p v-if="customKeyError" class="mt-1 text-sm text-red-500">{{ customKeyError }}</p>
                <p v-else class="input-hint">{{ t('keys.customKeyHint') }}</p>
              </div>
            </div>

            <!-- IP Restriction Section -->
            <div class="space-y-3">
              <div class="flex items-center justify-between">
                <label class="input-label mb-0">{{ t('keys.ipRestriction') }}</label>
                <Toggle
                  v-model="formData.enable_ip_restriction"
                />
              </div>

              <div v-if="formData.enable_ip_restriction" class="space-y-4 pt-2">
                <div>
                  <label class="input-label">{{ t('keys.ipWhitelist') }}</label>
                  <textarea
                    v-model="formData.ip_whitelist"
                    rows="3"
                    class="input font-mono text-sm"
                    :placeholder="t('keys.ipWhitelistPlaceholder')"
                  />
                  <p class="input-hint">{{ t('keys.ipWhitelistHint') }}</p>
                </div>

                <div>
                  <label class="input-label">{{ t('keys.ipBlacklist') }}</label>
                  <textarea
                    v-model="formData.ip_blacklist"
                    rows="3"
                    class="input font-mono text-sm"
                    :placeholder="t('keys.ipBlacklistPlaceholder')"
                  />
                  <p class="input-hint">{{ t('keys.ipBlacklistHint') }}</p>
                </div>
              </div>
            </div>

            <!-- Quota Limit Section -->
            <div class="space-y-3">
              <label class="input-label" for="key-quota">{{ t('keys.quotaLimit') }} ({{ creditUnit() }})</label>
              <div class="space-y-4">
                <div>
                  <input
                    id="key-quota"
                    v-model.number="formData.quota"
                    type="number"
                    step="0.01"
                    min="0"
                    class="input"
                    :placeholder="t('keys.quotaAmountPlaceholder')"
                  />
                  <p class="input-hint">{{ t('keys.quotaAmountHint') }}</p>
                </div>

                <!-- Quota used display (only in edit mode) -->
                <div v-if="showEditModal && selectedKey && selectedKey.quota > 0">
                  <label class="input-label">{{ t('keys.quotaUsed') }}</label>
                  <div class="flex items-center gap-2">
                    <div class="flex-1 rounded-lg surface-inset px-3 py-2">
                      <span class="font-medium text-gray-900 dark:text-white">
                        {{ withCreditUnit(selectedKey.quota_used?.toFixed(4) || '0.0000') }}
                      </span>
                      <span class="mx-2 surface-muted">/</span>
                      <span class="surface-muted">
                        {{ withCreditUnit(selectedKey.quota?.toFixed(2) || '0.00') }}
                      </span>
                    </div>
                    <button v-support-readonly
                      type="button"
                      @click="confirmResetQuota"
                      class="btn btn-secondary text-sm"
                      :title="t('keys.resetQuotaUsed')"
                    >
                      {{ t('keys.reset') }}
                    </button>
                  </div>
                </div>
              </div>
            </div>

            <!-- Rate Limit Section -->
            <div class="space-y-3">
              <div class="flex items-center justify-between">
                <label class="input-label mb-0">{{ t('keys.rateLimitSection') }}</label>
                <Toggle
                  v-model="formData.enable_rate_limit"
                />
              </div>

              <div v-if="formData.enable_rate_limit" class="space-y-4 pt-2">
                <p class="input-hint -mt-2">{{ t('keys.rateLimitHint') }}</p>
                <!-- 5-Hour Limit -->
                <div>
                  <label class="input-label" for="key-rate-limit-5h">{{ t('keys.rateLimit5h') }}</label>
                  <input
                    id="key-rate-limit-5h"
                    v-model.number="formData.rate_limit_5h"
                    type="number"
                    step="0.01"
                    min="0"
                    class="input"
                    placeholder="0"
                  />
                  <!-- Usage info (edit mode only) -->
                  <div v-if="showEditModal && selectedKey && selectedKey.rate_limit_5h > 0" class="mt-2">
                    <div class="flex items-center gap-2">
                      <div class="flex-1 rounded-lg surface-inset px-3 py-2 text-sm">
                        <span :class="[
                          'font-medium',
                          selectedKey.usage_5h >= selectedKey.rate_limit_5h ? 'text-red-500' :
                          selectedKey.usage_5h >= selectedKey.rate_limit_5h * 0.8 ? 'text-yellow-500' :
                          'text-gray-900 dark:text-white'
                        ]">
                          {{ withCreditUnit(selectedKey.usage_5h?.toFixed(4) || '0.0000') }}
                        </span>
                        <span class="mx-2 surface-muted">/</span>
                        <span class="surface-muted">
                          {{ withCreditUnit(selectedKey.rate_limit_5h?.toFixed(2) || '0.00') }}
                        </span>
                      </div>
                    </div>
                    <div class="mt-1 h-1.5 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
                      <div
                        :class="[
                          'console-data-mark h-full rounded-full transition-all',
                          selectedKey.usage_5h >= selectedKey.rate_limit_5h ? 'bg-red-500' :
                          selectedKey.usage_5h >= selectedKey.rate_limit_5h * 0.8 ? 'bg-yellow-500' :
                          'bg-green-500'
                        ]"
                        :style="{ width: Math.min((selectedKey.usage_5h / selectedKey.rate_limit_5h) * 100, 100) + '%' }"
                      />
                    </div>
                  </div>
                </div>

                <!-- Daily Limit -->
                <div>
                  <label class="input-label" for="key-rate-limit-1d">{{ t('keys.rateLimit1d') }}</label>
                  <input
                    id="key-rate-limit-1d"
                    v-model.number="formData.rate_limit_1d"
                    type="number"
                    step="0.01"
                    min="0"
                    class="input"
                    placeholder="0"
                  />
                  <!-- Usage info (edit mode only) -->
                  <div v-if="showEditModal && selectedKey && selectedKey.rate_limit_1d > 0" class="mt-2">
                    <div class="flex items-center gap-2">
                      <div class="flex-1 rounded-lg surface-inset px-3 py-2 text-sm">
                        <span :class="[
                          'font-medium',
                          selectedKey.usage_1d >= selectedKey.rate_limit_1d ? 'text-red-500' :
                          selectedKey.usage_1d >= selectedKey.rate_limit_1d * 0.8 ? 'text-yellow-500' :
                          'text-gray-900 dark:text-white'
                        ]">
                          {{ withCreditUnit(selectedKey.usage_1d?.toFixed(4) || '0.0000') }}
                        </span>
                        <span class="mx-2 surface-muted">/</span>
                        <span class="surface-muted">
                          {{ withCreditUnit(selectedKey.rate_limit_1d?.toFixed(2) || '0.00') }}
                        </span>
                      </div>
                    </div>
                    <div class="mt-1 h-1.5 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
                      <div
                        :class="[
                          'console-data-mark h-full rounded-full transition-all',
                          selectedKey.usage_1d >= selectedKey.rate_limit_1d ? 'bg-red-500' :
                          selectedKey.usage_1d >= selectedKey.rate_limit_1d * 0.8 ? 'bg-yellow-500' :
                          'bg-green-500'
                        ]"
                        :style="{ width: Math.min((selectedKey.usage_1d / selectedKey.rate_limit_1d) * 100, 100) + '%' }"
                      />
                    </div>
                  </div>
                </div>

                <!-- 7-Day Limit -->
                <div>
                  <label class="input-label" for="key-rate-limit-7d">{{ t('keys.rateLimit7d') }}</label>
                  <input
                    id="key-rate-limit-7d"
                    v-model.number="formData.rate_limit_7d"
                    type="number"
                    step="0.01"
                    min="0"
                    class="input"
                    placeholder="0"
                  />
                  <!-- Usage info (edit mode only) -->
                  <div v-if="showEditModal && selectedKey && selectedKey.rate_limit_7d > 0" class="mt-2">
                    <div class="flex items-center gap-2">
                      <div class="flex-1 rounded-lg surface-inset px-3 py-2 text-sm">
                        <span :class="[
                          'font-medium',
                          selectedKey.usage_7d >= selectedKey.rate_limit_7d ? 'text-red-500' :
                          selectedKey.usage_7d >= selectedKey.rate_limit_7d * 0.8 ? 'text-yellow-500' :
                          'text-gray-900 dark:text-white'
                        ]">
                          {{ withCreditUnit(selectedKey.usage_7d?.toFixed(4) || '0.0000') }}
                        </span>
                        <span class="mx-2 surface-muted">/</span>
                        <span class="surface-muted">
                          {{ withCreditUnit(selectedKey.rate_limit_7d?.toFixed(2) || '0.00') }}
                        </span>
                      </div>
                    </div>
                    <div class="mt-1 h-1.5 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
                      <div
                        :class="[
                          'console-data-mark h-full rounded-full transition-all',
                          selectedKey.usage_7d >= selectedKey.rate_limit_7d ? 'bg-red-500' :
                          selectedKey.usage_7d >= selectedKey.rate_limit_7d * 0.8 ? 'bg-yellow-500' :
                          'bg-green-500'
                        ]"
                        :style="{ width: Math.min((selectedKey.usage_7d / selectedKey.rate_limit_7d) * 100, 100) + '%' }"
                      />
                    </div>
                  </div>
                </div>

                <div class="space-y-2 border-t pt-4" style="border-color: var(--surface-edge)">
                  <div class="flex items-center justify-between gap-3">
                    <span id="window-rpm-title" class="input-label mb-0">{{ t('keys.quotaRpm.title') }}</span>
                    <Toggle v-model="formData.enable_quota_rpm" aria-labelledby="window-rpm-title" />
                  </div>
                  <p class="input-hint">{{ t('keys.quotaRpm.hint') }}</p>
                  <div v-if="formData.enable_quota_rpm" class="flex flex-wrap items-center justify-between gap-2">
                    <label class="input-label mb-0" for="key-window-rpm">{{ t('keys.quotaRpm.limit') }}</label>
                    <input
                      id="key-window-rpm"
                      v-model.number="formData.quota_rpm_limit"
                      type="number"
                      min="1"
                      max="2147483647"
                      step="1"
                      required
                      class="input max-w-28"
                    />
                  </div>
                </div>

                <!-- Reset Rate Limit button (edit mode only) -->
                <div v-if="showEditModal && selectedKey && (selectedKey.rate_limit_5h > 0 || selectedKey.rate_limit_1d > 0 || selectedKey.rate_limit_7d > 0)">
                  <button v-support-readonly
                    type="button"
                    @click="confirmResetRateLimit"
                    class="btn btn-secondary text-sm"
                  >
                    {{ t('keys.resetRateLimitUsage') }}
                  </button>
                </div>
              </div>
            </div>

            <!-- Expiration Section -->
            <div class="space-y-3">
              <div class="flex items-center justify-between">
                <label class="input-label mb-0">{{ t('keys.expiration') }}</label>
                <Toggle
                  v-model="formData.enable_expiration"
                />
              </div>

              <div v-if="formData.enable_expiration" class="space-y-4 pt-2">
                <!-- Quick select buttons (for both create and edit mode) -->
                <div class="flex flex-wrap gap-2">
                  <button
                    v-for="days in ['7', '30', '90']"
                    :key="days"
                    type="button"
                    @click="setExpirationDays(parseInt(days))"
                    :class="[
                      'rounded-lg px-3 py-1.5 text-sm transition-colors',
                      formData.expiration_preset === days
                        ? 'bg-primary-100/[0.15] text-primary-700 dark:bg-primary-900/30 dark:text-primary-400'
                        : 'surface-inset text-gray-600 hover:surface-hover dark:surface-inset dark:text-gray-400 dark:hover:surface-hover'
                    ]"
                  >
                    {{ showEditModal ? t('keys.extendDays', { days }) : t('keys.expiresInDays', { days }) }}
                  </button>
                  <button
                    type="button"
                    @click="formData.expiration_preset = 'custom'"
                    :class="[
                      'rounded-lg px-3 py-1.5 text-sm transition-colors',
                      formData.expiration_preset === 'custom'
                        ? 'bg-primary-100/[0.15] text-primary-700 dark:bg-primary-900/30 dark:text-primary-400'
                        : 'surface-inset text-gray-600 hover:surface-hover dark:surface-inset dark:text-gray-400 dark:hover:surface-hover'
                    ]"
                  >
                    {{ t('keys.customDate') }}
                  </button>
                </div>

                <!-- Date picker (always show for precise adjustment) -->
                <div>
                  <label class="input-label">{{ t('keys.expirationDate') }}</label>
                  <DateTimePicker :aria-label="t('keys.expirationDate')"
                    v-model="formData.expiration_date"
                    type="datetime-local"
                    class="input"
                  />
                  <p class="input-hint">{{ t('keys.expirationDateHint') }}</p>
                </div>

                <!-- Current expiration display (only in edit mode) -->
                <div v-if="showEditModal && selectedKey?.expires_at" class="text-sm">
                  <span class="surface-muted">{{ t('keys.currentExpiration') }}: </span>
                  <span class="font-medium text-gray-900 dark:text-white">
                    {{ formatDateTime(selectedKey.expires_at) }}
                  </span>
                </div>
              </div>
            </div>
            </div></div>
          </form>
        </div>
      </div>
      <div class="gc-collapse" :data-open="!!createdKey">
        <div>
          <KeyCreatedPanel v-if="createdKey" :api-key="createdKey" :base-url="endpointBaseUrl" :fold="showCcs && importableKey(createdKey)" />
          <CcSwitchDownloadGuide v-if="createdKey && showCcs && importableKey(createdKey)" entry class="mt-4" data-test="key-created-ccs-download" />
        </div>
      </div>
      <template #footer>
        <div v-if="createdKey" :key="'created'" class="gc-reveal flex flex-wrap justify-end gap-3">
          <button type="button" class="btn" :class="showCcs && importableKey(createdKey) ? 'btn-secondary' : 'btn-primary'" data-test="key-created-done" @click="closeModals">{{ t('keyConsole.created.done') }}</button>
          <button v-if="showCcs && importableKey(createdKey)" type="button" class="btn btn-primary" data-test="key-created-ccs" @click="openCcSwitch(createdKey)">
            <Icon name="bolt" size="sm" />{{ t('keyConsole.ccs.oneClick') }}
          </button>
        </div>
        <div v-else class="flex justify-end gap-3">
          <button @click="closeModals" type="button" class="btn btn-secondary">
            {{ t('common.cancel') }}
          </button>
          <button v-support-readonly
            form="key-form"
            type="submit"
            :disabled="submitting"
            class="btn btn-primary"
            data-tour="key-form-submit"
          >
            <svg
              v-if="submitting"
              class="-ml-1 mr-2 h-4 w-4 animate-spin"
              fill="none"
              viewBox="0 0 24 24"
            >
              <circle
                class="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                stroke-width="4"
              ></circle>
              <path
                class="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
              ></path>
            </svg>
            {{
              submitting
                ? t('keys.saving')
                : showEditModal
                  ? t('common.update')
                  : t('common.create')
            }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <KeyDetailDialog
      :show="detailKey !== null"
      :api-key="detailKey"
      :usage="detailKey ? usageStats[detailKey.id] : undefined"
      :usage-loading="usageLoading"
      :user-rate="detailKey?.group ? userGroupRates[detailKey.group.id] ?? null : null"
      :can-configure="detailKey ? canUseClientConfig(detailKey) : false"
      :show-ccs="showCcs"
      :toggling="toggling"
      @close="detailKeyId = null"
      @copy="detailKey && copyKey(detailKey)"
      @ccswitch="detailKey && openCcSwitch(detailKey)"
      @use="detailKey && openUseKeyModal(detailKey)"
      @test="detailKey && openTestModal(detailKey)"
      @edit="detailKey && editKey(detailKey)"
      @toggle="detailKey && toggleKeyStatus(detailKey)"
      @logs="detailKey && openLogs(detailKey)"
      @delete="detailKey && confirmDelete(detailKey)"
    />

    <CcSwitchImportDialog
      :show="ccsKey !== null"
      :api-key="ccsKey"
      :base-url="endpointBaseUrl"
      :homepage="publicSettings?.api_base_url || windowOrigin"
      @close="ccsKey = null"
      @manual="ccsKey && openUseKeyModal(ccsKey)"
    />

    <BulkEditKeysModal
      :show="showBulkEditModal"
      :selected-keys="selectedApiKeys"
      :groups="groups"
      :quoted-groups="quotedGroups"
      :quotes-loading="quotesLoading"
      :quotes-failed="quotesFailed"
      @retry-quotes="refreshQuotes"
      @close="showBulkEditModal = false"
      @updated="handleBulkUpdated"
    />

    <!-- Delete Confirmation Dialog -->
    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('keys.deleteKey')"
      :message="t('keys.deleteConfirmMessage', { name: selectedKey?.name })"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="handleDelete"
      @cancel="showDeleteDialog = false"
    />

    <!-- Reset Quota Confirmation Dialog -->
    <ConfirmDialog
      :show="showResetQuotaDialog"
      :title="t('keys.resetQuotaTitle')"
      :message="t('keys.resetQuotaConfirmMessage', { name: selectedKey?.name, used: selectedKey?.quota_used?.toFixed(4) })"
      :confirm-text="t('keys.reset')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="resetQuotaUsed"
      @cancel="showResetQuotaDialog = false"
    />

    <!-- Reset Rate Limit Confirmation Dialog -->
    <ConfirmDialog
      :show="showResetRateLimitDialog"
      :title="t('keys.resetRateLimitTitle')"
      :message="t('keys.resetRateLimitConfirmMessage', { name: selectedKey?.name })"
      :confirm-text="t('keys.reset')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="resetRateLimitUsage"
      @cancel="showResetRateLimitDialog = false"
    />

    <!-- Use Key Modal -->
    <UseKeyModal
      :show="showUseKeyModal"
      :aggregate-key-id="useKey?.group_binding_mode === 'all' || useKey?.group_binding_mode === 'custom' ? useKey.id : undefined"
      :api-key="useKey?.key || ''"
      :api-key-id="useKey?.id"
      :base-url="endpointBaseUrl"
      :platform="useKey?.group?.platform || null"
      :group-id="useKey?.group_id || null"
      :conversion-enabled="useKey?.conversion_enabled || false"
      :default-client="useKey?.default_client || ''"
      :default-endpoint="useKey?.default_endpoint || ''"
      :claude-code-only="useKey?.group?.claude_code_only || false"
      :routing-mode="useKey?.routing_mode || 'fixed'"
      :allow-messages-dispatch="useKey?.group?.allow_messages_dispatch || false"
      @close="closeUseKeyModal"
    />

    <!-- Test Key Modal -->
    <KeyTestModal
      :show="showTestModal"
      :api-key="selectedTestKey"
      :base-url="endpointBaseUrl"
      @close="closeTestModal"
    />

    <RouteCheckDialog :show="routeCheckOpen" :settings="publicSettings" :has-keys="apiKeys.length > 0" @close="closeRouteCheck(false)" @confirm="closeRouteCheck(true)" />

    <SpotlightTour :open="tourOpen" :steps="tourSteps" @finish="onTourFinish" />
  </AppLayout>
</template>

<script setup lang="ts">
import { withCreditUnit, creditUnit } from '@/utils/credits'
import DateTimePicker from '@/components/common/DateTimePicker.vue'
import { useLocaleRefresh } from '@/utils/localeRefresh'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import Toggle from '@/components/common/Toggle.vue'
import { ref, computed, watch, onMounted, onScopeDispose, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useOnboardingStore } from '@/stores/onboarding'
import { useClipboard } from '@/composables/useClipboard'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { useApiEndpoint } from '@/composables/useApiEndpoint'
import RoutingPriorityPanel from '@/components/keys/RoutingPriorityPanel.vue'
import { keysAPI, authAPI, usageAPI, userGroupsAPI } from '@/api'
import AppLayout from '@/components/layout/AppLayout.vue'
import BulkEditKeysModal from '@/components/keys/BulkEditKeysModal.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import Icon from '@/components/icons/Icon.vue'
import NativeAccessFields from '@/components/keys/NativeAccessFields.vue'
import UseKeyModal from '@/components/keys/UseKeyModal.vue'
import KeyTestModal from '@/components/keys/KeyTestModal.vue'
import CheckboxDropdown from '@/components/common/CheckboxDropdown.vue'
import ActionMenu, { type ActionMenuItem } from '@/components/common/ActionMenu.vue'
import EndpointStrip from '@/components/keys/EndpointStrip.vue'
import KeyDetailDialog from '@/components/keys/KeyDetailDialog.vue'
import KeyGroupChoice from '@/components/keys/KeyGroupChoice.vue'
import KeyRow from '@/components/keys/KeyRow.vue'
import RouteCheckDialog from '@/components/keys/RouteCheckDialog.vue'
import KeyCreatedPanel from '@/components/keys/KeyCreatedPanel.vue'
import CcSwitchImportDialog from '@/components/keys/CcSwitchImportDialog.vue'
import CcSwitchDownloadGuide from '@/components/keys/CcSwitchDownloadGuide.vue'
import SpotlightTour, { type TourStep } from '@/components/gotocc/onboarding/SpotlightTour.vue'
import { ccSwitchApp, ccSwitchProtocolIssue, defaultCcSwitchAppId } from '@/utils/ccswitchImport'
import { useAuthStore } from '@/stores/auth'
import keyConsole from '../../../../key-console.json'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupOptionItem from '@/components/common/GroupOptionItem.vue'
import GroupRateSummary from '@/components/keys/GroupRateSummary.vue'
import { vSegmented } from '@/components/gotocc/vSegmented'
import { useGroupRateQuotes } from '@/composables/useGroupRateQuotes'
import { useQuoteRefresh } from '@/composables/useQuoteRefresh'
import { useGroupRecommendation } from '@/composables/useGroupRecommendation'
import { teamAPI } from '@/api/team'
import { adminSupportContext } from '@/utils/adminSupportContext'
import type { ApiKey, ApiKeyRoutingMode, Group, PublicSettings, SubscriptionType, GroupPlatform, UpdateApiKeyRequest } from '@/types'
import ScopeDropdown, { type DataScope } from '@/components/team/ScopeDropdown.vue'
import type { BatchApiKeyUsageStats } from '@/api/usage'
import { formatDateTime } from '@/utils/format'
import { extractI18nErrorMessage } from '@/utils/apiError'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { platformBadgeLightClass, platformLabel } from '@/utils/platformColors'
import { KEY_GROUP_PROVIDERS, KEY_GROUP_PROVIDER_ICONS, getKeyGroupProvider, type KeyGroupProvider } from '@/utils/keyGroupProviders'

const routingPriorityPanel = ref<InstanceType<typeof RoutingPriorityPanel> | null>(null)
const createdKeyForRetry = ref<ApiKey | null>(null)

const { t, locale } = useI18n()

// Helper to format date for datetime-local input
const formatDateTimeLocal = (isoDate: string): string => {
  const date = new Date(isoDate)
  const pad = (n: number) => n.toString().padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

interface GroupOption {
  value: number
  label: string
  description: string | null
  rate: number
  userRate: number | null
  peakRateEnabled: boolean
  peakStart: string
  peakEnd: string
  peakRateMultiplier: number
  subscriptionType: SubscriptionType
  platform: GroupPlatform
}

const appStore = useAppStore()
const route = useRoute()
const router = useRouter()
const scope = ref<DataScope>(route.query.scope === 'team' ? 'team' : 'personal')
const onboardingStore = useOnboardingStore()
const { copyToClipboard: clipboardCopy } = useClipboard()
const { groups: quotedGroups, loading: quotesLoading, failed: quotesFailed, refresh: refreshQuotes } = useGroupRateQuotes(() => scope.value)
const quoteFor = (id: number | null) => quotedGroups.value.find(group => group.id === id)
useQuoteRefresh(refreshQuotes)

const publicSettings = ref<PublicSettings | null>(null)
const teamFeatureEnabled = computed(() => publicSettings.value?.team_enabled !== false)
/** 在团队里的人才需要个人 / 团队切换。 */
const inTeam = ref(false)
const showCcs = computed(() => !publicSettings.value?.hide_ccs_import_button)
const windowOrigin = window.location.origin
// Every Base URL shown or copied on this page follows the route chosen in the route dialog.
const { baseUrl: endpointBaseUrl, endpoints } = useApiEndpoint(publicSettings)

// ==================== Key list ====================
// The whole scope is loaded once (the API allows 1000 per page) so platform tabs,
// search, status and paging switch instantly on the client.
const KEY_LIST_LIMIT = 1000
// /usage/dashboard/api-keys-usage 每次最多接受 100 个 ID。
const USAGE_BATCH_SIZE = 100

const apiKeys = ref<ApiKey[]>([])
const groups = ref<Group[]>([])
const loading = ref(false)
const listLoaded = ref(false)
const loadFailed = ref(false)
const submitting = ref(false)
const toggling = ref(false)
const usageStats = ref<Record<string, BatchApiKeyUsageStats>>({})
const usageLoading = ref(false)
const userGroupRates = ref<Record<number, number>>({})
let abortController: AbortController | null = null
onScopeDispose(() => abortController?.abort())

const filterSearch = ref('')
const filterStatus = ref('')
const platformTab = ref('all')
const page = ref(1)
const pageSize = ref(getPersistedPageSize())
const sortColumns = ['name', 'created', 'recent', 'today'] as const
type SortColumn = typeof sortColumns[number]
const sortBy = ref<SortColumn>('recent')
const sortOrder = ref<'asc' | 'desc'>('desc')
const nameCollator = computed(() => new Intl.Collator(locale.value, { numeric: true, sensitivity: 'base' }))

function toggleSort(column: SortColumn) {
  if (sortBy.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortBy.value = column
    sortOrder.value = column === 'name' ? 'asc' : 'desc'
  }
}

function sortLabel(column: SortColumn) {
  const label = t(`keyList.sort.${column}`)
  return sortBy.value === column ? t(`keyList.sort.${sortOrder.value}`, { label }) : label
}

const isAggregate = (key: ApiKey) => key.group_binding_mode === 'all' || key.group_binding_mode === 'custom'
const isAutoRouting = (key: Pick<ApiKey, 'routing_mode'> | null | undefined) => key?.routing_mode === 'auto'
const keyCategory = (key: ApiKey): string =>
  isAggregate(key) ? 'aggregate' : isAutoRouting(key) ? 'auto' : key.group?.platform ?? 'none'
// 搜索和状态始终可用，只有平台筛选沿用数量门槛。
const showPlatformFilter = computed(() => apiKeys.value.length >= keyConsole.list.filters_from)

const platformOptions = computed(() => {
  const counts = new Map<string, number>()
  for (const key of apiKeys.value) counts.set(keyCategory(key), (counts.get(keyCategory(key)) ?? 0) + 1)
  const label = (id: string) =>
    id === 'aggregate' ? t('keyConsole.list.aggregate')
      : id === 'auto' ? t('keys.routingMode.auto')
        : id === 'none' ? t('keys.noGroup')
          : platformLabel(id)
  return [
    { value: 'all', label: t('keyList.allPlatforms') },
    ...[...counts.entries()]
      .sort((a, b) => b[1] - a[1] || label(a[0]).localeCompare(label(b[0])))
      .map(([id, count]) => ({ value: id, label: `${label(id)} · ${count}` }))
  ]
})

const filteredKeys = computed(() => {
  const query = filterSearch.value.trim().toLowerCase()
  const list = apiKeys.value.filter(key =>
    (platformTab.value === 'all' || keyCategory(key) === platformTab.value) &&
    (!filterStatus.value || key.status === filterStatus.value) &&
    (!query || key.name.toLowerCase().includes(query) || key.key.toLowerCase().includes(query) || (key.group?.name.toLowerCase().includes(query) ?? false))
  )
  const direction = sortOrder.value === 'asc' ? 1 : -1
  const byName = (a: ApiKey, b: ApiKey) => nameCollator.value.compare(a.name, b.name) || a.id - b.id
  const today = (key: ApiKey) => usageStats.value[key.id]?.today_actual_cost ?? 0
  return list.sort((a, b) => {
    let delta: number
    switch (sortBy.value) {
      case 'name':
        return direction * byName(a, b)
      case 'created':
        delta = Date.parse(a.created_at) - Date.parse(b.created_at) || a.id - b.id
        break
      case 'today':
        delta = today(a) - today(b)
        break
      case 'recent':
        // 从未使用的密钥在两个方向上都放在有记录的密钥之后。
        if (!a.last_used_at) return b.last_used_at ? 1 : byName(a, b)
        if (!b.last_used_at) return -1
        delta = Date.parse(a.last_used_at) - Date.parse(b.last_used_at)
    }
    return direction * delta || byName(a, b)
  })
})

const pageKeys = computed(() => filteredKeys.value.slice((page.value - 1) * pageSize.value, page.value * pageSize.value))

const statusFilterOptions = computed(() => [
  { value: '', label: t('keys.allStatus') },
  { value: 'active', label: t('keys.status.active') },
  { value: 'inactive', label: t('keys.status.inactive') },
  { value: 'disabled', label: t('keys.status.disabled') },
  { value: 'quota_exhausted', label: t('keys.status.quota_exhausted') },
  { value: 'expired', label: t('keys.status.expired') }
])

function clearFilters() {
  filterSearch.value = ''
  filterStatus.value = ''
  platformTab.value = 'all'
}

watch([filterSearch, filterStatus, platformTab, sortBy, sortOrder], () => {
  selectedIds.value = []
  page.value = 1
})

const handlePageChange = (value: number) => {
  selectedIds.value = []
  page.value = value
}

const handlePageSizeChange = (value: number) => {
  selectedIds.value = []
  pageSize.value = value
  page.value = 1
}

// ==================== Selection & bulk edit ====================
const selectedIds = ref<number[]>([])
const showBulkEditModal = ref(false)
const selectedApiKeys = computed(() => apiKeys.value.filter((key) => selectedIds.value.includes(key.id)))

const selecting = ref(false)
const toggleSelected = (id: number) => {
  selectedIds.value = selectedIds.value.includes(id) ? selectedIds.value.filter(item => item !== id) : [...selectedIds.value, id]
}
const stopSelecting = () => {
  selecting.value = false
  selectedIds.value = []
}

const moreItems = computed<ActionMenuItem[]>(() => [
  { key: 'bulk', label: t('keyList.bulk'), icon: 'edit', mutates: true },
  { key: 'tour', label: t('keyList.tour'), icon: 'play' }
])
const onMore = (key: string) => {
  if (key === 'bulk') selecting.value = true
  if (key === 'tour') tourOpen.value = true
}

const handleBulkUpdated = (succeededIds: number[]) => {
  const succeeded = new Set(succeededIds)
  selectedIds.value = selectedIds.value.filter((id) => !succeeded.has(id))
  loadApiKeys()
}

// ==================== Dialog state ====================
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showDeleteDialog = ref(false)
const showResetQuotaDialog = ref(false)
const showResetRateLimitDialog = ref(false)
const showUseKeyModal = ref(false)
const showTestModal = ref(false)
const selectedKey = ref<ApiKey | null>(null)
const useKey = ref<ApiKey | null>(null)
const selectedTestKey = ref<ApiKey | null>(null)
const detailKeyId = ref<number | null>(null)
const detailKey = computed(() => apiKeys.value.find(key => key.id === detailKeyId.value) ?? null)
const ccsKey = ref<ApiKey | null>(null)
const createdKey = ref<ApiKey | null>(null)
const editingAggregateGroupIDs = ref<number[]>([])
let keyEditRequestID = 0

const canUseClientConfig = (key: ApiKey) => {
  const isTeamKey = key.scope === 'team' || key.team_id != null
  return scope.value === 'team' ? isTeamKey : !isTeamKey
}

const clientConfigKeys = computed(() => apiKeys.value.filter(canUseClientConfig))

const openDetail = (key: ApiKey) => {
  detailKeyId.value = key.id
}

const copyKey = (key: ApiKey) => {
  void clipboardCopy(key.key, t('keys.copied'))
}

const openCcSwitch = (key: ApiKey) => {
  detailKeyId.value = null
  closeModals()
  ccsKey.value = key
}

/** 接入：能一键导入的走 CC Switch，其余看配置说明。 */
const connectKey = (key: ApiKey) => {
  if (showCcs.value && importableKey(key)) openCcSwitch(key)
  else openUseKeyModal(key)
}

const openLogs = (key: ApiKey) => {
  void router.push({ path: '/usage', query: { api_key_id: String(key.id) } })
}

const nativeAccessFields = ref<InstanceType<typeof NativeAccessFields> | null>(null)
const emptyForm = () => ({
  group_binding_mode: 'single' as 'single' | 'all' | 'custom',
  aggregate_group_ids: [] as number[],
  name: '',
  conversion_enabled: false,
  default_client: '',
  default_endpoint: '',
  group_id: null as number | null,
  routing_mode: 'fixed' as ApiKeyRoutingMode,
  status: 'active' as 'active' | 'inactive',
  use_custom_key: false,
  custom_key: '',
  enable_ip_restriction: false,
  ip_whitelist: '',
  ip_blacklist: '',
  // Quota settings (empty = unlimited)
  quota: null as number | null,
  enable_quota_rpm: false,
  quota_rpm_limit: keyConsole.window_rpm_default,
  // Rate limit settings
  enable_rate_limit: false,
  rate_limit_5h: null as number | null,
  rate_limit_1d: null as number | null,
  rate_limit_7d: null as number | null,
  enable_expiration: false,
  expiration_preset: '30' as '7' | '30' | '90' | 'custom',
  expiration_date: ''
})
const formData = ref(emptyForm())

// 自定义Key验证
const customKeyError = computed(() => {
  if (!formData.value.use_custom_key || !formData.value.custom_key) {
    return ''
  }
  const key = formData.value.custom_key
  if (key.length < 16) {
    return t('keys.customKeyTooShort')
  }
  // 检查字符：只允许字母、数字、下划线、连字符
  if (!/^[a-zA-Z0-9_-]+$/.test(key)) {
    return t('keys.customKeyInvalidChars')
  }
  return ''
})

const statusOptions = computed(() => [
  { value: 'active', label: t('common.active') },
  { value: 'inactive', label: t('common.inactive') }
])

const shouldSubmitEditStatus = (key: ApiKey, status: 'active' | 'inactive') => {
  if (key.status === 'disabled' || key.status === 'quota_exhausted' || key.status === 'expired') {
    return status === 'active'
  }
  return true
}

// Convert groups to Select options format with rate multiplier and subscription type
const groupOptions = computed(() =>
  groups.value.map((group) => ({
    value: group.id,
    label: group.name,
    description: group.description,
    rate: group.rate_multiplier,
    userRate: userGroupRates.value[group.id] ?? null,
    peakRateEnabled: group.peak_rate_enabled,
    peakStart: group.peak_start,
    peakEnd: group.peak_end,
    peakRateMultiplier: group.peak_rate_multiplier,
    subscriptionType: group.subscription_type,
    platform: group.platform
  }))
)

const aggregateModeOptions = computed(() => [
  { value: 'all', label: t('keys.aggregateAll') },
  { value: 'custom', label: t('keys.aggregateCustom') }
])
const aggregateGroupOptions = computed(() => {
  const options: { value: number; label: string; group?: Group }[] = groups.value
    .filter(group => group.platform !== 'composite' && group.subscription_type === 'standard')
    .map(group => ({ value: group.id, label: `${group.name} · ×${userGroupRates.value[group.id] ?? group.rate_multiplier}`, group }))
  for (const id of formData.value.aggregate_group_ids) {
    if (!options.some(option => option.value === id)) options.push({ value: id, label: t('keys.aggregateUnavailable', { id }) })
  }
  return options
})
const recommendation = useGroupRecommendation(groups)
const createProvider = ref<KeyGroupProvider>('openai')
// 用户自己动过的就不再替他改。
const providerTouched = ref(false)
const groupTouched = ref(false)
const nameTouched = ref(false)
const advancedOpen = ref(false)

const createProviderOptions = computed(() => KEY_GROUP_PROVIDERS
  .filter(value => groups.value.some(group => getKeyGroupProvider(group.platform) === value))
  .map(value => ({ value, label: t(`keyCreate.providers.${value}`) })))

const formGroupOptions = computed(() => showEditModal.value
  ? groupOptions.value
  : groupOptions.value.filter((group) => getKeyGroupProvider(group.platform) === createProvider.value)
)
const chosenGroup = computed(() => groups.value.find(group => group.id === formData.value.group_id) ?? null)

const suggestName = () => {
  const base = t('keyCreate.defaultName', { provider: t(`keyCreate.providers.${createProvider.value}`) })
  const names = new Set(apiKeys.value.map(key => key.name))
  let name = base
  for (let index = 2; names.has(name); index++) name = `${base} ${index}`
  return name
}

const fillRecommended = () => {
  if (!providerTouched.value && !groupTouched.value) {
    createProvider.value = recommendation.topProvider.value ?? createProvider.value
  }
  if (!groupTouched.value) formData.value.group_id = recommendation.recommend(createProvider.value)?.id ?? null
  if (!nameTouched.value) formData.value.name = suggestName()
}

const selectCreateProvider = (provider: KeyGroupProvider) => {
  providerTouched.value = true
  groupTouched.value = false
  createProvider.value = provider
  fillRecommended()
}

// 打开时填好推荐；分组或状态晚到时补填，不覆盖用户已经改过的。
watch(showCreateModal, (open) => {
  if (!open) return
  providerTouched.value = groupTouched.value = nameTouched.value = advancedOpen.value = false
  fillRecommended()
})
watch([groups, recommendation.loaded], () => {
  if (showCreateModal.value && !createdKey.value && routingChoice.value === 'fixed') fillRecommended()
})

type RoutingChoice = 'fixed' | 'auto' | 'aggregate'
const routingChoice = computed<RoutingChoice>(() => formData.value.group_binding_mode !== 'single' ? 'aggregate' : formData.value.routing_mode)
const routingChoices = computed<RoutingChoice[]>(() => {
  if (!showEditModal.value) return ['fixed', 'auto', 'aggregate']
  return routingChoice.value === 'aggregate' ? [] : ['fixed', 'auto']
})
const setRoutingChoice = (choice: RoutingChoice) => {
  if (submitting.value) return
  formData.value.group_binding_mode = choice === 'aggregate' ? 'all' : 'single'
  formData.value.routing_mode = choice === 'auto' ? 'auto' : 'fixed'
  if (choice !== 'fixed') formData.value.group_id = null
  else if (showCreateModal.value) fillRecommended()
}

const isAbortError = (error: unknown) => {
  if (!error || typeof error !== 'object') return false
  const { name, code } = error as { name?: string; code?: string }
  return name === 'AbortError' || code === 'ERR_CANCELED'
}

// ==================== Loading ====================
const loadApiKeys = async () => {
  abortController?.abort()
  const controller = new AbortController()
  abortController = controller
  const { signal } = controller
  loading.value = true
  try {
    const params = { scope: scope.value, sort_by: 'name', sort_order: 'asc' as const }
    const { items, pages: serverPages } = await keysAPI.list(1, KEY_LIST_LIMIT, params, { signal })
    for (let p = 2; p <= serverPages && !signal.aborted; p++) {
      const next = await keysAPI.list(p, KEY_LIST_LIMIT, params, { signal })
      items.push(...next.items)
    }
    if (signal.aborted) return
    apiKeys.value = items
    selectedIds.value = selectedIds.value.filter(id => apiKeys.value.some(key => key.id === id))
    if (!showPlatformFilter.value || !platformOptions.value.some(option => option.value === platformTab.value)) platformTab.value = 'all'
    loadFailed.value = false
    listLoaded.value = true
    const pages = Math.max(Math.ceil(filteredKeys.value.length / pageSize.value), 1)
    if (page.value > pages) page.value = pages

    // 用量统计要聚合 30 天的 usage_logs，可能比列表慢很多：不阻塞列表渲染，单独加载
    usageLoading.value = items.length > 0
    if (items.length > 0) {
      void loadUsageStats(items.map((k) => k.id), signal)
    }
  } catch (error) {
    if (isAbortError(error)) {
      return
    }
    loadFailed.value = !listLoaded.value
    appStore.showError(t('keys.failedToLoad'))
  } finally {
    if (abortController === controller) {
      loading.value = false
    }
  }
}

let groupsRequest = 0
const loadUsageStats = async (keyIds: number[], signal: AbortSignal) => {
  try {
    const stats: Record<number, BatchApiKeyUsageStats> = {}
    for (let i = 0; i < keyIds.length; i += USAGE_BATCH_SIZE) {
      const batch = await usageAPI.getDashboardApiKeysUsage(keyIds.slice(i, i + USAGE_BATCH_SIZE), { signal })
      if (signal.aborted) return
      Object.assign(stats, batch.stats)
    }
    usageStats.value = stats
  } catch (e) {
    if (!isAbortError(e)) {
      console.error('Failed to load usage stats:', e)
    }
  } finally {
    if (!signal.aborted) {
      usageLoading.value = false
    }
  }
}

const loadTeamMembership = async () => {
  if (!teamFeatureEnabled.value) return false
  try {
    await teamAPI.current()
    inTeam.value = true
    return true
  } catch (error) {
    if ((error as { status?: number }).status === 404) return false
    console.error('Failed to load team:', error)
  }
}

const loadGroups = async () => {
  const request = ++groupsRequest
  try {
    const result = await userGroupsAPI.getAvailable(scope.value)
    if (request === groupsRequest) groups.value = result
  } catch (error) {
    console.error('Failed to load groups:', error)
  }
}

const loadUserGroupRates = async () => {
  try {
    const requestedScope = scope.value
    const rates = await userGroupsAPI.getUserGroupRates(requestedScope)
    if (requestedScope === scope.value) userGroupRates.value = rates
  } catch (error) {
    console.error('Failed to load user group rates:', error)
  }
}

const loadPublicSettings = async () => {
  try {
    publicSettings.value = await authAPI.getPublicSettings()
  } catch (error) {
    console.error('Failed to load public settings:', error)
  }
}

// ==================== Client config, test ====================
const openUseKeyModal = (key: ApiKey) => {
  if (!canUseClientConfig(key)) return
  detailKeyId.value = null
  ccsKey.value = null
  useKey.value = key
  showUseKeyModal.value = true
}

const closeUseKeyModal = () => {
  showUseKeyModal.value = false
  useKey.value = null
}

const openTestModal = (key: ApiKey) => {
  detailKeyId.value = null
  selectedTestKey.value = key
  showTestModal.value = true
}

const closeTestModal = () => {
  showTestModal.value = false
  selectedTestKey.value = null
}

// ==================== Edit, status, delete ====================
const editKey = async (key: ApiKey) => {
  detailKeyId.value = null
  const requestID = ++keyEditRequestID
  selectedKey.value = key
  // The list hides groups the user can no longer use, but the stored aggregate
  // scope must survive an unrelated edit; read it from the key detail.
  let storedAggregateGroupIDs = [...(key.aggregate_group_ids || [])]
  if (key.group_binding_mode === 'custom') {
    try {
      const detail = await keysAPI.getById(key.id)
      storedAggregateGroupIDs = [...(detail.aggregate_group_ids || storedAggregateGroupIDs)]
    } catch (error) {
      if (requestID !== keyEditRequestID) return
      console.error('Error loading API key detail:', error)
      appStore.showError(t('keys.failedToLoad'))
      selectedKey.value = null
      return
    }
  }
  if (requestID !== keyEditRequestID) return
  editingAggregateGroupIDs.value = [...storedAggregateGroupIDs]
  const hasIPRestriction = (key.ip_whitelist?.length > 0) || (key.ip_blacklist?.length > 0)
  const hasExpiration = !!key.expires_at
  formData.value = {
    group_binding_mode: key.group_binding_mode || 'single',
    aggregate_group_ids: storedAggregateGroupIDs,
    name: key.name,
    conversion_enabled: key.conversion_enabled || false,
    default_client: key.default_client || '',
    default_endpoint: key.default_endpoint || '',
    group_id: key.group_id,
    routing_mode: isAutoRouting(key) ? 'auto' : 'fixed',
    status: key.status === 'active' ? 'active' : 'inactive',
    use_custom_key: false,
    custom_key: '',
    enable_ip_restriction: hasIPRestriction,
    ip_whitelist: (key.ip_whitelist || []).join('\n'),
    ip_blacklist: (key.ip_blacklist || []).join('\n'),
    quota: key.quota > 0 ? key.quota : null,
    enable_quota_rpm: key.quota_rpm_enabled === true,
    quota_rpm_limit: key.quota_rpm_limit || keyConsole.window_rpm_default,
    enable_rate_limit: (key.rate_limit_5h > 0) || (key.rate_limit_1d > 0) || (key.rate_limit_7d > 0),
    rate_limit_5h: key.rate_limit_5h || null,
    rate_limit_1d: key.rate_limit_1d || null,
    rate_limit_7d: key.rate_limit_7d || null,
    enable_expiration: hasExpiration,
    expiration_preset: 'custom',
    expiration_date: key.expires_at ? formatDateTimeLocal(key.expires_at) : ''
  }
  // 设过的项直接摊开，免得以为没生效。
  advancedOpen.value = hasIPRestriction || hasExpiration || key.quota > 0 || formData.value.enable_rate_limit || isAutoRouting(key)
  showEditModal.value = true
}

const toggleKeyStatus = async (key: ApiKey) => {
  const newStatus = key.status === 'active' ? 'inactive' : 'active'
  toggling.value = true
  try {
    await keysAPI.toggleStatus(key.id, newStatus)
    appStore.showSuccess(
      newStatus === 'active' ? t('keys.keyEnabledSuccess') : t('keys.keyDisabledSuccess')
    )
    await loadApiKeys()
  } catch (error) {
    appStore.showError(t('keys.failedToUpdateStatus'))
  } finally {
    toggling.value = false
  }
}

const confirmDelete = (key: ApiKey) => {
  selectedKey.value = key
  showDeleteDialog.value = true
}

// Scrolling the modal over a focused amount must not step its value.
function blurScrollingNumber({ target }: WheelEvent) {
  if (target instanceof HTMLInputElement && target.type === 'number' && target === document.activeElement) {
    target.blur()
  }
}

const handleSubmit = async () => {
  if (submitting.value) return
  if (nativeAccessFields.value && !nativeAccessFields.value.validate()) return
  if (formData.value.routing_mode === 'auto' && routingPriorityPanel.value?.validate?.() === false) return
  // Fixed routing keeps the existing group requirement. Auto routing uses the
  // explicit null/group contract and lets the server resolve a group per request.
  if (formData.value.group_binding_mode === 'single' && formData.value.routing_mode === 'fixed' && formData.value.group_id === null) {
    appStore.showError(t('keys.groupRequired'))
    return
  }

  if (formData.value.group_binding_mode === 'custom' && formData.value.aggregate_group_ids.length === 0) {
    appStore.showError(t('keys.aggregateGroupsRequired'))
    return
  }

  // Validate custom key if enabled
  if (!showEditModal.value && formData.value.use_custom_key) {
    if (!formData.value.custom_key) {
      appStore.showError(t('keys.customKeyRequired'))
      return
    }
    if (customKeyError.value) {
      appStore.showError(customKeyError.value)
      return
    }
  }

  // Parse IP lists only if IP restriction is enabled
  const parseIPList = (text: string): string[] =>
    text.split('\n').map(ip => ip.trim()).filter(ip => ip.length > 0)
  const ipWhitelist = formData.value.enable_ip_restriction ? parseIPList(formData.value.ip_whitelist) : []
  const ipBlacklist = formData.value.enable_ip_restriction ? parseIPList(formData.value.ip_blacklist) : []

  // Calculate quota value (null/empty/0 = unlimited, stored as 0)
  const quota = formData.value.quota && formData.value.quota > 0 ? formData.value.quota : 0

  // Calculate expiration
  let expiresInDays: number | undefined
  let expiresAt: string | null | undefined
  if (formData.value.enable_expiration && formData.value.expiration_date) {
    if (!showEditModal.value) {
      // Create mode: calculate days from date
      const expDate = new Date(formData.value.expiration_date)
      const now = new Date()
      const diffDays = Math.ceil((expDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
      expiresInDays = diffDays > 0 ? diffDays : 1
    } else {
      // Edit mode: use custom date directly
      expiresAt = new Date(formData.value.expiration_date).toISOString()
    }
  } else if (showEditModal.value) {
    // Edit mode: if expiration disabled or date cleared, send empty string to clear
    expiresAt = ''
  }

  // Calculate rate limit values (send 0 when toggle is off)
  const { enable_rate_limit: windowsEnabled, enable_quota_rpm, quota_rpm_limit } = formData.value
  const quotaRpmEnabled = windowsEnabled && enable_quota_rpm
  const rateLimitData = {
    rate_limit_5h: windowsEnabled ? formData.value.rate_limit_5h || 0 : 0,
    rate_limit_1d: windowsEnabled ? formData.value.rate_limit_1d || 0 : 0,
    rate_limit_7d: windowsEnabled ? formData.value.rate_limit_7d || 0 : 0,
    quota_rpm_enabled: quotaRpmEnabled,
    quota_rpm_limit: quotaRpmEnabled ? quota_rpm_limit : 0,
  }
  if (quotaRpmEnabled && ![rateLimitData.rate_limit_5h, rateLimitData.rate_limit_1d, rateLimitData.rate_limit_7d].some(v => v > 0)) {
    appStore.showError(t('keys.quotaRpm.windowRequired'))
    return
  }

  submitting.value = true
  let keyFieldsSaved = false
  try {
    const groupID = formData.value.routing_mode === 'auto' ? null : formData.value.group_id
    const targetKey = showEditModal.value ? selectedKey.value : createdKeyForRetry.value
    if (targetKey) {
      const mode = formData.value.group_binding_mode
      const originalIDs = showEditModal.value ? editingAggregateGroupIDs.value : (targetKey.aggregate_group_ids || [])
      const currentIDs = mode === 'custom' ? formData.value.aggregate_group_ids : []
      const bindingChanged = mode !== (targetKey.group_binding_mode || 'single') ||
        (mode === 'custom' && (currentIDs.length !== originalIDs.length || currentIDs.some(id => !originalIDs.includes(id))))
      const updates: UpdateApiKeyRequest = {
        ...(mode !== 'single' && bindingChanged ? { group_binding_mode: mode, aggregate_group_ids: currentIDs } : {}),
        name: formData.value.name,
        group_id: groupID,
        routing_mode: formData.value.routing_mode,
        conversion_enabled: groups.value.find(group => group.id === formData.value.group_id)?.platform === 'composite' && formData.value.conversion_enabled,
        default_client: formData.value.default_client,
        default_endpoint: formData.value.default_endpoint,
        ip_whitelist: ipWhitelist,
        ip_blacklist: ipBlacklist,
        quota: quota,
        expires_at: expiresAt,
        ...rateLimitData,
      }
      if (shouldSubmitEditStatus(targetKey, formData.value.status)) {
        updates.status = formData.value.status
      }
      await keysAPI.update(targetKey.id, updates)
      keyFieldsSaved = true
      if (formData.value.routing_mode === 'auto') await routingPriorityPanel.value?.save?.(targetKey.id)
      appStore.showSuccess(t('keys.keyUpdatedSuccess'))
      closeModals()
    } else {
      const customKey = formData.value.use_custom_key ? formData.value.custom_key : undefined
      const created = await keysAPI.create(
        formData.value.name,
        groupID,
        customKey,
        ipWhitelist,
        ipBlacklist,
        quota,
        expiresInDays,
        rateLimitData,
        scope.value,
        formData.value.routing_mode,
        { conversion_enabled: groups.value.find(group => group.id === formData.value.group_id)?.platform === 'composite' && formData.value.conversion_enabled, default_client: formData.value.default_client, default_endpoint: formData.value.default_endpoint },
        formData.value.group_binding_mode !== 'single' ? { group_binding_mode: formData.value.group_binding_mode, aggregate_group_ids: formData.value.group_binding_mode === 'custom' ? formData.value.aggregate_group_ids : [] } : undefined
      )
      keyFieldsSaved = true
      createdKeyForRetry.value = created
      if (formData.value.routing_mode === 'auto') await routingPriorityPanel.value?.save?.(created.id)
      // Only advance tour if active, on submit step, and creation succeeded
      if (onboardingStore.isCurrentStep('[data-tour="key-form-submit"]')) {
        onboardingStore.nextStep(500)
      }
      // The dialog turns into the success page in place.
      createdKey.value = { ...created, group: created.group ?? groups.value.find(group => group.id === created.group_id) }
    }
    loadApiKeys()
  } catch (error: unknown) {
    if (keyFieldsSaved) void loadApiKeys()
    appStore.showError(extractI18nErrorMessage(error, t, 'keys.errors', t('keys.failedToSave')))
    // Don't advance tour on error
  } finally {
    submitting.value = false
  }
}

const onScopeChange = async () => {
  closeUseKeyModal()
  stopSelecting()
  abortController?.abort()
  listLoaded.value = false
  loadFailed.value = false
  ++groupsRequest
  groups.value = []
  userGroupRates.value = {}
  usageStats.value = {}
  detailKeyId.value = null
  ccsKey.value = null
  page.value = 1
  clearFilters()
  await router.replace({ query: { ...route.query, scope: scope.value } })
  await Promise.all([loadApiKeys(), loadGroups(), loadUserGroupRates(), refreshQuotes()])
}

/**
 * 处理删除 API Key 的操作
 * 优化：错误处理改进，优先显示后端返回的具体错误消息（如权限不足等），
 * 若后端未返回消息则显示默认的国际化文本
 */
const handleDelete = async () => {
  if (!selectedKey.value) return

  try {
    await keysAPI.delete(selectedKey.value.id)
    appStore.showSuccess(t('keys.keyDeletedSuccess'))
    showDeleteDialog.value = false
    if (detailKeyId.value === selectedKey.value.id) detailKeyId.value = null
    loadApiKeys()
  } catch (error: any) {
    // 优先使用后端返回的错误消息，提供更具体的错误信息给用户
    const errorMsg = error?.message || t('keys.failedToDelete')
    appStore.showError(errorMsg)
  }
}

const closeModals = () => {
  createdKeyForRetry.value = null
  createdKey.value = null
  keyEditRequestID++
  showCreateModal.value = false
  showEditModal.value = false
  selectedKey.value = null
  formData.value = emptyForm()
}

// Show reset quota confirmation dialog
const confirmResetQuota = () => {
  showResetQuotaDialog.value = true
}

// Set expiration date based on quick select days
const setExpirationDays = (days: number) => {
  formData.value.expiration_preset = days.toString() as '7' | '30' | '90'
  const expDate = new Date()
  expDate.setDate(expDate.getDate() + days)
  formData.value.expiration_date = formatDateTimeLocal(expDate.toISOString())
}

// Reset quota used for an API key
const resetQuotaUsed = async () => {
  const key = selectedKey.value
  if (!key) return
  showResetQuotaDialog.value = false
  try {
    const updatedKey = await keysAPI.update(key.id, { reset_quota: true })
    appStore.showSuccess(t('keys.quotaResetSuccess'))
    key.quota_used = updatedKey.quota_used
    if (key.status !== updatedKey.status) {
      key.status = updatedKey.status
      if (selectedKey.value?.id === key.id) {
        formData.value.status = updatedKey.status === 'active' ? 'active' : 'inactive'
      }
    }
  } catch (error: any) {
    const errorMsg = error.response?.data?.detail || t('keys.failedToResetQuota')
    appStore.showError(errorMsg)
  }
}

// Show reset rate limit confirmation dialog (from edit modal)
const confirmResetRateLimit = () => {
  showResetRateLimitDialog.value = true
}

// Reset rate limit usage for an API key
const resetRateLimitUsage = async () => {
  if (!selectedKey.value) return
  showResetRateLimitDialog.value = false
  try {
    await keysAPI.update(selectedKey.value.id, { reset_rate_limit_usage: true })
    appStore.showSuccess(t('keys.rateLimitResetSuccess'))
    // Refresh key data
    await loadApiKeys()
    // Update the editing key with fresh data
    const refreshedKey = apiKeys.value.find(k => k.id === selectedKey.value!.id)
    if (refreshedKey) {
      selectedKey.value = refreshedKey
    }
  } catch (error: any) {
    const errorMsg = error.response?.data?.detail || t('keys.failedToResetRateLimit')
    appStore.showError(errorMsg)
  }
}

// ==================== Route check, tour & onboarding intents ====================
// 第一次进密钥页先自动测速、替用户选好线路；测完接着做他本来要做的事：从「开始使用」或服务状态过来的
// 打开对应弹窗，一把密钥都没有的直接进创建。导览只在用户自己点时播放。
const authStore = useAuthStore()
const routeSeenKey = () => `${keyConsole.endpoint_probe.first_visit_storage_prefix}${authStore.user!.id}`
const routeCheckOpen = ref(false)
let afterRouteCheck: ((confirmed: boolean) => void) | null = null

const closeRouteCheck = (confirmed: boolean) => {
  routeCheckOpen.value = false
  localStorage.setItem(routeSeenKey(), '1')
  const next = afterRouteCheck
  afterRouteCheck = null
  next?.(confirmed)
}

const tourOpen = ref(false)
const tourSteps = computed<TourStep[]>(() => {
  const step = (target: string, name: string, enter?: () => void): TourStep => ({
    target,
    title: t(`consoleGuide.tour.steps.${name}.title`),
    body: t(`consoleGuide.tour.steps.${name}.body`),
    enter
  })
  const steps = [step('[data-tour=keys-endpoint]', 'endpoint'), step('[data-tour=keys-create-btn]', 'create')]
  const first = pageKeys.value[0]
  if (!first) return steps
  return [
    ...steps,
    step('[data-test=key-row]', 'list'),
    step('[data-test=key-detail-logs]', 'logs', () => { detailKeyId.value = first.id })
  ]
})

// 能一键导入的密钥：启用中、分组能给客户端用（视频、TypeSafe 分组不行）。
const importableKey = (key: ApiKey) => {
  const platform = key.group?.platform ?? null
  return key.status === 'active'
    && !ccSwitchProtocolIssue(ccSwitchApp(defaultCcSwitchAppId(platform)).api_format, platform, key.group?.allow_messages_dispatch ?? false)
}
const runOnboardingIntent = (intent: string) => {
  if (intent === 'create') showCreateModal.value = true
  if (intent === 'ccswitch') {
    const first = clientConfigKeys.value.find(importableKey)
    if (first) {
      openCcSwitch(first)
    } else {
      appStore.showInfo(t('consoleGuide.start.needClientKey'))
      showCreateModal.value = true
    }
  }
}

const onTourFinish = () => {
  tourOpen.value = false
  detailKeyId.value = null
}

// 服务状态页「使用此分组」带 create=1&group=<id> 过来：打开新建弹窗并选好该分组。
const handleCreateQuery = async () => {
  if (route.query.create !== '1') return false
  const groupID = Number(route.query.group)
  const { create: _create, group: _group, ...query } = route.query
  void router.replace({ query })
  const group = groups.value.find(item => item.id === groupID)
  closeModals()
  formData.value.group_binding_mode = 'single'
  formData.value.routing_mode = 'fixed'
  showCreateModal.value = true
  if (!group) return true
  await nextTick()
  groupTouched.value = true
  createProvider.value = getKeyGroupProvider(group.platform)
  formData.value.group_id = group.id
  if (!nameTouched.value) formData.value.name = suggestName()
  return true
}

const handleOnboardingQuery = () => {
  const intent = typeof route.query.onboarding === 'string' ? route.query.onboarding : ''
  const tour = route.query.tour === '1'
  if (!intent && !tour) return false
  const { onboarding: _onboarding, tour: _tour, ...query } = route.query
  void router.replace({ query })
  if (tour) tourOpen.value = true
  else runOnboardingIntent(intent)
  return true
}

// 在 setup 里注册，离开页面时自动释放。初始跳转等分组和首次测速完成后再处理。
let readyForIntent = false
watch(() => [route.query.onboarding, route.query.tour], () => {
  if (readyForIntent) handleOnboardingQuery()
})
watch(() => route.query.create, () => {
  if (readyForIntent) void handleCreateQuery()
})

onMounted(async () => {
  void recommendation.load()
  await loadPublicSettings()
  if (scope.value === 'team') {
    const member = await loadTeamMembership()
    if (member === false) {
      scope.value = 'personal'
      await router.replace({ query: { ...route.query, scope: 'personal' } })
    }
  } else {
    void loadTeamMembership()
  }
  void refreshQuotes()
  await Promise.all([loadApiKeys(), loadGroups(), loadUserGroupRates()])
  const continueIntent = async (confirmed: boolean) => {
    readyForIntent = true
    const handled = await handleCreateQuery() || handleOnboardingQuery()
    if (!handled && confirmed && listLoaded.value && apiKeys.value.length === 0) showCreateModal.value = true
  }
  // 管理员代看用户时不测：测的是管理员自己的网络。
  if (!adminSupportContext.value && endpoints.value.length > 1 && localStorage.getItem(routeSeenKey()) !== '1') {
    afterRouteCheck = (confirmed) => { void continueIntent(confirmed) }
    routeCheckOpen.value = true
  } else {
    await continueIntent(false)
  }
})

useLocaleRefresh(() => Promise.all([loadApiKeys(), loadGroups(), refreshQuotes()]))
</script>

<style scoped>
.keys-page { container: keys / inline-size; display: flex; width: 100%; max-width: 68rem; flex-direction: column; gap: 14px; margin-inline: auto; }
.keys-top { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px 20px; padding: 14px 20px; }
.keys-failed { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; padding: 16px 20px; font-size: 13px; color: var(--surface-muted); }
.keys-loading { display: flex; flex-direction: column; gap: 10px; padding: 20px; }

.keys-start { display: flex; flex-direction: column; align-items: center; padding: 56px 24px 60px; text-align: center; }
.keys-start h2 { font-size: 24px; font-weight: 750; letter-spacing: -.015em; color: var(--surface-text); }
.keys-start p { margin-top: 8px; max-width: 32rem; font-size: 14px; line-height: 1.75; color: var(--surface-muted); }
.keys-start ol { display: flex; flex-wrap: wrap; justify-content: center; gap: 10px 26px; margin-top: 26px; font-size: 13px; color: var(--surface-muted); }
.keys-start li { display: inline-flex; align-items: center; gap: 8px; }
.keys-start li > :first-child { display: grid; height: 22px; width: 22px; flex: none; place-items: center; border-radius: 9999px; padding: 4px; font-size: 12px; font-weight: 700; box-shadow: inset 0 0 0 1.5px var(--surface-edge); }
.keys-start li[data-state='done'] > :first-child { --console-mark: #10b981; color: #ffffff; background: var(--console-mark); box-shadow: none; }
.keys-start li[data-state='current'] { font-weight: 650; color: var(--surface-text); }
.keys-start li[data-state='current'] > :first-child { --console-mark: rgb(var(--console-accent-600)); color: #ffffff; background: var(--console-mark); box-shadow: none; }
.keys-start-action { margin-top: 28px; min-width: 12rem; }

.keys-card {
  --key-columns: minmax(0, 1fr) 10rem 8rem 6rem 12.5rem;
  --key-column-gap: 14px;
  --key-inset: 20px;
  overflow: hidden;
}
.keys-head {
  display: grid;
  grid-template-columns: 1fr auto;
  grid-template-areas: "title actions" "filters filters";
  gap: 14px;
  align-items: center;
  padding: 16px 20px;
}
.keys-head h2 { grid-area: title; display: flex; align-items: baseline; gap: 8px; font-size: 16px; font-weight: 700; color: var(--surface-text); }
.keys-head h2 span { font-size: 13px; font-weight: 500; color: var(--surface-muted); white-space: nowrap; }
.keys-filters { grid-area: filters; }
.keys-actions { grid-area: actions; display: flex; align-items: center; justify-self: end; gap: 8px; }
.keys-actions :deep(.table-action) { height: var(--control-height); padding-inline: 12px; }
.keys-sort {
  display: grid;
  grid-template-columns: var(--key-columns);
  align-items: center;
  gap: var(--key-column-gap);
  padding-inline: var(--key-inset);
  border-block: 1px solid var(--surface-edge);
  background-color: color-mix(in srgb, var(--surface-soft) 55%, transparent);
  font-size: 12px;
  font-weight: 600;
  color: var(--surface-muted);
}
.keys-sort button { display: inline-flex; align-items: center; justify-self: start; gap: 6px; min-height: 38px; white-space: nowrap; }
.keys-sort button[data-sort='today'], .keys-action-label { justify-self: end; }
.keys-sort button:hover { color: var(--surface-text); }
.keys-sort button[data-order] { color: var(--console-accent-readable); }
.keys-sort button:focus-visible { outline: 2px solid rgb(var(--console-accent-500)); outline-offset: -2px; border-radius: var(--surface-radius-xs); }
.keys-arrows { display: grid; gap: 2px; }
.keys-arrows::before, .keys-arrows::after { content: ''; border-inline: 4px solid transparent; opacity: .28; }
.keys-arrows::before { border-bottom: 4px solid; }
.keys-arrows::after { border-top: 4px solid; }
[data-order='asc'] .keys-arrows::before, [data-order='desc'] .keys-arrows::after { opacity: 1; }
.keys-bulk { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; border-bottom: 1px solid var(--surface-edge); padding: 10px 20px; font-size: 13px; color: var(--surface-text); background: var(--surface-selected); }
.keys-bulk > span { margin-right: auto; }
.keys-none { display: grid; justify-items: center; gap: 12px; padding: 44px 20px; text-align: center; font-size: 13px; color: var(--surface-muted); }
.keys-pager { border-top: 1px solid var(--surface-edge); }

.key-providers { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
.key-provider { display: flex; min-width: 0; cursor: pointer; align-items: center; gap: 10px; border-radius: var(--surface-radius-card); padding: 11px 12px; background: var(--surface-soft); box-shadow: inset 0 0 0 1px var(--surface-edge); transition: box-shadow var(--motion-hover) var(--motion-ease); }
.key-provider:hover { box-shadow: inset 0 0 0 1px var(--field-hover-edge); }
.key-provider[data-on] { box-shadow: inset 0 0 0 2px rgb(var(--console-accent-500)); }
.key-provider:focus-within { outline: 2px solid rgb(var(--console-accent-500) / 45%); outline-offset: 2px; }
.key-provider-icons { display: flex; flex: none; }
.key-provider-icons > span { display: grid; height: 32px; width: 32px; place-items: center; border-radius: var(--surface-radius-control); }
.key-provider-icons > span + span { margin-left: -12px; box-shadow: 0 0 0 2px var(--surface-solid); }
.key-provider b, .key-provider small { display: block; }
.key-provider b { font-size: 14px; font-weight: 650; color: var(--surface-text); }
.key-provider small { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 12px; color: var(--surface-muted); }

.key-more { display: flex; width: 100%; align-items: center; justify-content: space-between; gap: 12px; border-top: 1px solid var(--surface-edge); padding-top: 14px; text-align: left; color: var(--surface-muted); }
.key-more b, .key-more small { display: block; }
.key-more b { font-size: 14px; font-weight: 600; color: var(--surface-text); }
.key-more small { margin-top: 2px; font-size: 12px; }
.key-advanced[data-open='false'] { margin-top: 0 !important; }
@media (min-width: 1024px) {
  @container keys (min-width: 48rem) {
    .keys-head {
      grid-template-areas: "title filters actions";
      grid-template-columns: minmax(7.25rem, max-content) 1fr auto;
    }
  }
  @container keys (min-width: 48rem) and (max-width: 58rem) {
    .keys-head.has-platform { grid-template-areas: "title actions" "filters filters"; grid-template-columns: 1fr auto; }
  }
}
@container keys (max-width: 55rem) {
  .keys-card {
    --key-columns: minmax(0, 1fr) 8.5rem 6.5rem 5rem 11.75rem;
    --key-column-gap: 10px;
    --key-inset: 16px;
  }
}
@container keys (max-width: 47rem) {
  .keys-sort { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 0 8px; }
  .keys-sort button { gap: 4px; min-height: 40px; }
  .keys-action-label { display: none; }
}
@container keys (max-width: 40rem) {
  .keys-top, .keys-head, .keys-bulk { padding: 14px 16px; gap: 12px 8px; }
  .keys-scope { width: 100%; }
  .keys-scope :deep(button) { flex: 1; justify-content: center; padding-inline: 6px; }
  .keys-head h2 { flex-wrap: wrap; white-space: nowrap; gap: 2px 6px; }
  .keys-actions .btn, .keys-actions :deep(.table-action) { padding-inline: 9px; }
}
@container keys (max-width: 21rem) {
  .keys-sort { gap: 0 4px; }
  .keys-sort button { gap: 3px; }
  .keys-head h2 { font-size: 14px; }
  .keys-actions { gap: 6px; }
  .keys-actions :deep(.table-action) { width: var(--control-height); justify-content: center; }
  .keys-actions :deep(.table-action span) { position: absolute; clip-path: inset(50%); }
  .keys-actions .btn, .keys-actions :deep(.table-action) { padding-inline: 7px; }
}
@media (max-width: 640px) {
  .key-providers { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>

<template>
  <AppLayout workspace>
    <div class="workspace-page min-w-0" data-testid="quality-inspection">
      <header class="workspace-fixed card p-5 sm:p-6">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="min-w-0">
            <h1 class="flex items-center gap-2.5 text-xl font-semibold tracking-tight text-gray-900 dark:text-white">
              <span class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-primary-500/15 text-primary-600 dark:text-primary-400">
                <Icon name="shield" size="sm" />
              </span>
              <span class="truncate">{{ copy.title }}</span>
            </h1>
            <p class="mt-1.5 text-sm surface-muted">{{ copy.subtitle }}</p>
          </div>
          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <button type="button" class="btn btn-secondary" :disabled="loading" @click="reload">
              <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />
              <span>{{ copy.refresh }}</span>
            </button>
            <button
              v-support-readonly
              type="button"
              class="btn btn-primary"
              :disabled="loading || !settings?.enabled"
              @click="startCreate"
            >
              <Icon name="plus" size="sm" />
              <span>{{ copy.newPlan }}</span>
            </button>
          </div>
        </div>

        <div
          v-if="!loading && !settings?.enabled"
          class="surface-subcard mt-4 flex flex-wrap items-center justify-between gap-3 border-amber-500/35 bg-amber-500/10 px-3.5 py-2.5 text-sm text-amber-800 dark:text-amber-200"
          role="status"
        >
          <div class="flex min-w-0 items-start gap-2">
            <Icon name="exclamationTriangle" size="sm" class="mt-0.5 shrink-0 text-amber-600 dark:text-amber-400" />
            <span>{{ copy.disabledHint }}</span>
          </div>
          <router-link
            to="/admin/settings"
            class="inline-flex shrink-0 items-center gap-1 text-xs font-medium text-amber-800 hover:underline dark:text-amber-200"
          >
            <span>{{ copy.settingsLink }}</span>
            <Icon name="arrowRight" size="xs" />
          </router-link>
        </div>

        <div v-if="plans.length" class="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-[var(--surface-edge)] pt-4">
          <div class="flex flex-wrap gap-1.5">
            <button v-for="item in filters" :key="item.key" type="button" class="inline-flex items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium transition-colors" :class="filter === item.key ? 'bg-primary-500/10 text-primary-700 dark:text-primary-300' : 'surface-muted hover:bg-[var(--surface-soft)]'" :aria-pressed="filter === item.key" @click="filter = item.key">
              <span v-if="item.key === 'attention' && item.count" class="h-1.5 w-1.5 rounded-full bg-amber-500" />
              {{ item.label }} <span class="text-xs tabular-nums opacity-80">{{ item.count }}</span>
            </button>
          </div>
          <input v-model.trim="query" type="search" class="input w-full sm:max-w-xs" :placeholder="copy.searchPlans" :aria-label="copy.searchPlans" />
        </div>
      </header>

      <div class="workspace-scroll">
        <div
          v-if="error"
          class="card flex items-start gap-2.5 border-red-500/35 bg-red-500/10 p-4 text-sm text-red-700 dark:text-red-300"
          role="alert"
        >
          <Icon name="exclamationCircle" size="sm" class="mt-0.5 shrink-0" />
          <span class="min-w-0 break-words">{{ error }}</span>
        </div>

        <div class="card min-w-0 overflow-hidden">
          <div v-if="loading && !plans.length" class="flex flex-col items-center justify-center gap-2 py-14 text-sm surface-muted">
            <Icon name="refresh" size="md" class="animate-spin opacity-70" />
            <span>{{ copy.loading }}</span>
          </div>

          <EmptyState
            v-else-if="!plans.length"
            :title="copy.empty"
            :description="copy.emptyHint"
          >
            <template #icon>
              <Icon name="shield" size="lg" class="empty-state-icon" />
            </template>
            <template #action>
              <button
                v-support-readonly
                type="button"
                class="btn btn-primary"
                :disabled="loading || !settings?.enabled"
                @click="startCreate"
              >
                <Icon name="plus" size="sm" />
                <span>{{ copy.newPlan }}</span>
              </button>
            </template>
          </EmptyState>

          <EmptyState v-else-if="!filteredPlans.length" :title="copy.noMatches" />
          <template v-else>
            <div class="record-table-scroll overflow-x-auto">
              <table class="record-table w-full text-sm [&_th]:px-4 [&_th]:py-3 [&_td]:px-4 [&_td]:py-3">
                <thead>
                  <tr>
                    <th class="text-left text-xs font-medium uppercase tracking-wider">{{ copy.plan }}</th>
                    <th class="text-left text-xs font-medium uppercase tracking-wider">{{ copy.account }}</th>
                    <th class="text-left text-xs font-medium uppercase tracking-wider">{{ copy.model }}</th>
                    <th class="text-left text-xs font-medium uppercase tracking-wider">{{ copy.status }}</th>
                    <th class="text-left text-xs font-medium uppercase tracking-wider">{{ copy.latest }}</th>
                    <th class="text-right text-xs font-medium uppercase tracking-wider">{{ copy.actions }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="plan in pagedPlans"
                    :key="plan.id"
                    :class="{ 'table-row-selected': activePlan?.id === plan.id }"
                  >
                    <td>
                      <div class="font-medium text-gray-900 dark:text-white">{{ plan.name }}</div>
                      <div class="mt-0.5 flex flex-wrap items-center gap-1.5 text-xs surface-muted">
                        <Icon name="clock" size="xs" class="opacity-75" />
                        <span v-if="plan.schedule_enabled" class="tabular-nums">
                          {{ t('admin.qualityInspection.intervalUnit', { minutes: plan.interval_minutes }) }}
                        </span>
                        <span v-else>{{ copy.manualOnly }}</span>
                      </div>
                    </td>
                    <td>
                      <div class="flex items-center gap-2">
                        <span class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md border border-[var(--surface-edge)] bg-[var(--surface-soft)] surface-muted">
                          <PlatformIcon :platform="(plan.platform as GroupPlatform)" size="sm" />
                        </span>
                        <div class="min-w-0">
                          <div class="truncate font-medium text-gray-900 dark:text-white">{{ accountLabel(plan) }}</div>
                          <div class="text-xs surface-muted">{{ plan.account_id ? plan.platform : copy.bindAccount }}</div>
                        </div>
                      </div>
                    </td>
                    <td>
                      <div class="flex flex-wrap items-center gap-1.5">
                        <code class="rounded border border-[var(--surface-edge)] bg-[var(--surface-soft)] px-1.5 py-0.5 font-mono text-xs text-gray-900 dark:text-white">
                          {{ plan.model }}
                        </code>
                        <span class="text-xs surface-muted">{{ t('admin.qualityInspection.roundCost', { count: plan.estimated_requests }) }}</span>
                      </div>
                    </td>
                    <td>
                      <div class="flex flex-wrap items-center gap-1.5">
                        <span :class="['badge', plan.enabled ? 'badge-success' : 'badge-gray']">
                          {{ plan.enabled ? copy.enabled : copy.paused }}
                        </span>
                        <span v-if="plan.schedule_enabled" class="badge badge-primary text-[11px]">
                          {{ copy.schedule }}
                        </span>
                      </div>
                    </td>
                    <td>
                      <span v-if="!plan.account_id" class="badge badge-warning">{{ copy.bindAccount }}</span>
                      <span v-else-if="plan.latest_status" :class="['badge', statusClass(plan.latest_status)]">{{ statusLabel(plan.latest_status) }}</span>
                      <span v-else class="text-xs surface-muted">{{ copy.noRuns }}</span>
                      <div v-if="plan.latest_at" class="mt-1 text-xs tabular-nums surface-muted">{{ formatTime(plan.latest_at) }}</div>
                    </td>
                    <td class="text-right">
                      <div class="flex items-center justify-end gap-1 whitespace-nowrap">
                        <button v-support-readonly type="button" class="table-action text-primary-600 dark:text-primary-400" :disabled="!plan.enabled || !plan.account_id || busy || isRunning(plan.latest_status)" @click="onPlanAction(plan, 'run')">
                          <Icon name="play" size="sm" />{{ copy.run }}
                        </button>
                        <button v-support-readonly type="button" class="table-action" @click="startEdit(plan)">
                          <Icon name="edit" size="sm" />
                          <span>{{ copy.edit }}</span>
                        </button>
                        <button
                          type="button"
                          class="table-action"
                          :class="{ 'table-action-active': activePlan?.id === plan.id }"
                          @click="loadRuns(plan)"
                        >
                          <Icon name="clock" size="sm" />
                          <span>{{ copy.history }}</span>
                        </button>
                        <ActionMenu
                          :items="[
                            { key: 'duplicate', label: copy.duplicatePlan, icon: 'copy', mutates: true, disabled: busy },
                            { key: 'delete', label: copy.remove, icon: 'trash', mutates: true, tone: 'danger', disabled: busy },
                          ]"
                          @select="onPlanAction(plan, $event)"
                        />
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div class="px-4 pb-3 sm:px-5">
              <Pagination
                :page="planPage"
                :page-size="10"
                :total="filteredPlans.length"
                :disabled="loading"
                :show-page-size-selector="false"
                embedded
                @update:page="planPage = $event"
              />
            </div>
          </template>
        </div>

        <BaseDialog
          :show="Boolean(draft)"
          :title="draft?.id ? copy.editPlan : copy.newPlan"
          width="extra-wide"
          @close="closeDraft"
        >
          <div v-if="draft" class="space-y-5">
            <div
              v-if="error"
              class="surface-subcard flex items-start gap-2 border-red-500/40 bg-red-500/10 p-3 text-sm text-red-600 dark:text-red-400"
              role="alert"
            >
              <Icon name="exclamationCircle" size="sm" class="mt-0.5 shrink-0" />
              <span>{{ error }}</span>
            </div>

            <section class="space-y-3">
              <h3 class="flex items-center gap-2 text-sm font-semibold"><Icon name="shield" size="sm" />{{ copy.sectionTarget }}</h3>
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="min-w-0">
                  <span class="input-label">{{ copy.account }}</span>
                  <Select :model-value="draft.account_id || null" :options="accountOptions" searchable :placeholder="copy.chooseAccount" :aria-label="copy.account" @update:model-value="selectAccount(Number($event))" />
                </div>
                <div class="min-w-0">
                  <span class="input-label">{{ copy.model }}</span>
                  <Select v-model="draft.model" :options="modelOptions" :disabled="!draft.account_id" :loading="modelsLoading" searchable creatable :creatable-prefix="copy.useModel" :placeholder="copy.modelPlaceholder" :aria-label="copy.model" />
                </div>
              </div>
              <p v-if="draft.account_id && !accountMap.get(draft.account_id)?.available" class="text-xs text-amber-700 dark:text-amber-300">{{ copy.unavailableHint }}</p>
              <p v-else class="text-xs surface-muted">{{ copy.accountHint }}</p>
              <label class="block">
                <span class="input-label">{{ copy.name }}</span>
                <input v-model="draft.name" name="plan-name" class="input" maxlength="120" :placeholder="copy.namePlaceholder" />
              </label>
            </section>

            <section class="space-y-3 border-t border-[var(--surface-edge)] pt-4">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h3 class="text-sm font-semibold">{{ copy.questions }}</h3>
                  <p class="mt-1 text-xs surface-muted">{{ t('admin.qualityInspection.enabledCount', { active: enabledQuestionCount, total: draft.questions.length }) }}</p>
                </div>
                <div class="flex flex-wrap items-center gap-2">
                  <div class="w-44">
                    <Select :model-value="null" :options="templateOptions" :searchable="false" :placeholder="copy.fromLibrary" :aria-label="copy.fromLibrary" :disabled="draft.questions.length >= 30" @update:model-value="addTemplate(String($event))" />
                  </div>
                  <button type="button" class="btn btn-secondary" :disabled="draft.questions.length >= 30" @click="addQuestion()"><Icon name="plus" size="sm" />{{ copy.addQuestion }}</button>
                </div>
              </div>
              <div v-if="!draft.questions.length" class="rounded-xl border border-dashed border-[var(--surface-edge)] p-5 text-center text-sm surface-muted">{{ copy.noQuestions }}</div>
              <article v-for="(q, index) in draft.questions" :key="q.id" class="surface-subcard p-3 sm:p-4" :class="{ 'ring-1 ring-primary-500/40': editingQuestion === q.id }">
                <div class="flex items-center gap-3">
                  <Toggle v-model="q.enabled" :aria-label="copy.enabled" />
                  <button type="button" class="flex min-w-0 flex-1 items-center gap-2 text-left" :aria-expanded="editingQuestion === q.id" @click="editingQuestion = editingQuestion === q.id ? '' : q.id">
                    <span class="text-xs tabular-nums surface-muted">{{ String(index + 1).padStart(2, '0') }}</span>
                    <span class="truncate text-sm font-medium" :class="{ 'opacity-60': !q.enabled }">{{ q.title || copy.untitled }}</span>
                    <span :class="['badge shrink-0 text-xs', kindBadgeClass(q.kind)]">{{ kindLabel(q.kind) }}</span>
                    <span class="shrink-0 text-xs surface-muted">×{{ q.rounds }}</span>
                    <Icon :name="editingQuestion === q.id ? 'chevronUp' : 'chevronDown'" size="xs" class="ml-auto" />
                  </button>
                  <button class="table-action" type="button" :title="copy.duplicate" :aria-label="copy.duplicate" :disabled="draft.questions.length >= 30" @click="addQuestion(q)"><Icon name="copy" size="sm" /></button>
                  <button class="table-action text-red-500" type="button" :title="copy.removeQuestion" :aria-label="copy.removeQuestion" @click="draft.questions.splice(index, 1)"><Icon name="trash" size="sm" /></button>
                </div>
                <div v-if="editingQuestion === q.id" class="mt-4 space-y-3">
                  <div class="grid gap-3 sm:grid-cols-[minmax(0,1fr)_minmax(160px,0.75fr)_96px]">
                    <label><span class="input-label">{{ copy.questionTitle }}</span><input v-model="q.title" class="input" maxlength="80" :placeholder="copy.titleExample" /></label>
                    <div><span class="input-label">{{ copy.rule }}</span><Select :model-value="q.kind" :options="kindOptions" :searchable="false" :aria-label="copy.rule" @update:model-value="changeKind(q, $event as QualityQuestion['kind'])" /></div>
                    <div><span class="input-label">{{ copy.rounds }}</span><Select v-model="q.rounds" :options="roundOptions" :searchable="false" :aria-label="copy.rounds" /></div>
                  </div>
                  <label class="block"><span class="input-label">{{ copy.prompt }}</span><textarea v-model="q.prompt" class="input min-h-24 resize-y text-sm" rows="3" :placeholder="copy.promptExample" /></label>
                  <label v-if="q.kind === 'choice'" class="block"><span class="input-label">{{ copy.choices }}</span><input class="input" :value="q.choices.join(', ')" placeholder="A, B, C" @change="setChoices(q, ($event.target as HTMLInputElement).value)" /></label>
                  <div v-if="showExpectedField(q)" class="flex flex-wrap items-start gap-3">
                    <label class="min-w-0 flex-1"><span class="input-label">{{ copy.expected }}</span><Select v-if="q.kind === 'choice'" v-model="q.expected" :options="q.choices.map(value => ({ value, label: value }))" :placeholder="copy.expectedPlaceholder" :searchable="false" :aria-label="copy.expected" /><textarea v-else v-model="q.expected" class="input resize-y font-mono text-sm" :rows="q.kind === 'json' ? 3 : 1" /></label>
                    <label v-if="q.kind === 'number'" class="w-28"><span class="input-label">{{ copy.unit }}</span><input v-model="q.unit" class="input" maxlength="16" /></label>
                  </div>
                  <p class="text-xs leading-5 surface-muted">{{ t(`admin.qualityInspection.rules.${q.kind}`) }}</p>
                  <details :open="Boolean(q.instructions)">
                    <summary class="cursor-pointer text-xs font-medium text-primary-600 dark:text-primary-400">{{ copy.instructions }}</summary>
                    <textarea v-model="q.instructions" rows="2" class="input mt-2 resize-y text-sm" :aria-label="copy.instructions" />
                  </details>
                </div>
              </article>
            </section>

            <section class="space-y-3 border-t border-[var(--surface-edge)] pt-4">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <h3 class="text-sm font-semibold">{{ copy.sectionSchedule }}</h3>
                <div class="flex flex-wrap gap-5 text-sm">
                  <label class="flex items-center gap-2"><Toggle v-model="draft.enabled" />{{ copy.enabled }}</label>
                  <label class="flex items-center gap-2"><Toggle v-model="draft.schedule_enabled" />{{ copy.schedule }}</label>
                </div>
              </div>
              <div class="grid gap-3 sm:grid-cols-3">
                <label><span class="input-label">{{ copy.maxRounds }}</span><input v-model.number="draft.max_saved_rounds" type="number" min="1" max="200" class="input" /></label>
                <template v-if="draft.schedule_enabled">
                  <label><span class="input-label">{{ copy.interval }}</span><input v-model.number="draft.interval_minutes" type="number" min="30" max="1440" class="input" /></label>
                  <label><span class="input-label">{{ copy.timezone }}</span><input v-model="draft.timezone" class="input" placeholder="Asia/Shanghai" /></label>
                  <label><span class="input-label">{{ copy.pauseStart }}</span><input v-model="draft.pause_start" type="time" class="input" /></label>
                  <label><span class="input-label">{{ copy.pauseEnd }}</span><input v-model="draft.pause_end" type="time" class="input" /></label>
                  <p class="self-end text-xs leading-5 text-amber-700 dark:text-amber-300">{{ copy.scheduleHint }}</p>
                </template>
              </div>
              <details class="text-xs surface-muted">
                <summary class="cursor-pointer">{{ copy.advanced }}</summary>
                <p class="mt-2">{{ copy.limitations }}</p>
                <div class="mt-3 grid gap-3 sm:grid-cols-2">
                  <div><span class="input-label">{{ copy.effort }}</span><Select v-model="draft.effort" :options="effortOptions" :searchable="false" /></div>
                  <label class="flex items-center gap-2"><Toggle v-model="draft.quarantine_enabled" :disabled="!settings?.quarantine_enabled && !draft.quarantine_enabled" />{{ copy.quarantine }}</label>
                  <template v-if="draft.quarantine_enabled">
                    <label>{{ copy.cooldown }}<input v-model.number="draft.quarantine_cooldown_minutes" type="number" min="5" max="10080" class="input" /></label>
                    <label>{{ copy.failRounds }}<input v-model.number="draft.quarantine_fail_rounds" type="number" min="1" max="5" class="input" /></label>
                  </template>
                </div>
              </details>
            </section>
          </div>

          <template #footer>
            <div class="flex w-full flex-wrap items-center justify-between gap-3">
              <div class="flex flex-wrap items-center gap-2 text-xs">
                <span class="surface-muted">{{ copy.estimateHint }}</span>
                <span :class="['badge tabular-nums', exceedsMaxRequests ? 'badge-warning' : 'badge-primary']">
                  {{ estimated }} {{ copy.requests }}
                </span>
                <span v-if="draftIssue" role="status" class="surface-muted">{{ draftIssue }}</span>
                <span v-else-if="exceedsMaxRequests" class="text-amber-600 dark:text-amber-400">
                  {{ t('admin.qualityInspection.maxRequestsExceeded', { limit: settings?.max_requests_per_round }) }}
                </span>
              </div>
              <div class="flex shrink-0 items-center gap-2">
                <button type="button" class="btn btn-secondary" :disabled="saving" @click="closeDraft">
                  {{ copy.cancel }}
                </button>
                <button
                  v-support-readonly
                  type="button"
                  class="btn btn-primary"
                  :disabled="saving || draftIssue !== '' || exceedsMaxRequests"
                  @click="savePlan"
                >
                  {{ saving ? copy.saving : copy.save }}
                </button>
              </div>
            </div>
          </template>
        </BaseDialog>

        <ConfirmDialog
          :show="Boolean(confirmation)"
          :title="confirmation?.kind === 'delete' ? copy.deleteTitle : copy.runTitle"
          :message="confirmationMessage"
          :danger="confirmation?.kind === 'delete'"
          :loading="busy"
          @confirm="confirmPlanAction"
          @cancel="confirmation = null"
        />

        <section v-if="activePlan" ref="historySection" class="card min-w-0 space-y-4 p-5">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="flex min-w-0 flex-wrap items-center gap-2.5">
              <span class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--surface-edge)] bg-[var(--surface-soft)] surface-muted">
                <PlatformIcon :platform="(activePlan.platform as GroupPlatform)" size="sm" />
              </span>
              <div class="min-w-0">
                <h2 class="truncate text-base font-semibold text-gray-900 dark:text-white">
                  {{ copy.history }} · {{ activePlan.name }}
                </h2>
                <div class="mt-0.5 flex flex-wrap items-center gap-1.5 text-xs surface-muted">
                  <span>{{ accountLabel(activePlan) }}</span>
                  <span>·</span>
                  <code class="font-mono">{{ activePlan.model }}</code>
                </div>
              </div>
            </div>
            <div class="flex shrink-0 items-center gap-2">
              <button
                type="button"
                class="btn btn-secondary"
                :disabled="compareIds.length < 2"
                @click="runCompare"
              >
                <Icon name="chart" size="sm" />
                <span>{{ copy.compare }} ({{ compareIds.length }})</span>
              </button>
              <button type="button" class="btn btn-secondary" @click="closeHistory">
                <Icon name="x" size="sm" />
                <span>{{ copy.close }}</span>
              </button>
            </div>
          </div>

          <div class="grid gap-4 lg:grid-cols-[280px_minmax(0,1fr)]">
            <div class="min-w-0 space-y-2">
              <button
                v-for="run in pagedRuns"
                :key="run.id"
                type="button"
                class="surface-subcard-interactive w-full p-3 text-left text-sm"
                :class="activeRun?.id === run.id ? 'border-primary-500 bg-primary-500/10 ring-1 ring-primary-500/30' : ''"
                @click="openRun(run)"
              >
                <div class="flex items-center justify-between gap-2">
                  <span :class="['badge', statusClass(String(run.stats?.verdict ?? run.status))]">
                    {{ statusLabel(String(run.stats?.verdict ?? run.status)) }}
                  </span>
                  <span class="text-xs tabular-nums surface-muted">{{ formatTime(run.started_at) }}</span>
                </div>
                <div class="mt-2 flex items-center justify-between gap-2 text-xs surface-muted">
                  <span>{{ triggerLabel(run.trigger) }}</span>
                  <span class="tabular-nums">{{ run.request_count }} {{ copy.requests }}</span>
                </div>
              </button>

              <div v-if="historyLoading" class="surface-subcard flex items-center justify-center gap-2 p-6 text-sm surface-muted">
                <Icon name="refresh" size="sm" class="animate-spin" />
                <span>{{ copy.loading }}</span>
              </div>
              <EmptyState v-else-if="!runs.length" size="sm" :title="copy.noRuns" />

              <Pagination
                v-if="runs.length"
                :page="runPage"
                :page-size="10"
                :total="runs.length"
                :disabled="historyLoading"
                :show-page-size-selector="false"
                embedded
                @update:page="runPage = $event"
              />
            </div>

            <div v-if="activeRun" class="min-w-0 space-y-3">
              <div class="surface-subcard flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 text-xs">
                <div class="flex min-w-0 flex-wrap items-center gap-2">
                  <PlatformIcon :platform="((activeRun.resolved_platform || activePlan.platform) as GroupPlatform)" size="sm" />
                  <span class="font-medium text-gray-900 dark:text-white">{{ activeRun.resolved_platform || '—' }} <span v-if="activeRun.account_id">· #{{ activeRun.account_id }}</span></span>
                  <span class="surface-muted">/</span>
                  <code class="rounded border border-[var(--surface-edge)] bg-[var(--surface-soft)] px-1.5 py-0.5 font-mono text-gray-900 dark:text-white">
                    {{ activeRun.resolved_upstream_model || activeRun.model }}
                  </code>
                </div>
                <span class="surface-muted">{{ activeRun.message || statusLabel(activeRun.status) }}</span>
              </div>

              <div class="record-table-scroll overflow-x-auto">
                <table class="record-table record-table-compact w-full text-sm [&_th]:px-4 [&_th]:py-3 [&_td]:px-4 [&_td]:py-3">
                  <thead>
                    <tr>
                      <th class="text-left text-xs font-medium uppercase tracking-wider">{{ copy.question }}</th>
                      <th class="text-left text-xs font-medium uppercase tracking-wider">{{ copy.verdict }}</th>
                      <th class="text-left text-xs font-medium uppercase tracking-wider">{{ copy.answer }}</th>
                      <th class="text-left text-xs font-medium uppercase tracking-wider">{{ copy.duration }}</th>
                      <th class="text-left text-xs font-medium uppercase tracking-wider">{{ copy.compare }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="result in pagedResults" :key="result.id">
                      <td>
                        <div class="font-medium text-gray-900 dark:text-white">{{ result.question_title || result.question_id }}</div>
                        <div class="mt-1 text-xs surface-muted">#{{ result.account_id }}</div>
                        <span :class="['badge mt-1 text-[11px]', kindBadgeClass(result.kind)]">
                          {{ kindLabel(result.kind) }}
                        </span>
                      </td>
                      <td>
                        <span :class="['badge', statusClass(result.status)]">{{ statusLabel(result.status) }}</span>
                      </td>
                      <td class="max-w-sm break-words text-xs">
                        <span v-if="result.answer" class="line-clamp-3 break-all font-medium text-gray-900 dark:text-white">{{ result.answer }}</span>
                        <span v-else-if="result.error_code" class="font-mono text-red-600 dark:text-red-400">{{ result.error_code }}</span>
                        <span v-else class="surface-muted">—</span>
                        <div v-if="result.expected" class="mt-1 max-h-24 overflow-auto break-all surface-muted">{{ copy.expected }} · {{ result.expected }}</div>
                        <details v-if="result.prompt" class="mt-2">
                          <summary class="cursor-pointer font-medium text-primary-600 dark:text-primary-400">{{ copy.sentPrompt }}</summary>
                          <pre class="surface-subcard mt-1.5 max-h-60 overflow-auto whitespace-pre-wrap break-words p-2.5 text-xs">{{ result.prompt }}</pre>
                        </details>
                        <details v-if="result.response" class="mt-2">
                          <summary class="cursor-pointer font-medium text-primary-600 hover:underline dark:text-primary-400">
                            {{ copy.rawResponse }}
                          </summary>
                          <pre class="surface-subcard mt-1.5 max-h-60 overflow-auto whitespace-pre-wrap break-words p-2.5 font-mono text-[11px]">{{ result.response }}</pre>
                        </details>
                      </td>
                      <td class="whitespace-nowrap text-xs tabular-nums">
                        {{ result.duration_ms != null ? `${result.duration_ms} ms` : '—' }}
                      </td>
                      <td>
                        <div class="flex items-center gap-2 text-xs">
                          <input
                            type="checkbox"
                            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600"
                            :aria-label="`${copy.compare} ${result.question_id}`"
                            :disabled="compareIds.length >= 4 && !compareIds.includes(result.id)"
                            :checked="compareIds.includes(result.id)"
                            @change="toggleCompare(result)"
                          />
                          <button v-if="result.has_artifact" type="button" class="table-action" @click="preview(result)">
                            <Icon name="eye" size="sm" />
                            <span>{{ copy.viewArtifact }}</span>
                          </button>
                        </div>
                      </td>
                    </tr>
                    <tr v-if="resultsLoading || !results.length">
                      <td colspan="5" class="py-6 text-center surface-muted">
                        {{ resultsLoading ? copy.loading : copy.noResults }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
              <div class="px-2">
                <Pagination
                  :page="resultPage"
                  :page-size="20"
                  :total="results.length"
                  :disabled="resultsLoading"
                  :show-page-size-selector="false"
                  embedded
                  @update:page="resultPage = $event"
                />
              </div>
            </div>
          </div>

          <BaseDialog
            :show="previewItems.length > 0"
            :title="previewItems.length > 1 ? copy.compareResult : copy.artifact"
            width="full"
            @close="closePreview"
          >
            <template #header-actions>
              <button type="button" class="btn btn-secondary btn-sm" @click="fullscreen = !fullscreen">
                {{ fullscreen ? copy.exitFullscreen : copy.fullscreen }}
              </button>
            </template>
            <div class="quality-preview" :class="{ fullscreen, comparing: previewItems.length > 1 && !focusedId }">
              <QualityArtifactPreview
                v-for="item in previewItems"
                v-show="!focusedId || focusedId === item.id"
                :key="item.id"
                :result="item"
                :title="item.question_title || item.question_id"
                @close="closePreview"
              >
                <template #metadata>
                  <span :class="['badge', statusClass(item.status)]">{{ statusLabel(item.status) }}</span>
                  <span>{{ previewRunLabel(item) }}</span>
                  <span v-if="item.duration_ms != null">{{ item.duration_ms }} ms</span>
                  <span v-if="previewItems.length > 1">{{ formatTime(item.created_at) }} · {{ item.bank_version }}</span>
                </template>
                <template v-if="previewItems.length > 1" #actions>
                  <button type="button" class="table-action" @click="focusedId = focusedId ? null : item.id">
                    {{ focusedId ? copy.backToCompare : copy.expandArtifact }}
                  </button>
                </template>
              </QualityArtifactPreview>
            </div>
          </BaseDialog>
        </section>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { getAvailableModels } from '@/api/admin/accounts'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import QualityArtifactPreview from '@/components/admin/QualityArtifactPreview.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import ActionMenu from '@/components/common/ActionMenu.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import Select from '@/components/common/Select.vue'
import type { GroupPlatform } from '@/types'
import {
  compareQualityResults,
  createQualityPlan,
  deleteQualityPlan,
  getQualityRun,
  type QualityAccountOption,
  listQualityPlans,
  listQualityRuns,
  runQualityPlan,
  updateQualityPlan,
  type QualityPlan,
  type QualityPlanPayload,
  type QualityQuestion,
  type QualityResult,
  type QualityRun,
  type QualitySettings,
} from '@/api/admin/qualityInspection'

const { t, tm } = useI18n()
const copy = computed(() => tm('admin.qualityInspection') as Record<string, string>)

const builtinQuestions = ref<QualityQuestion[]>([])
const planPage = ref(1)
const runPage = ref(1)
const resultPage = ref(1)
const historyLoading = ref(false)
const resultsLoading = ref(false)
const busy = ref(false)
const confirmation = ref<{ kind: 'run' | 'delete'; plan: QualityPlan } | null>(null)
const confirmationMessage = computed(() => {
  const action = confirmation.value
  if (!action) return ''
  return action.kind === 'delete'
    ? t('admin.qualityInspection.deleteConfirm', { name: action.plan.name })
    : t('admin.qualityInspection.runConfirm', {
        account: accountLabel(action.plan),
        model: action.plan.model,
        count: action.plan.estimated_requests,
      })
})
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const plans = ref<QualityPlan[]>([])
const settings = ref<QualitySettings | null>(null)
const accounts = ref<QualityAccountOption[]>([])
const draft = ref<(QualityPlanPayload & { id?: number }) | null>(null)
const activePlan = ref<QualityPlan | null>(null)
const runs = ref<QualityRun[]>([])
const activeRun = ref<QualityRun | null>(null)
const results = ref<QualityResult[]>([])
const compareIds = ref<number[]>([])
const previewItems = ref<QualityResult[]>([])
const focusedId = ref<number | null>(null)
const fullscreen = ref(false)

const accountMap = computed(() => new Map(accounts.value.map(a => [a.id, a])))
const accountOptions = computed(() => accounts.value.map(a => ({
  value: a.id,
  label: `${a.name} #${a.id} · ${a.platform} · ${a.type}${a.available ? '' : ` · ${copy.value.unavailable}`}`,
})))
function accountLabel(plan: QualityPlan) {
  if (!plan.account_id) return plan.group_name || `#${plan.group_id}`
  return `${accountMap.value.get(plan.account_id)?.name ?? copy.value.unavailable} #${plan.account_id}`
}
const modelOptions = ref<{ value: string; label: string }[]>([])
const modelsLoading = ref(false)
function selectAccount(id: number) {
  if (!draft.value || draft.value.account_id === id) return
  draft.value.account_id = id
  draft.value.model = ''
}
watch(() => draft.value?.account_id, async (id, _, onCleanup) => {
  modelOptions.value = []
  modelsLoading.value = false
  if (!id) return
  let active = true
  onCleanup(() => { active = false })
  modelsLoading.value = true
  try {
    const models = await getAvailableModels(id)
    if (active) modelOptions.value = models.map(m => ({ value: m.id, label: m.id }))
  } catch {
    if (active) error.value = copy.value.modelsFailed
  } finally {
    if (active) modelsLoading.value = false
  }
})
const query = ref('')
const filter = ref('all')
const needsAttention = (status: string) => ['fail', 'error', 'quota', 'unknown', 'failed', 'completed_with_errors'].includes(status)
const isRunning = (status: string) => status === 'queued' || status === 'running'
const filters = computed(() => [
  { key: 'all', label: copy.value.all, match: () => true },
  { key: 'scheduled', label: copy.value.schedule, match: (p: QualityPlan) => p.enabled && p.schedule_enabled },
  { key: 'attention', label: copy.value.attention, match: (p: QualityPlan) => !p.account_id || !accountMap.value.get(p.account_id)?.available || needsAttention(p.latest_status) },
  { key: 'paused', label: copy.value.paused, match: (p: QualityPlan) => !p.enabled },
].map(item => ({ ...item, count: plans.value.filter(item.match).length })))
const filteredPlans = computed(() => {
  const item = filters.value.find(f => f.key === filter.value)
  const text = query.value.toLowerCase()
  return plans.value.filter(p => item?.match(p) && `${p.name} ${accountLabel(p)} ${p.platform} ${p.model}`.toLowerCase().includes(text))
})
watch([query, filter], () => { planPage.value = 1 })
watch(() => filteredPlans.value.length, n => { planPage.value = Math.min(planPage.value, Math.max(1, Math.ceil(n / 10))) })
const editingQuestion = ref('')
const templateOptions = computed(() => builtinQuestions.value.map(q => ({ value: q.id, label: q.title })))
const kindOptions = computed(() => ['reference', 'exact', 'contains', 'number', 'choice', 'json', 'drawing'].map(value => ({ value, label: kindLabel(value) })))
const roundOptions = [1, 2, 3].map(value => ({ value, label: String(value) }))
function addTemplate(id: string) {
  const template = builtinQuestions.value.find(q => q.id === id)
  if (template) addQuestion(template)
}
function addQuestion(source?: QualityQuestion) {
  const items = draft.value?.questions
  if (!items || items.length >= 30) return
  const id = `q-${crypto.randomUUID()}`
  const q: QualityQuestion = source
    ? { ...source, id, choices: [...(source.choices ?? [])], enabled: true }
    : { id, title: '', kind: 'reference', instructions: '', prompt: '', expected: '', choices: [], unit: '', rounds: 1, enabled: true }
  if (source && items.length === 1 && !items[0].title && !items[0].prompt && !items[0].instructions && !items[0].expected) items.pop()
  items.push(q)
  editingQuestion.value = id
}
function setChoices(question: QualityQuestion, input: string) {
  question.choices = [...new Set(input.split(/[,，\s]+/).filter(Boolean))]
  if (!question.choices.includes(question.expected)) question.expected = ''
}

function changeKind(q: QualityQuestion, kind: QualityQuestion['kind']) {
  q.kind = kind
  if (!showExpectedField(q)) q.expected = ''
  if (kind !== 'number') q.unit = ''
  if (kind !== 'choice') q.choices = []
}
const draftIssue = computed(() => {
  const p = draft.value
  if (!p || !p.account_id || !p.model.trim()) return copy.value.missingTarget
  if (!p.questions.some(q => q.enabled)) return copy.value.missingQuestions
  const index = p.questions.findIndex(q => !q.title.trim() || !q.prompt.trim() ||
    (showExpectedField(q) && !q.expected.trim()) || (q.kind === 'choice' && !q.choices.includes(q.expected)))
  return index < 0 ? '' : t('admin.qualityInspection.incompleteQuestion', { n: index + 1 })
})
const effortOptions = ['none', 'minimal', 'low', 'medium', 'high', 'xhigh', 'max'].map((value) => ({ value, label: value }))
const pagedPlans = computed(() => filteredPlans.value.slice((planPage.value - 1) * 10, planPage.value * 10))
const pagedRuns = computed(() => runs.value.slice((runPage.value - 1) * 10, runPage.value * 10))
const pagedResults = computed(() => results.value.slice((resultPage.value - 1) * 20, resultPage.value * 20))
const enabledQuestionCount = computed(() => draft.value?.questions.filter((q) => q.enabled).length ?? 0)
const estimated = computed(() => {
  const plan = draft.value
  if (!plan) return 0
  const rounds = plan.questions.filter((q) => q.enabled).reduce((sum, q) => sum + Math.max(1, Number(q.rounds) || 1), 0)
  return rounds
})
const exceedsMaxRequests = computed(() => {
  const limit = settings.value?.max_requests_per_round ?? 0
  return limit > 0 && estimated.value > limit
})

function showExpectedField(question: QualityQuestion): boolean {
  return !['reference', 'drawing'].includes(question.kind)
}

function kindLabel(kind: string): string {
  return (tm('admin.qualityInspection.kinds') as Record<string, string>)?.[kind] ?? kind
}

function kindBadgeClass(kind: string): string {
  if (kind === 'number' || kind === 'choice') return 'badge-primary'
  if (kind === 'json') return 'badge-purple'
  if (kind === 'drawing') return 'badge-warning'
  return 'badge-gray'
}

async function reload() {
  loading.value = true
  error.value = ''
  try {
    const data = await listQualityPlans()
    plans.value = data.plans ?? []
    builtinQuestions.value = data.questions ?? []
    planPage.value = Math.min(planPage.value, Math.max(1, Math.ceil(plans.value.length / 10)))
    settings.value = data.settings
    accounts.value = data.accounts ?? []
    if (activePlan.value) {
      const current = plans.value.find((plan) => plan.id === activePlan.value?.id)
      if (current) await loadRuns(current)
      else closeHistory()
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : copy.value.loadFailed
  } finally {
    loading.value = false
  }
}

function startCreate() {
  error.value = ''
  draft.value = {
    account_id: 0,
    name: '',
    model: '',
    endpoint: 'any',
    effort: 'medium',
    enabled: true,
    schedule_enabled: false,
    interval_minutes: 60,
    pause_start: '22:00',
    pause_end: '09:00',
    timezone: 'Asia/Shanghai',
    max_saved_rounds: 20,
    quarantine_enabled: false,
    quarantine_cooldown_minutes: 60,
    quarantine_fail_rounds: 2,
    revision: 0,
    questions: [],
  }
  addQuestion()
}

function startEdit(plan: QualityPlan) {
  editingQuestion.value = plan.questions[0]?.id ?? ''
  error.value = ''
  draft.value = {
    ...plan,
    questions: plan.questions.map((question) => ({ ...question, choices: [...(question.choices ?? [])] })),
  }
}

async function savePlan() {
  const plan = draft.value
  if (!plan || draftIssue.value || exceedsMaxRequests.value) return
  saving.value = true
  error.value = ''
  try {
    const payload = {
      account_id: plan.account_id,
      name: plan.name ?? '',
      model: plan.model ?? '',
      endpoint: plan.endpoint ?? 'any',
      effort: plan.effort ?? 'medium',
      enabled: Boolean(plan.enabled),
      schedule_enabled: Boolean(plan.schedule_enabled),
      interval_minutes: Number(plan.interval_minutes) || 60,
      pause_start: plan.pause_start ?? '22:00',
      pause_end: plan.pause_end ?? '09:00',
      timezone: plan.timezone ?? 'Asia/Shanghai',
      max_saved_rounds: Number(plan.max_saved_rounds) || 20,
      quarantine_enabled: Boolean(plan.quarantine_enabled),
      quarantine_cooldown_minutes: Number(plan.quarantine_cooldown_minutes) || 60,
      quarantine_fail_rounds: Number(plan.quarantine_fail_rounds) || 2,
      revision: Number(plan.revision) || 0,
      questions: plan.questions,
    }
    if (plan.id) {
      await updateQualityPlan(plan.id, payload)
    } else {
      await createQualityPlan(payload)
    }
    draft.value = null
    query.value = ''
    filter.value = 'all'
    planPage.value = 1
    await reload()
  } catch (err) {
    error.value = err instanceof Error ? err.message : copy.value.saveFailed
  } finally {
    saving.value = false
  }
}

function closeDraft() {
  if (!saving.value) draft.value = null
}

function onPlanAction(plan: QualityPlan, key: string) {
  if (key === 'duplicate') {
    startEdit(plan)
    Object.assign(draft.value!, { id: undefined, account_id: 0, revision: 0, name: '', schedule_enabled: false })
    return
  }
  if (key === 'run' || key === 'delete') confirmation.value = { kind: key, plan }
}

async function confirmPlanAction() {
  const action = confirmation.value
  if (!action || busy.value) return
  busy.value = true
  error.value = ''
  try {
    if (action.kind === 'delete') {
      await deleteQualityPlan(action.plan.id)
      if (activePlan.value?.id === action.plan.id) closeHistory()
      await reload()
    } else {
      await runQualityPlan(action.plan.id, true, action.plan.revision)
      await loadRuns(action.plan)
    }
    confirmation.value = null
  } catch (err) {
    error.value =
      err instanceof Error ? err.message : action.kind === 'delete' ? copy.value.deleteFailed : copy.value.runFailed
    confirmation.value = null
  } finally {
    busy.value = false
  }
}

let historyRequest = 0
let resultRequest = 0
let compareRequest = 0
function closeHistory() {
  clearTimeout(pollTimer)
  historyRequest++
  resultRequest++
  closePreview()
  activePlan.value = null
  activeRun.value = null
  runs.value = []
  results.value = []
  compareIds.value = []
}

async function loadRuns(plan: QualityPlan) {
  const request = ++historyRequest
  resultRequest++
  closePreview()
  historyLoading.value = true
  runPage.value = 1
  runs.value = []
  activePlan.value = plan
  activeRun.value = null
  results.value = []
  compareIds.value = []
  try {
    const data = await listQualityRuns(plan.id)
    if (request !== historyRequest) return
    runs.value = data
    await nextTick()
    if (request !== historyRequest) return
    historySection.value?.scrollIntoView({ block: 'start' })
    if (runs.value.length) await openRun(runs.value[0])
  } catch (err) {
    if (request === historyRequest) error.value = err instanceof Error ? err.message : copy.value.historyFailed
  } finally {
    if (request === historyRequest) historyLoading.value = false
  }
}

async function openRun(run: QualityRun) {
  clearTimeout(pollTimer)
  const request = ++resultRequest
  closePreview()
  results.value = []
  resultPage.value = 1
  resultsLoading.value = true
  activeRun.value = run
  try {
    const data = await getQualityRun(run.id)
    if (request !== resultRequest) return
    applyRun(data.run, data.results)
  } catch (err) {
    if (request === resultRequest) error.value = err instanceof Error ? err.message : copy.value.roundFailed
  } finally {
    if (request === resultRequest) resultsLoading.value = false
  }
}

function closePreview() {
  compareRequest++
  previewItems.value = []
  focusedId.value = null
  fullscreen.value = false
}

function preview(result: QualityResult) {
  closePreview()
  previewItems.value = [result]
}

function previewRunLabel(item: QualityResult) {
  const run = runs.value.find(run => run.id === item.run_id)
  if (!run) return ''
  return [run.resolved_platform, run.resolved_upstream_model || run.model, run.effort].filter(Boolean).join(' · ')
}

function toggleCompare(result: QualityResult) {
  compareRequest++
  const index = compareIds.value.indexOf(result.id)
  if (index >= 0) {
    compareIds.value.splice(index, 1)
  } else {
    if (compareIds.value.length >= 4) return
    compareIds.value.push(result.id)
  }
}

async function runCompare() {
  if (compareIds.value.length < 2) return
  const request = ++compareRequest
  try {
    const compared = await compareQualityResults([...compareIds.value])
    if (request === compareRequest) previewItems.value = compared
  } catch (err) {
    if (request === compareRequest) error.value = err instanceof Error ? err.message : copy.value.compareFailed
  }
}

function statusLabel(status: string): string {
  return (tm('admin.qualityInspection.statuses') as Record<string, string>)[status] ?? status
}

function statusClass(status: string): string {
  if (status === 'pass' || status === 'completed') return 'badge-success'
  if (status === 'fail') return 'badge-danger'
  if (needsAttention(status)) return 'badge-warning'
  return 'badge-gray'
}

function formatTime(value: string | null): string {
  if (!value) return '—'
  return new Date(value).toLocaleString()
}

function triggerLabel(trigger: string) {
  return ['manual', 'timer', 'recheck'].includes(trigger) ? copy.value[trigger] : trigger
}

const historySection = ref<HTMLElement | null>(null)
let pollTimer: ReturnType<typeof setTimeout> | undefined
function applyRun(run: QualityRun, rows: QualityResult[]) {
  activeRun.value = run
  results.value = rows ?? []
  const index = runs.value.findIndex(item => item.id === run.id)
  if (index >= 0) runs.value[index] = run
  if (index === 0 && activePlan.value && activePlan.value.account_id === run.account_id && activePlan.value.revision === run.plan_revision) {
    activePlan.value.latest_status = String(run.stats?.verdict ?? run.status)
    activePlan.value.latest_at = run.finished_at || run.started_at
  }
  clearTimeout(pollTimer)
  if (!isRunning(run.status)) return
  const request = resultRequest
  pollTimer = setTimeout(async () => {
    try {
      const data = await getQualityRun(run.id)
      if (request === resultRequest) applyRun(data.run, data.results)
    } catch (err) {
      if (request === resultRequest) error.value = err instanceof Error ? err.message : copy.value.roundFailed
    }
  }, 2000)
}
onUnmounted(() => {
  clearTimeout(pollTimer)
  closeHistory()
})

onMounted(reload)
</script>

<style scoped>
:global(.modal-content:has(.quality-preview)) {
  max-width: min(86vw, 1600px);
  height: 90dvh;
}
.quality-preview {
  display: grid;
  height: 100%;
  grid-template-columns: minmax(0, 1fr);
  grid-auto-rows: minmax(15rem, 1fr);
  gap: 0.75rem;
}
@media (min-width: 768px) {
  .quality-preview.comparing {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 767px) {
  :global(.modal-content:has(.quality-preview)) {
    max-width: 100%;
    height: 96dvh;
  }
  .quality-preview.comparing {
    grid-auto-rows: minmax(60dvh, 1fr);
  }
}
:global(.modal-overlay:has(.quality-preview.fullscreen)) {
  padding: 0;
}
:global(.modal-content:has(.quality-preview.fullscreen)) {
  max-width: 100%;
  height: 100dvh;
  max-height: 100dvh;
  border-radius: 0;
}
</style>

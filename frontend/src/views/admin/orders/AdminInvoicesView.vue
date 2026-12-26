<template>
  <AppLayout>
    <div class="space-y-4">
      <!-- Header -->
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <h1 class="text-xl font-semibold text-gray-900 dark:text-white">{{ t('invoiceCenter.admin.title') }}</h1>
          <p class="mt-1 text-sm surface-muted">{{ t('invoiceCenter.admin.subtitle') }}</p>
        </div>
        <div class="flex items-center gap-2">
          <button type="button" class="btn btn-secondary btn-sm" @click="openSettings">
            <Icon name="cog" size="sm" />
            <span>{{ t('invoiceCenter.admin.settingsButton') }}</span>
          </button>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="fetchList">
            <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            <span>{{ t('common.refresh') }}</span>
          </button>
        </div>
      </div>

      <!-- Stats -->
      <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div class="card p-4">
          <div class="text-xs surface-muted">{{ t('invoiceCenter.admin.stats.pending') }}</div>
          <div class="mt-1.5 flex items-baseline justify-between gap-2">
            <span class="text-xl font-bold tabular-nums text-amber-600 dark:text-amber-400">
              <span v-for="(amount, currency) in stats.pending_by_currency" :key="currency" class="block break-all">{{ currency }} {{ amount.toFixed(2) }}</span>
              <span v-if="!Object.keys(stats.pending_by_currency).length">0.00</span>
            </span>
            <span class="text-xs surface-muted">{{ t('invoiceCenter.admin.stats.countSuffix', { count: stats.pending_count }) }}</span>
          </div>
        </div>
        <div class="card p-4">
          <div class="text-xs surface-muted">{{ t('invoiceCenter.admin.stats.issued') }}</div>
          <div class="mt-1.5 flex items-baseline justify-between gap-2">
            <span class="text-xl font-bold tabular-nums text-emerald-600 dark:text-emerald-400">
              <span v-for="(amount, currency) in stats.issued_by_currency" :key="currency" class="block break-all">{{ currency }} {{ amount.toFixed(2) }}</span>
              <span v-if="!Object.keys(stats.issued_by_currency).length">0.00</span>
            </span>
            <span class="text-xs surface-muted">{{ t('invoiceCenter.admin.stats.countSuffix', { count: stats.issued_count }) }}</span>
          </div>
        </div>
        <div class="card p-4">
          <div class="text-xs surface-muted">{{ t('invoiceCenter.admin.stats.rejected') }}</div>
          <div class="mt-1.5 text-xl font-bold tabular-nums text-gray-900 dark:text-white">
            {{ stats.rejected_count }}
          </div>
        </div>
        <button type="button" class="card p-4 text-left transition-colors hover:surface-hover" @click="openSettings">
          <div class="text-xs surface-muted">{{ t('invoiceCenter.admin.stats.minAmount') }}</div>
          <div class="mt-1.5 text-xl font-bold tabular-nums text-primary-600 dark:text-primary-400">
            {{ settings.min_amount.toFixed(2) }}
          </div>
        </button>
      </div>

      <!-- Filters -->
      <div class="card p-4">
        <div class="flex flex-wrap items-center gap-3">
          <div class="relative min-w-[240px] flex-1 sm:max-w-md">
            <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 surface-muted" />
            <input
              v-model="keyword"
              type="text"
              class="input w-full pl-9"
              :placeholder="t('invoiceCenter.admin.searchPlaceholder')"
              @keydown.enter="handleSearch"
            />
          </div>
          <div class="w-40">
            <Select v-model="statusFilter" :options="statusOptions" @change="handleSearch" />
          </div>
          <button type="button" class="btn btn-secondary" :disabled="loading" :title="t('common.refresh')" @click="fetchList">
            <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
          </button>
        </div>
      </div>

      <!-- Table card -->
      <div class="card overflow-hidden">
        <div v-if="loading && items.length === 0" class="divide-y divide-[var(--surface-edge)]">
          <div v-for="i in 4" :key="i" class="space-y-2 px-5 py-4">
            <Skeleton :width="'36%'" :height="15" />
            <Skeleton :width="'58%'" :height="12" />
          </div>
        </div>

        <div v-else-if="items.length === 0" class="p-8">
          <EmptyState :title="t('invoiceCenter.admin.emptyTitle')" :description="t('invoiceCenter.admin.emptyDesc')" />
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-[var(--surface-edge)] text-sm">
            <thead>
              <tr class="text-left text-xs font-medium surface-muted">
                <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.admin.cols.requestInfo') }}</th>
                <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.admin.cols.user') }}</th>
                <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.admin.cols.titleInfo') }}</th>
                <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.admin.cols.orders') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-right">{{ t('invoiceCenter.admin.cols.amount') }}</th>
                <th class="whitespace-nowrap px-4 py-3">{{ t('invoiceCenter.admin.cols.status') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-right">{{ t('invoiceCenter.admin.cols.actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[var(--surface-edge)]">
              <tr v-for="row in items" :key="row.id" class="transition-colors hover:surface-hover">
                <td class="whitespace-nowrap px-4 py-3.5 align-top">
                  <div class="font-mono text-sm font-medium text-gray-900 dark:text-white">{{ row.request_no }}</div>
                  <div class="mt-0.5 text-xs surface-muted">{{ formatInvoiceDateTime(row.created_at) }}</div>
                  <div v-if="row.invoice_no" class="mt-1 font-mono text-xs text-emerald-700 dark:text-emerald-400">
                    {{ row.invoice_no }}
                  </div>
                </td>
                <td class="max-w-[200px] px-4 py-3.5 align-top">
                  <div class="truncate font-medium text-gray-900 dark:text-white" :title="row.user_email || row.user_name">
                    {{ row.user_email || row.user_name || `#${row.user_id}` }}
                  </div>
                  <div class="mt-0.5 text-xs surface-muted">#{{ row.user_id }}</div>
                </td>
                <td class="max-w-xs px-4 py-3.5 align-top">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span
                      class="inline-flex items-center rounded px-1.5 py-0.5 text-[11px] font-medium"
                      :class="row.title_type === 'enterprise'
                        ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
                        : 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-dark-200'"
                    >
                      {{ t(row.title_type === 'enterprise' ? 'invoiceCenter.apply.typeEnterprise' : 'invoiceCenter.apply.typePersonal') }}
                    </span>
                    <span class="truncate font-medium text-gray-900 dark:text-white" :title="row.title_name">{{ row.title_name }}</span>
                  </div>
                  <div v-if="row.tax_id" class="mt-0.5 font-mono text-xs surface-muted">{{ row.tax_id }}</div>
                  <div class="mt-0.5 truncate text-xs surface-muted" :title="row.recipient_email">{{ row.recipient_email }}</div>
                </td>
                <td class="whitespace-nowrap px-4 py-3.5 align-top">
                  <div v-if="row.items && row.items.length > 0" class="space-y-0.5">
                    <div class="font-mono text-xs text-gray-800 dark:text-dark-100">{{ row.items[0]?.order_no }}</div>
                    <div v-if="row.items.length > 1" class="text-xs text-primary-600 dark:text-primary-400">
                      {{ t('invoiceCenter.records.moreOrders', { count: row.items.length - 1 }) }}
                    </div>
                  </div>
                </td>
                <td class="whitespace-nowrap px-4 py-3.5 text-right align-top font-semibold tabular-nums text-gray-900 dark:text-white">
                  {{ formatInvoiceMoney(row.total_amount, row.currency) }}
                </td>
                <td class="whitespace-nowrap px-4 py-3.5 align-top">
                  <div class="inline-flex items-center gap-1.5 text-xs font-medium" :class="statusTextClass(row.status)">
                    <span class="h-1.5 w-1.5 rounded-full" :class="statusDotClass(row.status)" />
                    <span>{{ t(`invoiceCenter.records.status.${row.status}`) }}</span>
                  </div>
                  <div v-if="row.status === 'issued' && row.email_sent_at" class="mt-1 text-[11px] text-emerald-600 dark:text-emerald-400">
                    {{ t('invoiceCenter.records.emailSent') }}
                  </div>
                  <div
                    v-else-if="row.status === 'issued' && row.email_error"
                    class="mt-1 max-w-[160px] truncate text-[11px] text-amber-600 dark:text-amber-400"
                    :title="row.email_error"
                  >
                    {{ t('invoiceCenter.records.emailFailed') }}
                  </div>
                  <div
                    v-if="row.status === 'rejected' && row.reject_reason"
                    class="mt-1 max-w-[160px] truncate text-[11px] text-red-600 dark:text-red-400"
                    :title="row.reject_reason"
                  >
                    {{ row.reject_reason }}
                  </div>
                </td>
                <td class="whitespace-nowrap px-4 py-3.5 text-right align-top">
                  <div class="flex flex-wrap items-center justify-end gap-1.5">
                    <template v-if="row.status === 'pending'">
                      <button type="button" class="table-action text-primary-600 dark:text-primary-400" @click="openDeliveryDialog(row, 'issue')">
                        <Icon name="checkCircle" size="sm" />
                        <span>{{ t('invoiceCenter.admin.issueButton') }}</span>
                      </button>
                      <button type="button" class="table-action table-action-danger" @click="openRejectDialog(row)">
                        <Icon name="x" size="sm" />
                        <span>{{ t('invoiceCenter.admin.rejectButton') }}</span>
                      </button>
                    </template>
                    <template v-else-if="row.status === 'issued'">
                      <button
                        v-if="row.has_file"
                        type="button"
                        class="table-action text-primary-600 dark:text-primary-400"
                        :disabled="downloadingId === row.id"
                        @click="handleDownload(row)"
                      >
                        <Icon name="download" size="sm" />
                        <span>{{ t('invoiceCenter.records.downloadFile') }}</span>
                      </button>
                      <a
                        v-if="row.download_url"
                        :href="row.download_url"
                        target="_blank"
                        rel="noopener noreferrer"
                        class="table-action text-primary-600 dark:text-primary-400"
                      >
                        <Icon name="externalLink" size="sm" />
                        <span>{{ t('invoiceCenter.records.openLink') }}</span>
                      </a>
                      <button type="button" class="table-action" @click="openDeliveryDialog(row, 'update')">
                        <Icon name="edit" size="sm" />
                        <span>{{ t('invoiceCenter.admin.updateDeliveryButton') }}</span>
                      </button>
                      <button
                        v-if="row.recipient_email"
                        type="button"
                        class="table-action"
                        :disabled="resendingId === row.id"
                        @click="handleResendEmail(row)"
                      >
                        <Icon name="mail" size="sm" />
                        <span>{{ t('invoiceCenter.admin.resendEmailButton') }}</span>
                      </button>
                    </template>
                    <button type="button" class="table-action" @click="detailTarget = row">
                      <span>{{ t('invoiceCenter.records.detail') }}</span>
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <Pagination
          v-if="pagination.total > 0"
          embedded
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
      </div>
    </div>

    <!-- Issue / Update Delivery Dialog -->
    <BaseDialog
      :show="!!deliveryTarget"
      :title="deliveryMode === 'issue' ? t('invoiceCenter.admin.issueDialogTitle') : t('invoiceCenter.admin.updateDialogTitle')"
      width="wide"
      @close="deliveryTarget = null"
    >
      <form v-if="deliveryTarget" id="admin-invoice-delivery-form" class="space-y-4" @submit.prevent="submitDelivery">
        <!-- Quick copy billing card -->
        <div class="rounded-xl surface-inset p-4">
          <div class="mb-2.5 text-xs font-medium surface-muted">{{ t('invoiceCenter.admin.applicantCard') }}</div>
          <div class="grid grid-cols-1 gap-3 text-sm sm:grid-cols-2">
            <div>
              <div class="text-xs surface-muted">{{ t('invoiceCenter.apply.titleName') }}</div>
              <div class="mt-0.5 flex items-center gap-2">
                <span class="break-words font-medium text-gray-900 dark:text-white">{{ deliveryTarget.title_name }}</span>
                <button type="button" class="text-xs text-primary-600 hover:underline dark:text-primary-400" @click="copyText(deliveryTarget.title_name)">
                  {{ t('invoiceCenter.admin.copyValue') }}
                </button>
              </div>
            </div>
            <div v-if="deliveryTarget.tax_id">
              <div class="text-xs surface-muted">{{ t('invoiceCenter.apply.taxId') }}</div>
              <div class="mt-0.5 flex items-center gap-2">
                <span class="font-mono font-medium text-gray-900 dark:text-white">{{ deliveryTarget.tax_id }}</span>
                <button type="button" class="text-xs text-primary-600 hover:underline dark:text-primary-400" @click="copyText(deliveryTarget.tax_id)">
                  {{ t('invoiceCenter.admin.copyValue') }}
                </button>
              </div>
            </div>
            <div>
              <div class="text-xs surface-muted">{{ t('invoiceCenter.records.cols.amount') }}</div>
              <div class="mt-0.5 flex items-center gap-2">
                <span class="text-base font-bold tabular-nums text-gray-900 dark:text-white">
                  {{ formatInvoiceMoney(deliveryTarget.total_amount, deliveryTarget.currency) }}
                </span>
                <button type="button" class="text-xs text-primary-600 hover:underline dark:text-primary-400" @click="copyText(deliveryTarget.total_amount.toFixed(2))">
                  {{ t('invoiceCenter.admin.copyValue') }}
                </button>
              </div>
            </div>
            <div>
              <div class="text-xs surface-muted">{{ t('invoiceCenter.records.recipientEmail') }}</div>
              <div class="mt-0.5 flex items-center gap-2">
                <span class="break-all text-gray-900 dark:text-white">{{ deliveryTarget.recipient_email }}</span>
                <button type="button" class="text-xs text-primary-600 hover:underline dark:text-primary-400" @click="copyText(deliveryTarget.recipient_email)">
                  {{ t('invoiceCenter.admin.copyValue') }}
                </button>
              </div>
            </div>
            <div v-if="deliveryTarget.user_remark" class="sm:col-span-2">
              <div class="text-xs surface-muted">{{ t('invoiceCenter.records.userRemark') }}</div>
              <div class="mt-0.5 text-gray-800 dark:text-dark-100">{{ deliveryTarget.user_remark }}</div>
            </div>
          </div>
        </div>

        <!-- File upload -->
        <div>
          <label class="input-label">{{ t('invoiceCenter.admin.uploadLabel') }}</label>
          <div class="mt-1 flex flex-wrap items-center gap-3 rounded-xl border border-dashed border-[var(--surface-edge)] p-3.5">
            <input
              ref="fileInputRef"
              type="file"
              accept=".pdf,.ofd,.png,.jpg,.jpeg,.webp"
              class="hidden"
              @change="onFileSelected"
            />
            <button type="button" class="btn btn-secondary btn-sm" @click="fileInputRef?.click()">
              <Icon name="upload" size="sm" />
              <span>{{ deliveryForm.file || (deliveryTarget.has_file && !deliveryForm.remove_file) ? t('invoiceCenter.admin.replaceFile') : t('invoiceCenter.admin.chooseFile') }}</span>
            </button>
            <div class="min-w-0 flex-1 text-xs">
              <div v-if="deliveryForm.file" class="flex items-center gap-2 font-medium text-gray-900 dark:text-white">
                <span class="truncate">{{ deliveryForm.file.name }}</span>
                <span class="shrink-0 surface-muted">({{ formatFileSize(deliveryForm.file.size) }})</span>
                <button type="button" class="shrink-0 text-red-600 hover:underline dark:text-red-400" @click="clearSelectedFile">
                  {{ t('common.remove') }}
                </button>
              </div>
              <div v-else-if="deliveryMode === 'update' && deliveryTarget.has_file && !deliveryForm.remove_file" class="flex flex-wrap items-center gap-2">
                <span class="truncate text-gray-800 dark:text-dark-100">
                  {{ t('invoiceCenter.admin.currentFile', { name: deliveryTarget.file_name || deliveryTarget.request_no }) }}
                </span>
                <button type="button" class="text-red-600 hover:underline dark:text-red-400" @click="deliveryForm.remove_file = true">
                  {{ t('invoiceCenter.admin.removeCurrentFile') }}
                </button>
              </div>
              <div v-else class="surface-muted">
                {{ t('invoiceCenter.admin.uploadHint', { max: formatFileSize(maxUploadBytes) }) }}
              </div>
            </div>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label class="input-label">{{ t('invoiceCenter.admin.invoiceNoLabel') }}</label>
            <input
              v-model="deliveryForm.invoice_no"
              type="text"
              maxlength="128"
              class="input mt-1 w-full font-mono"
              :placeholder="t('invoiceCenter.admin.invoiceNoPlaceholder')"
            />
          </div>
          <div>
            <label class="input-label">{{ t('invoiceCenter.admin.downloadUrlLabel') }}</label>
            <input
              v-model="deliveryForm.download_url"
              type="url"
              maxlength="1000"
              class="input mt-1 w-full"
              :placeholder="t('invoiceCenter.admin.downloadUrlPlaceholder')"
            />
          </div>
          <div class="sm:col-span-2">
            <label class="input-label">{{ t('invoiceCenter.admin.adminRemarkLabel') }}</label>
            <input
              v-model="deliveryForm.admin_remark"
              type="text"
              maxlength="1000"
              class="input mt-1 w-full"
              :placeholder="t('invoiceCenter.admin.adminRemarkPlaceholder')"
            />
          </div>
        </div>

        <label v-if="deliveryTarget.recipient_email" class="flex cursor-pointer items-center gap-2 text-sm text-gray-700 dark:text-dark-200">
          <input v-model="deliveryForm.send_email" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600" />
          <span>{{ t('invoiceCenter.admin.sendEmailCheckbox') }}</span>
        </label>

        <p class="text-xs surface-muted">{{ t('invoiceCenter.admin.deliveryHint') }}</p>
      </form>

      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="submitting" @click="deliveryTarget = null">{{ t('common.cancel') }}</button>
          <button type="submit" form="admin-invoice-delivery-form" class="btn btn-primary" :disabled="submitting || !canSubmitDelivery">
            {{ submitting ? t('common.processing') : t(deliveryMode === 'issue' ? 'invoiceCenter.admin.confirmIssue' : 'invoiceCenter.admin.confirmUpdate') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Reject Dialog -->
    <BaseDialog :show="!!rejectTarget" :title="t('invoiceCenter.admin.rejectDialogTitle')" width="normal" @close="rejectTarget = null">
      <div v-if="rejectTarget" class="space-y-4">
        <div class="rounded-xl surface-inset p-3.5 text-sm">
          <div class="font-mono font-medium text-gray-900 dark:text-white">{{ rejectTarget.request_no }}</div>
          <div class="mt-0.5 text-xs surface-muted">
            {{ rejectTarget.title_name }} · {{ formatInvoiceMoney(rejectTarget.total_amount, rejectTarget.currency) }}
          </div>
        </div>
        <div>
          <label class="input-label">{{ t('invoiceCenter.admin.rejectReasonLabel') }} <span class="text-red-500">*</span></label>
          <textarea
            v-model="rejectReason"
            rows="3"
            maxlength="500"
            class="input mt-1 w-full"
            :placeholder="t('invoiceCenter.admin.rejectReasonPlaceholder')"
          />
          <p class="mt-1 text-xs surface-muted">{{ t('invoiceCenter.admin.rejectReleaseHint') }}</p>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="submitting" @click="rejectTarget = null">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-danger" :disabled="submitting || !rejectReason.trim()" @click="submitReject">
            {{ submitting ? t('common.processing') : t('invoiceCenter.admin.confirmReject') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Detail Dialog -->
    <BaseDialog :show="!!detailTarget" :title="t('invoiceCenter.records.detailTitle')" width="wide" @close="detailTarget = null">
      <div v-if="detailTarget" class="space-y-4 text-sm">
        <div class="grid grid-cols-1 gap-3.5 rounded-xl surface-inset p-4 sm:grid-cols-2">
          <div>
            <div class="text-xs surface-muted">{{ t('invoiceCenter.admin.cols.requestInfo') }}</div>
            <div class="mt-0.5 font-mono font-medium text-gray-900 dark:text-white">{{ detailTarget.request_no }}</div>
            <div class="text-xs surface-muted">{{ formatInvoiceDateTime(detailTarget.created_at) }}</div>
          </div>
          <div>
            <div class="text-xs surface-muted">{{ t('invoiceCenter.admin.cols.user') }}</div>
            <div class="mt-0.5 font-medium text-gray-900 dark:text-white">{{ detailTarget.user_email || detailTarget.user_name }}</div>
            <div class="text-xs surface-muted">#{{ detailTarget.user_id }}</div>
          </div>
          <div>
            <div class="text-xs surface-muted">{{ t('invoiceCenter.apply.titleName') }}</div>
            <div class="mt-0.5 font-medium text-gray-900 dark:text-white">{{ detailTarget.title_name }}</div>
          </div>
          <div v-if="detailTarget.tax_id">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.apply.taxId') }}</div>
            <div class="mt-0.5 font-mono text-gray-900 dark:text-white">{{ detailTarget.tax_id }}</div>
          </div>
          <div>
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.recipientEmail') }}</div>
            <div class="mt-0.5 break-all text-gray-900 dark:text-white">{{ detailTarget.recipient_email }}</div>
          </div>
          <div>
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.cols.amount') }}</div>
            <div class="mt-0.5 text-lg font-bold tabular-nums text-gray-900 dark:text-white">
              {{ formatInvoiceMoney(detailTarget.total_amount, detailTarget.currency) }}
            </div>
          </div>
          <div v-if="detailTarget.invoice_no">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.invoiceNo') }}</div>
            <div class="mt-0.5 font-mono font-medium text-emerald-700 dark:text-emerald-400">{{ detailTarget.invoice_no }}</div>
          </div>
          <div v-if="detailTarget.reviewed_at">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.reviewedAt') }}</div>
            <div class="mt-0.5 text-gray-900 dark:text-white">{{ formatInvoiceDateTime(detailTarget.reviewed_at) }}</div>
          </div>
          <div v-if="detailTarget.user_remark" class="sm:col-span-2">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.userRemark') }}</div>
            <div class="mt-0.5 text-gray-800 dark:text-dark-100">{{ detailTarget.user_remark }}</div>
          </div>
          <div v-if="detailTarget.admin_remark" class="sm:col-span-2">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.adminRemark') }}</div>
            <div class="mt-0.5 text-gray-800 dark:text-dark-100">{{ detailTarget.admin_remark }}</div>
          </div>
          <div v-if="detailTarget.reject_reason" class="sm:col-span-2">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.rejectReason') }}</div>
            <div class="mt-0.5 text-red-600 dark:text-red-400">{{ detailTarget.reject_reason }}</div>
          </div>
          <div v-if="detailTarget.email_error" class="sm:col-span-2">
            <div class="text-xs surface-muted">{{ t('invoiceCenter.records.emailFailed') }}</div>
            <div class="mt-0.5 break-all text-xs text-amber-600 dark:text-amber-400">{{ detailTarget.email_error }}</div>
          </div>
        </div>

        <div class="space-y-2">
          <div class="text-xs font-medium surface-muted">{{ t('invoiceCenter.records.orderList') }}</div>
          <div class="divide-y divide-[var(--surface-edge)] rounded-xl border border-[var(--surface-edge)]">
            <div v-for="item in detailTarget.items" :key="item.id" class="flex items-center justify-between gap-3 px-3.5 py-2.5 text-xs">
              <div class="min-w-0">
                <span class="font-mono font-medium text-gray-900 dark:text-white">{{ item.order_no }}</span>
                <span class="ml-2 rounded bg-gray-100 px-1.5 py-0.5 text-[11px] text-gray-600 dark:bg-dark-700 dark:text-dark-300">
                  {{ t(item.order_kind === 'shop' ? 'invoiceCenter.orders.source.shop' : 'invoiceCenter.orders.source.payment') }}
                </span>
              </div>
              <span class="font-mono font-semibold tabular-nums text-gray-900 dark:text-white">
                {{ formatInvoiceMoney(item.amount, item.currency) }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex justify-end gap-2.5">
          <button
            v-if="detailTarget?.status === 'issued' && detailTarget.has_file"
            type="button"
            class="btn btn-primary"
            :disabled="downloadingId === detailTarget.id"
            @click="handleDownload(detailTarget)"
          >
            <Icon name="download" size="sm" />
            <span>{{ t('invoiceCenter.records.downloadFile') }}</span>
          </button>
          <button type="button" class="btn btn-secondary" @click="detailTarget = null">{{ t('common.close') }}</button>
        </div>
      </template>
    </BaseDialog>

    <!-- Settings Dialog -->
    <BaseDialog :show="settingsOpen" :title="t('invoiceCenter.admin.settingsDialogTitle')" width="normal" @close="settingsOpen = false">
      <form id="admin-invoice-settings-form" class="space-y-4" @submit.prevent="saveSettings">
        <div>
          <label class="input-label">{{ t('invoiceCenter.admin.minAmountLabel') }}</label>
          <input
            v-model.number="settingsForm.min_amount"
            type="number"
            step="0.01"
            min="0.01"
            max="1000000"
            required
            class="input mt-1 w-full font-mono tabular-nums"
            @wheel.prevent
          />
          <p class="mt-1 text-xs surface-muted">{{ t('invoiceCenter.admin.minAmountHint') }}</p>
        </div>
        <div>
          <div class="flex items-center justify-between">
            <label class="input-label mb-0">{{ t('invoiceCenter.admin.noticeLabel') }}</label>
            <button
              v-if="defaultNotice"
              type="button"
              class="text-xs text-primary-600 hover:underline dark:text-primary-400"
              @click="settingsForm.notice = defaultNotice"
            >
              {{ t('invoiceCenter.admin.resetNotice') }}
            </button>
          </div>
          <textarea v-model="settingsForm.notice" rows="6" maxlength="4000" class="input mt-1 w-full" />
          <p class="mt-1 text-xs surface-muted">{{ t('invoiceCenter.admin.noticeHint') }}</p>
        </div>
      </form>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="savingSettings" @click="settingsOpen = false">{{ t('common.cancel') }}</button>
          <button type="submit" form="admin-invoice-settings-form" class="btn btn-primary" :disabled="savingSettings">
            {{ savingSettings ? t('common.processing') : t('common.save') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import Skeleton from '@/components/common/Skeleton.vue'
import Icon from '@/components/icons/Icon.vue'
import {
  adminInvoiceAPI,
  type AdminInvoiceStats,
  type InvoiceRequest,
  type InvoiceRequestStatus,
  type InvoiceSettings,
} from '@/api/invoices'
import { useAppStore } from '@/stores'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatFileSize, formatInvoiceDateTime, formatInvoiceMoney } from '@/components/gotocc/invoices/invoiceFormat'

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const submitting = ref(false)
const keyword = ref('')
const statusFilter = ref<InvoiceRequestStatus | ''>('')
const items = ref<InvoiceRequest[]>([])
const pagination = reactive({ page: 1, page_size: 20, total: 0 })

const stats = reactive<AdminInvoiceStats>({
  pending_count: 0,
  pending_by_currency: {},
  issued_count: 0,
  issued_by_currency: {},
  rejected_count: 0,
  cancelled_count: 0,
})

const settings = reactive<InvoiceSettings>({ min_amount: 100, notice: '' })
const defaultNotice = ref('')
const maxUploadBytes = ref(10 * 1024 * 1024)

const deliveryTarget = ref<InvoiceRequest | null>(null)
const deliveryMode = ref<'issue' | 'update'>('issue')
const fileInputRef = ref<HTMLInputElement | null>(null)
const deliveryForm = reactive<{
  invoice_no: string
  download_url: string
  admin_remark: string
  send_email: boolean
  remove_file: boolean
  file: File | null
}>({
  invoice_no: '',
  download_url: '',
  admin_remark: '',
  send_email: true,
  remove_file: false,
  file: null,
})

const rejectTarget = ref<InvoiceRequest | null>(null)
const rejectReason = ref('')
const detailTarget = ref<InvoiceRequest | null>(null)
const downloadingId = ref<number | null>(null)
const resendingId = ref<number | null>(null)

const settingsOpen = ref(false)
const savingSettings = ref(false)
const settingsForm = reactive<InvoiceSettings>({ min_amount: 100, notice: '' })

const statusOptions = computed(() => [
  { value: '', label: t('invoiceCenter.records.status.all') },
  { value: 'pending', label: t('invoiceCenter.records.status.pending') },
  { value: 'issued', label: t('invoiceCenter.records.status.issued') },
  { value: 'rejected', label: t('invoiceCenter.records.status.rejected') },
  { value: 'cancelled', label: t('invoiceCenter.records.status.cancelled') },
])

function statusTextClass(status: InvoiceRequestStatus): string {
  switch (status) {
    case 'issued': return 'text-emerald-600 dark:text-emerald-400'
    case 'pending': return 'text-amber-600 dark:text-amber-400'
    case 'rejected': return 'text-red-600 dark:text-red-400'
    default: return 'surface-muted'
  }
}

function statusDotClass(status: InvoiceRequestStatus): string {
  switch (status) {
    case 'issued': return 'bg-emerald-500'
    case 'pending': return 'bg-amber-500'
    case 'rejected': return 'bg-red-500'
    default: return 'bg-gray-400'
  }
}

const canSubmitDelivery = computed(() => {
  if (!deliveryTarget.value) return false
  const hasExistingFile = deliveryMode.value === 'update' && deliveryTarget.value.has_file && !deliveryForm.remove_file
  const hasFile = Boolean(deliveryForm.file) || hasExistingFile
  return hasFile || Boolean(deliveryForm.download_url.trim()) || Boolean(deliveryForm.invoice_no.trim())
})

async function fetchList() {
  loading.value = true
  try {
    const res = await adminInvoiceAPI.listRequests({
      page: pagination.page,
      page_size: pagination.page_size,
      status: statusFilter.value || undefined,
      keyword: keyword.value.trim() || undefined,
    })
    items.value = res.items || []
    pagination.total = res.total || 0
    Object.assign(stats, res.stats)
    Object.assign(settings, res.settings)
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

async function loadSettingsMetadata() {
  try {
    const cfg = await adminInvoiceAPI.getSettings()
    settings.min_amount = cfg.min_amount
    settings.notice = cfg.notice
    defaultNotice.value = cfg.default_notice
    if (cfg.max_upload_bytes > 0) maxUploadBytes.value = cfg.max_upload_bytes
  } catch {
    // Non-blocking
  }
}

function handleSearch() {
  pagination.page = 1
  void fetchList()
}

function handlePageChange(page: number) {
  pagination.page = page
  void fetchList()
}

function handlePageSizeChange(size: number) {
  pagination.page_size = size
  pagination.page = 1
  void fetchList()
}

function openDeliveryDialog(row: InvoiceRequest, mode: 'issue' | 'update') {
  deliveryTarget.value = row
  deliveryMode.value = mode
  deliveryForm.invoice_no = row.invoice_no || ''
  deliveryForm.download_url = row.download_url || ''
  deliveryForm.admin_remark = row.admin_remark || ''
  deliveryForm.send_email = mode === 'issue'
  deliveryForm.remove_file = false
  deliveryForm.file = null
  if (fileInputRef.value) fileInputRef.value.value = ''
}

function onFileSelected(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] || null
  if (!file) return
  if (file.size > maxUploadBytes.value) {
    appStore.showError(t('invoiceCenter.errors.INVOICE_FILE_INVALID'))
    input.value = ''
    return
  }
  deliveryForm.file = file
  deliveryForm.remove_file = false
}

function clearSelectedFile() {
  deliveryForm.file = null
  if (fileInputRef.value) fileInputRef.value.value = ''
}

async function submitDelivery() {
  if (!deliveryTarget.value || !canSubmitDelivery.value || submitting.value) return
  submitting.value = true
  try {
    const payload = {
      invoice_no: deliveryForm.invoice_no.trim(),
      download_url: deliveryForm.download_url.trim(),
      admin_remark: deliveryForm.admin_remark.trim(),
      send_email: deliveryForm.send_email,
      remove_file: deliveryForm.remove_file,
      file: deliveryForm.file,
    }
    const updated = deliveryMode.value === 'issue'
      ? await adminInvoiceAPI.issue(deliveryTarget.value.id, payload)
      : await adminInvoiceAPI.updateDelivery(deliveryTarget.value.id, payload)

    if (deliveryForm.send_email && updated.email_error) {
      appStore.showWarning(t('invoiceCenter.admin.issuedEmailFailed', { error: updated.email_error }))
    } else {
      appStore.showSuccess(t(deliveryMode.value === 'issue' ? 'invoiceCenter.admin.issuedSuccess' : 'invoiceCenter.admin.updatedSuccess'))
    }
    deliveryTarget.value = null
    await fetchList()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    submitting.value = false
  }
}

function openRejectDialog(row: InvoiceRequest) {
  rejectTarget.value = row
  rejectReason.value = ''
}

async function submitReject() {
  if (!rejectTarget.value || !rejectReason.value.trim() || submitting.value) return
  submitting.value = true
  try {
    await adminInvoiceAPI.reject(rejectTarget.value.id, rejectReason.value.trim())
    appStore.showSuccess(t('invoiceCenter.admin.rejectedSuccess'))
    rejectTarget.value = null
    rejectReason.value = ''
    await fetchList()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    submitting.value = false
  }
}

async function handleResendEmail(row: InvoiceRequest) {
  resendingId.value = row.id
  try {
    await adminInvoiceAPI.resendEmail(row.id)
    appStore.showSuccess(t('invoiceCenter.admin.emailResent'))
    await fetchList()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    resendingId.value = null
  }
}

async function handleDownload(row: InvoiceRequest) {
  downloadingId.value = row.id
  try {
    await adminInvoiceAPI.downloadFile(row.id, row.file_name || `${row.request_no}.pdf`)
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    downloadingId.value = null
  }
}

async function openSettings() {
  await loadSettingsMetadata()
  settingsForm.min_amount = settings.min_amount
  settingsForm.notice = settings.notice
  settingsOpen.value = true
}

async function saveSettings() {
  if (savingSettings.value) return
  savingSettings.value = true
  try {
    const saved = await adminInvoiceAPI.updateSettings({
      min_amount: Number(settingsForm.min_amount),
      notice: settingsForm.notice.trim(),
    })
    settings.min_amount = saved.min_amount
    settings.notice = saved.notice
    appStore.showSuccess(t('invoiceCenter.admin.settingsSaved'))
    settingsOpen.value = false
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'invoiceCenter.errors', t('common.error')))
  } finally {
    savingSettings.value = false
  }
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    appStore.showSuccess(t('invoiceCenter.admin.copied'))
  } catch {
    appStore.showError(t('common.error'))
  }
}

onMounted(() => {
  void fetchList()
  void loadSettingsMetadata()
})
</script>

<template>
  <div v-if="mode === 'iframe'" class="card workspace-shell wallet-shop">
    <div class="wallet-shop-bar">
      <p class="min-w-0 flex-1 text-sm surface-muted">{{ t('walletCenter.shop.embedLead') }}</p>
      <a :href="url" target="_blank" rel="noopener noreferrer" class="btn btn-secondary btn-sm shrink-0"><Icon name="externalLink" size="sm" />{{ t('walletCenter.shop.openNewTab') }}</a>
    </div>
    <iframe :src="url" :title="t('walletCenter.shop.method')" referrerpolicy="no-referrer" sandbox="allow-scripts allow-forms allow-same-origin allow-popups allow-popups-to-escape-sandbox" class="wallet-shop-frame" />
  </div>
  <section v-else class="card workspace-shell wallet-shop-card">
    <p class="text-sm surface-muted">{{ t('walletCenter.shop.cardLead') }}</p>
    <a :href="url" target="_blank" rel="noopener noreferrer" class="btn btn-primary shrink-0 whitespace-nowrap"><Icon name="externalLink" size="sm" />{{ t('walletCenter.shop.open') }}</a>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'

// 地址和打开方式取自公开设置。地址原样使用，不附带站点令牌、身份或页面地址。
const { t } = useI18n()
const appStore = useAppStore()
const url = computed(() => appStore.cachedPublicSettings!.payment_redeem_purchase_url)
const mode = computed(() => appStore.cachedPublicSettings!.payment_redeem_purchase_mode)
</script>

<style scoped>
.wallet-shop { overflow: hidden; border-radius: var(--surface-radius); }
.wallet-shop-bar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; padding: 10px 16px; border-bottom: 1px solid var(--surface-edge); }
.wallet-shop-frame { display: block; width: 100%; height: max(100dvh, 960px); border: 0; background: #fff; }
.wallet-shop-card { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 16px; padding: 20px 24px; border-radius: var(--surface-radius); }
</style>

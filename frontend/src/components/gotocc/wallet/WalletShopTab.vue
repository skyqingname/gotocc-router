<template>
  <!-- 小铺充值：后台「兑换码购买」填的地址。内嵌时整块是小铺页面，新窗口时是一张卡片。 -->
  <div v-if="mode === 'iframe'" class="card workspace-shell wallet-shop">
    <div class="wallet-shop-bar">
      <p class="min-w-0 flex-1 text-sm surface-muted">{{ t('walletCenter.shop.embedLead') }}</p>
      <a :href="url" target="_blank" rel="noopener noreferrer" class="btn btn-secondary btn-sm shrink-0"><Icon name="externalLink" size="sm" />{{ t('walletCenter.shop.openNewTab') }}</a>
    </div>
    <iframe :src="url" :title="t('walletCenter.tabs.shop')" referrerpolicy="no-referrer" sandbox="allow-scripts allow-forms allow-same-origin allow-popups allow-popups-to-escape-sandbox" class="wallet-shop-frame" />
  </div>
  <div v-else class="workspace-scroll wallet-scroll">
    <section class="card workspace-shell wallet-shop-card">
      <div class="min-w-0 flex-1">
        <h2 class="text-lg font-semibold">{{ t('walletCenter.tabs.shop') }}</h2>
        <p class="mt-2 text-sm surface-muted">{{ t('walletCenter.shop.cardLead') }}</p>
      </div>
      <a :href="url" target="_blank" rel="noopener noreferrer" class="btn btn-primary shrink-0 whitespace-nowrap"><Icon name="externalLink" size="sm" />{{ t('walletCenter.shop.open') }}</a>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'

// 地址和打开方式取自公开设置（选项卡只在开着兑换码购买且填了地址时出现）。地址原样使用，不附带站点令牌、身份或页面地址。
const { t } = useI18n()
const appStore = useAppStore()
const url = computed(() => appStore.cachedPublicSettings!.payment_redeem_purchase_url)
const mode = computed(() => appStore.cachedPublicSettings!.payment_redeem_purchase_mode)
</script>

<style scoped>
.wallet-shop { display: flex; min-height: 0; flex: 1; flex-direction: column; overflow: hidden; border-radius: var(--surface-radius); }
.wallet-shop-bar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; padding: 10px 16px; border-bottom: 1px solid var(--surface-edge); }
.wallet-shop-frame { display: block; width: 100%; min-height: 70vh; flex: 1; border: 0; background: #fff; }
.wallet-shop-card { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 16px; padding: 20px 24px; border-radius: var(--surface-radius); }
</style>

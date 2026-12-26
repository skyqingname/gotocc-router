<template>
  <AppLayout appearance="user">
    <div
      data-testid="profile-shell"
      class="space-y-6"
    >
      <ProfileInfoCard
        :user="user"
        :group-balances="groupBalances"
        :linuxdo-enabled="linuxdoOAuthEnabled"
        :dingtalk-enabled="dingtalkOAuthEnabled"
        :oidc-enabled="oidcOAuthEnabled"
        :oidc-provider-name="oidcOAuthProviderName"
        :wechat-enabled="wechatOAuthEnabled"
        :wechat-open-enabled="wechatOAuthOpenEnabled"
        :wechat-mp-enabled="wechatOAuthMPEnabled"
      />

      <div
        v-if="contactInfo"
        class="card workspace-shell bg-primary-50/[0.15] p-6 dark:bg-primary-900/20"
      >
        <div class="flex items-center gap-4">
          <div class="shrink-0 rounded-xl bg-primary-100/[0.15] p-3 text-primary-600">
            <Icon name="chat" size="lg" />
          </div>
          <div class="min-w-0">
            <h3 class="font-semibold text-primary-800 dark:text-primary-200">
              {{ t('common.contactSupport') }}
            </h3>
            <p class="break-words text-sm font-medium [overflow-wrap:anywhere]">{{ contactInfo }}</p>
          </div>
        </div>
      </div>

      <ProfilePasswordForm class="workspace-shell" />

      <ProfileBalanceNotifyCard
        id="balance-notify"
        class="workspace-shell"
        v-if="user && balanceLowNotifyEnabled && !user.reseller_customer"
        :enabled="user.balance_notify_enabled ?? true"
        :threshold="user.balance_notify_threshold"
        :extra-emails="user.balance_notify_extra_emails ?? []"
        :system-default-threshold="systemDefaultThreshold"
        :user-email="user.email"
      />

      <ProfileTotpCard class="workspace-shell" />
      <ProfilePasskeyCard class="workspace-shell" :enabled="passkeyEnabled" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import ProfileBalanceNotifyCard from '@/components/user/profile/ProfileBalanceNotifyCard.vue'
import ProfileInfoCard from '@/components/user/profile/ProfileInfoCard.vue'
import ProfilePasswordForm from '@/components/user/profile/ProfilePasswordForm.vue'
import ProfileTotpCard from '@/components/user/profile/ProfileTotpCard.vue'
import ProfilePasskeyCard from '@/components/user/profile/ProfilePasskeyCard.vue'
import { isWeChatWebOAuthEnabled } from '@/api/auth'
import { redeemAPI, type GroupBalanceSummary } from '@/api/redeem'
import { supportRequestGeneration } from '@/utils/adminSupportContext'
import { useAppStore } from '@/stores/app'
import { useUserView as useAuthStore } from '@/composables/useUserView'

const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const user = computed(() => authStore.user)

const contactInfo = ref('')
const groupBalances = ref<GroupBalanceSummary[]>([])
const balanceLowNotifyEnabled = ref(false)
const systemDefaultThreshold = ref(0)
const linuxdoOAuthEnabled = ref(false)
const dingtalkOAuthEnabled = ref(false)
const wechatOAuthEnabled = ref(false)
const wechatOAuthOpenEnabled = ref<boolean | undefined>(undefined)
const wechatOAuthMPEnabled = ref<boolean | undefined>(undefined)
const oidcOAuthEnabled = ref(false)
const oidcOAuthProviderName = ref('OIDC')
const passkeyEnabled = ref(false)

// 从控制台余额提醒条「设置邮件提醒」进来（或已在本页时点它，只变锚点）时滚到余额提醒卡片。
// 窄屏滚动的是整个窗口，路由每次跳转后会把窗口滚回顶部（router scrollBehavior）；
// 放到下一轮任务里执行，排在路由的滚动之后。
function scrollToBalanceNotify() {
  if (balanceLowNotifyEnabled.value && route.hash === '#balance-notify') {
    void nextTick(() => window.setTimeout(() => document.getElementById('balance-notify')!.scrollIntoView({ block: 'start', behavior: 'smooth' })))
  }
}
watch(() => route.hash, scrollToBalanceNotify)
let disposed = false
const scope = supportRequestGeneration()
const current = () => !disposed && scope === supportRequestGeneration()
const loadGroupBalances = async () => {
  try {
    const balances = await redeemAPI.getGroupBalances()
    if (current()) groupBalances.value = balances
  } catch (error) {
    console.error('Failed to load group balances:', error)
  }
}

onMounted(async () => {
  const profileRefresh = authStore.refreshUser().catch((error) => {
    console.error('Failed to refresh profile:', error)
  })
  const groupBalancesLoad = loadGroupBalances()

  const settingsLoad = appStore.fetchPublicSettings()
    .then((settings) => {
      if (!settings) {
        return
      }
      contactInfo.value = settings.contact_info || ''
      balanceLowNotifyEnabled.value = settings.balance_low_notify_enabled ?? false
      systemDefaultThreshold.value = settings.balance_low_notify_threshold ?? 0
      scrollToBalanceNotify()
      linuxdoOAuthEnabled.value = settings.linuxdo_oauth_enabled ?? false
      dingtalkOAuthEnabled.value = settings.dingtalk_oauth_enabled ?? false
      wechatOAuthEnabled.value = isWeChatWebOAuthEnabled(settings)
      wechatOAuthOpenEnabled.value = typeof settings.wechat_oauth_open_enabled === 'boolean'
        ? settings.wechat_oauth_open_enabled
        : undefined
      wechatOAuthMPEnabled.value = typeof settings.wechat_oauth_mp_enabled === 'boolean'
        ? settings.wechat_oauth_mp_enabled
        : undefined
      oidcOAuthEnabled.value = settings.oidc_oauth_enabled ?? false
      oidcOAuthProviderName.value = settings.oidc_oauth_provider_name || 'OIDC'
      passkeyEnabled.value = settings.passkey_enabled === true
    })
    .catch((error) => {
      console.error('Failed to load settings:', error)
    })

  await Promise.all([profileRefresh, settingsLoad, groupBalancesLoad])
})
onBeforeUnmount(() => { disposed = true })
</script>

import { computed, reactive, ref, shallowRef, watch, type Ref } from 'vue'
import { useIntervalFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { shopAPI, type ShopOrder, type ShopRecharge } from '@/api/shop'
import { getPaymentPopupFeatures } from '@/components/payment/providerConfig'
import { RECHARGE_AMOUNTS } from '@/components/payment/rechargeAmounts'
import { useUserView } from '@/composables/useUserView'
import { useAppStore } from '@/stores/app'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { isMobileDevice } from '@/utils/device'
import shopConfig from '../../../../../card-shop.json'
import { buyable, planFor } from './shopPlan'

// 只有用户选中站内小铺才加载商品。商品、活动和最近订单由同一接口返回。
export function useShopRecharge(active: Readonly<Ref<boolean>>, amount: Ref<number | null>) {
  const { t } = useI18n()
  const app = useAppStore()
  const view = useUserView()
  const catalog = shallowRef<ShopRecharge | null>(null)
  const products = computed(() => catalog.value?.products ?? [])
  const orders = computed(() => catalog.value?.orders ?? [])
  const order = shallowRef<ShopOrder | null>(null)
  const loading = ref(false)
  const loadFailed = ref(false)
  const submitting = ref(false)
  const queryFailed = ref(false)
  const available = computed(() => products.value.filter(buyable))
  const amounts = computed(() => RECHARGE_AMOUNTS.filter(item => planFor(products.value, item.amount)))
  const min = computed(() => Math.min(...available.value.map(item => item.price * item.min_quantity)))
  const max = computed(() => Math.max(...available.value.map(item => item.price * item.max_quantity)))
  const plan = computed(() => amount.value ? planFor(products.value, amount.value) : null)
  const ready = computed(() => !loading.value && !loadFailed.value && available.value.length > 0)

  async function load() {
    if (loading.value) return
    loading.value = true
    loadFailed.value = false
    try {
      catalog.value = await shopAPI.getRecharge()
    } catch {
      loadFailed.value = true
    } finally {
      loading.value = false
    }
  }

  async function pay() {
    if (!plan.value || !ready.value || submitting.value) return
    submitting.value = true
    const { product, quantity } = plan.value
    // 在用户点击时先开窗口，避免等待下单后被浏览器拦截。仅有二维码时在本站扫码。
    const popup = window.open('', '_blank', isMobileDevice() ? '' : getPaymentPopupFeatures())
    if (popup) {
      popup.opener = null
      popup.document.title = t('walletCenter.shop.opening')
      popup.document.body.textContent = t('walletCenter.shop.opening')
    }
    try {
      const created = await shopAPI.createOrder(product.key, quantity)
      order.value = created
      if (popup && created.pay_url) popup.location.href = created.pay_url
      else popup?.close()
    } catch (err) {
      popup?.close()
      app.showError(extractI18nErrorMessage(err, t, 'walletCenter.shop.errors', t('walletCenter.shop.createFailed')))
      await load()
    } finally {
      submitting.value = false
    }
  }

  const { pause, resume } = useIntervalFn(refresh, shopConfig.order_poll_ms, { immediate: false })
  let refreshing = false
  async function refresh() {
    if (!order.value || refreshing) return
    refreshing = true
    const tradeNo = order.value.trade_no
    try {
      const latest = await shopAPI.getOrder(tradeNo)
      if (order.value?.trade_no === tradeNo) {
        order.value = latest
        queryFailed.value = false
      }
    } catch {
      if (order.value?.trade_no === tradeNo) queryFailed.value = true
    } finally {
      refreshing = false
    }
  }

  function follow(item: ShopOrder) {
    order.value = item
    if (item.status === 'pending' || item.status === 'paid') void refresh()
  }

  function leaveOrder() {
    order.value = null
    amount.value = null
    void load()
  }

  watch(active, enabled => {
    if (enabled && !order.value) void load()
  }, { immediate: true })
  watch([active, () => order.value?.status, queryFailed], ([enabled, status, failed]) => {
    if (enabled && !failed && (status === 'pending' || status === 'paid')) resume()
    else pause()
  })
  watch(() => order.value?.status, status => {
    if (!status) queryFailed.value = false
    if ((status === 'completed' || status === 'manual') && order.value!.credited_amount > 0) void view.refreshUser()
  })

  return reactive({ loading, loadFailed, ready, plan, amounts, min, max, submitting, queryFailed,
    catalog, orders, order, load, pay, follow, leaveOrder, refresh })
}

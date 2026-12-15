<template>
  <div class="method-selector">
    <span class="method-label">{{ t('payment.paymentMethod') }}</span>
    <div
      data-testid="payment-method-grid"
      class="method-grid"
    >
      <button
        v-for="method in sortedMethods"
        :key="method.type"
        type="button"
        :title="methodLabel(method)"
        :disabled="!method.available"
        :class="['keycap method-key min-w-0', { 'is-selected': method.available && selected === method.type }]"
        :style="{ '--keycap-accent': methodAccent(method.type) }"
        :aria-pressed="method.available && selected === method.type"
        @click="method.available && emit('select', method.type)"
      >
        <span class="keycap-shadow"></span>
        <span class="keycap-edge"></span>
        <span class="keycap-face method-key-face">
          <img :src="methodIcon(method.type)" :alt="methodLabel(method)" class="h-7 w-7 shrink-0 object-contain" />
          <span class="flex min-w-0 flex-col items-start gap-0.5 leading-none">
            <span data-testid="payment-method-label" class="block w-full truncate text-base font-bold">
              {{ methodLabel(method) }}
            </span>
            <span
              v-if="method.fee_rate > 0"
              class="text-[10px] tracking-wide surface-muted"
            >
              {{ t('payment.fee') }} {{ method.fee_rate }}%
            </span>
          </span>
          <span v-if="method.available && selected === method.type" class="keycap-check" aria-hidden="true"><Icon name="check" size="xs" :stroke-width="3" /></span>
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/keycap.css'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { METHOD_ORDER, isBuiltInAlipayMethod, isBuiltInWxpayMethod } from './providerConfig'
import alipayIcon from '@/assets/icons/alipay.svg'
import wxpayIcon from '@/assets/icons/wxpay.svg'
import stripeIcon from '@/assets/icons/stripe.svg'
import airwallexIcon from '@/assets/icons/airwallex.svg'
import paymentIcon from '@/assets/icons/payment.svg'
import Icon from '@/components/icons/Icon.vue'

export interface PaymentMethodOption {
  type: string
  display_name?: string
  fee_rate: number
  available: boolean
}

const props = defineProps<{
  methods: PaymentMethodOption[]
  selected: string
}>()

const emit = defineEmits<{
  select: [type: string]
}>()

const { t } = useI18n()

const METHOD_ICONS: Record<string, string> = {
  alipay: alipayIcon,
  wxpay: wxpayIcon,
  stripe: stripeIcon,
  airwallex: airwallexIcon,
  credit_card: paymentIcon,
}

const sortedMethods = computed(() => {
  const order: readonly string[] = METHOD_ORDER
  return [...props.methods].sort((a, b) => {
    const ai = order.indexOf(a.type)
    const bi = order.indexOf(b.type)
    return (ai === -1 ? 999 : ai) - (bi === -1 ? 999 : bi)
  })
})

function methodIcon(type: string): string {
  if (isBuiltInAlipayMethod(type)) return METHOD_ICONS.alipay
  if (isBuiltInWxpayMethod(type)) return METHOD_ICONS.wxpay
  if (type === 'airwallex') return METHOD_ICONS.airwallex
  return METHOD_ICONS[type] || paymentIcon
}

function methodLabel(method: PaymentMethodOption): string {
  return method.display_name || t(`payment.methods.${method.type}`, method.type)
}

// 选中时按键的描边、发光和勾用各支付方式的品牌色（RGB 三元组）；其他方式跟主题色。
function methodAccent(type: string): string | undefined {
  if (isBuiltInAlipayMethod(type)) return '2 169 241'
  if (isBuiltInWxpayMethod(type)) return '9 187 7'
  if (type === 'stripe') return '103 107 229'
  if (type === 'airwallex') return '255 107 61'
  return undefined
}
</script>

<style scoped>
/* 支付方式键：所在区域窄时两列（充值台、手机），宽时三到四列。 */
.method-selector { container: method-selector / inline-size; }
.method-label { display: block; margin-bottom: 4px; font-size: 14px; font-weight: 700; color: var(--surface-text); }
.method-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0 14px; }
@container method-selector (min-width: 560px) { .method-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
@container method-selector (min-width: 760px) { .method-grid { grid-template-columns: repeat(4, minmax(0, 1fr)); } }
.method-key { --keycap-depth: 8px; height: 60px; }
.method-key-face { gap: 10px; padding: 0 30px; }
</style>

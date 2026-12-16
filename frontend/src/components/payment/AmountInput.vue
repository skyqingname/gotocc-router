<template>
  <div class="amount-input">
    <!-- 充值台屏幕：左边自定义金额，右边由父组件放到账读数 -->
    <div class="amount-screen">
      <label class="amount-custom">
        <span class="amount-custom-label">{{ t('payment.customAmount') }}</span>
        <span class="amount-custom-field">
          <span class="amount-custom-symbol">{{ currencySymbol(currency) }}</span>
          <input
            type="text"
            inputmode="decimal"
            :value="customText"
            :placeholder="placeholderText"
            class="amount-custom-input"
            @input="handleInput"
          />
          <Icon name="edit" size="sm" class="amount-custom-edit" />
        </span>
      </label>
      <slot name="readout" />
    </div>

    <!-- 金额键：实体键帽，金额下面一行推荐语；选中的压下、变金色，不加勾，免得盖住数字 -->
    <div class="amount-keypad">
      <button
        v-for="{ amount: amt, hint } in filteredAmounts"
        :key="amt"
        type="button"
        :class="['keycap amount-key', { 'is-selected': modelValue === amt }]"
        :data-testid="`quick-amount-${amt}`"
        :aria-pressed="modelValue === amt"
        @click="selectAmount(amt)"
      >
        <span class="keycap-skirt"></span>
        <span class="keycap-face amount-key-face">
          <!-- 促销价签（单行）：仅命中档位的金额显示；红底白字、内圈点线、右侧圆孔、整体旋转 -->
          <span
            v-if="quoteFor(amt).percent > 0"
            class="pointer-events-none absolute -right-2 -top-3 z-10 rotate-12"
            data-testid="quick-amount-bonus-badge"
          >
            <span
              class="relative flex items-center gap-1 whitespace-nowrap rounded bg-red-600 py-0.5 pl-1.5 pr-1 text-[11px] font-extrabold leading-tight tracking-tight text-white shadow-md ring-2 ring-white before:pointer-events-none before:absolute before:inset-[2px] before:rounded-sm before:border before:border-dotted before:border-white/70 dark:bg-red-500 dark:ring-dark-800"
            >
              <span>{{ badgeText(amt) }}</span>
              <span class="console-data-mark h-1 w-1 shrink-0 rounded-full bg-white"></span>
            </span>
          </span>
          <span class="amount-key-value"><span class="amount-key-symbol">{{ currencySymbol(currency) }}</span>{{ amt.toLocaleString() }}</span>
          <span class="amount-key-hint" data-testid="quick-amount-hint">{{ t(`payment.amountHints.${hint}`) }}</span>
          <!-- 配置了优惠阶梯时，所有按钮在推荐语下面再加一行，保持高度一致：赠金显示到账积分，折扣显示折后实付 -->
          <span
            v-if="showSecondLine"
            :class="[
              'amount-key-note',
              quoteFor(amt).percent > 0 ? 'text-red-600 dark:text-red-300' : 'surface-muted',
            ]"
            data-testid="quick-amount-credited"
          >{{ secondLine(amt) }}</span>
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/keycap.css'
import Icon from '@/components/icons/Icon.vue'
import { withCreditUnit } from '@/utils/credits'
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RechargeBonusTier } from '@/types/payment'
import { formatRechargeBonusNumber, quoteRechargeBonus, type RechargeBonusMode } from '@/utils/rechargeBonus'
import { currencySymbol, formatPaymentAmount } from './currency'
import type { RechargeAmount } from './rechargeAmounts'

const props = withDefaults(defineProps<{
  /** 金额键：每档金额和推荐语 */
  amounts: RechargeAmount[]
  modelValue: number | null
  min?: number
  max?: number
  /** 充值优惠阶梯（按 min_amount 升序）；为空时不显示价签与第二行 */
  bonusTiers?: RechargeBonusTier[]
  /** 阶梯模式：bonus 赠金 / discount 折扣 */
  bonusMode?: RechargeBonusMode
  /** 支付币种（折扣模式第二行实付金额的币种与精度） */
  currency?: string
}>(), {
  min: 0,
  max: 0,
  bonusTiers: () => [],
  bonusMode: 'bonus',
  currency: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const { t } = useI18n()

const customText = ref('')

// 0 = no limit
const filteredAmounts = computed(() =>
  props.amounts.filter(({ amount }) => (props.min <= 0 || amount >= props.min) && (props.max <= 0 || amount <= props.max))
)

const showSecondLine = computed(() => props.bonusTiers.length > 0)

function currencyDigits(): number {
  if (!props.currency) return 2
  try {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency: props.currency }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function quoteFor(amt: number) {
  return quoteRechargeBonus(props.bonusTiers, amt, {
    mode: props.bonusMode,
    currencyDigits: currencyDigits(),
  })
}

// 价签文案：赠金「+20%」，折扣「20% OFF」
function badgeText(amt: number): string {
  const percent = formatRechargeBonusNumber(quoteFor(amt).percent)
  return props.bonusMode === 'discount' ? `${percent}% OFF` : `+${percent}%`
}

function secondLine(amt: number): string {
  const quote = quoteFor(amt)
  if (props.bonusMode === 'discount') {
    return t('payment.rechargeBonus.payShort', { amount: formatPaymentAmount(quote.payBase, props.currency) })
  }
  return t('payment.rechargeBonus.creditedShort', { amount: withCreditUnit(quote.credited.toFixed(2)) })
}

const placeholderText = computed(() => {
  if (props.min > 0 && props.max > 0) return `${props.min} - ${props.max}`
  if (props.min > 0) return `≥ ${props.min}`
  if (props.max > 0) return `≤ ${props.max}`
  return t('payment.enterAmount')
})

const AMOUNT_PATTERN = /^\d*(\.\d{0,2})?$/

function selectAmount(amt: number) {
  customText.value = String(amt)
  emit('update:modelValue', amt)
}

function handleInput(e: Event) {
  const input = e.target as HTMLInputElement
  const val = input.value
  if (!AMOUNT_PATTERN.test(val)) {
    input.value = customText.value
    return
  }
  customText.value = val
  if (val === '') {
    emit('update:modelValue', null)
    return
  }
  const num = parseFloat(val)
  if (!isNaN(num) && num > 0) {
    emit('update:modelValue', num)
  } else {
    emit('update:modelValue', null)
  }
}

watch(() => props.modelValue, (v) => {
  if (v !== null && String(v) !== customText.value) {
    customText.value = String(v)
  }
}, { immediate: true })
</script>

<style scoped>
.amount-input { container: amount-input / inline-size; }

/* 屏幕：凹进机身的一条，左边输入框，右边读数 */
.amount-screen {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 14px 24px;
  padding: 14px 18px 14px 22px;
  border-radius: calc(var(--surface-radius-card) * 2);
  background: linear-gradient(180deg, #f0e8dc 0%, #f5efe6 100%);
  box-shadow: inset 0 2px 5px rgb(120 90 50 / 15%), inset 0 0 0 1px rgb(150 120 80 / 10%), 0 1px 0 #ffffff;
}
.dark .amount-screen {
  background: linear-gradient(180deg, #1e1c1a 0%, #24221f 100%);
  box-shadow: inset 0 2px 6px rgb(0 0 0 / 55%), inset 0 0 0 1px rgb(0 0 0 / 30%), 0 1px 0 rgb(255 255 255 / 6%);
}
.amount-custom { display: flex; flex: 1 1 300px; min-width: 0; align-items: center; gap: 14px; }
.amount-custom-label { flex: none; font-size: 14px; font-weight: 700; color: var(--surface-text); }
.amount-custom-field { position: relative; display: block; flex: 1 1 auto; min-width: 0; max-width: 280px; }
.amount-custom-symbol {
  position: absolute;
  left: 16px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 18px;
  font-weight: 800;
  color: var(--surface-text);
  pointer-events: none;
}
.amount-custom-input {
  width: 100%;
  height: 50px;
  padding: 0 42px 0 38px;
  border: 1px solid rgb(150 120 80 / 14%);
  border-radius: calc(var(--surface-radius-card) * 1.25);
  background: #ffffff;
  color: var(--surface-text);
  font-size: 20px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  box-shadow: 0 1px 2px rgb(120 90 50 / 12%), 0 4px 10px -6px rgb(120 90 50 / 25%);
  outline: none;
}
.amount-custom-input::placeholder { color: var(--surface-muted); font-size: 15px; font-weight: 500; }
.amount-custom-input:focus { border-color: rgb(245 166 0 / 70%); box-shadow: 0 0 0 4px rgb(255 181 20 / 20%), 0 1px 2px rgb(120 90 50 / 12%); }
.dark .amount-custom-input { border-color: rgb(255 255 255 / 8%); background: #3a3632; box-shadow: 0 1px 2px rgb(0 0 0 / 40%); }
.amount-custom-edit { position: absolute; right: 16px; top: 50%; transform: translateY(-50%); color: var(--surface-muted); pointer-events: none; }

/* 金额键：六个一排，像键盘上的一排键；卡片窄时三个一排。金额字号随卡片宽度缩放。 */
.amount-keypad {
  --amount-columns: 6;
  --amount-gap: 18px;
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 18px var(--amount-gap);
  margin-top: 26px;
}
.amount-key {
  --keycap-wall: 22px;
  flex: 0 0 calc((100% - (var(--amount-columns) - 1) * var(--amount-gap)) / var(--amount-columns));
  min-width: 0;
  height: 124px;
}
.amount-key-face { flex-direction: column; gap: 7px; padding: 8px 6px; text-align: center; }
.amount-key-value {
  font-size: clamp(24px, 3.5cqi, 34px);
  font-style: italic;
  font-weight: 900;
  line-height: 1;
  letter-spacing: -.03em;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
.amount-key-symbol { margin-right: 1px; font-size: .78em; }
.amount-key-hint { display: block; font-size: 13px; font-weight: 700; line-height: 1.2; color: #7a6a55; }
.amount-key.is-selected .amount-key-hint { color: #8a5600; }
.dark .amount-key:not(.is-selected) .amount-key-hint { color: #b8afa3; }
.amount-key-note { display: block; font-size: 11px; font-weight: 600; line-height: 1.3; }
@container amount-input (max-width: 720px) {
  .amount-keypad { --amount-columns: 3; --amount-gap: 12px; gap: 14px var(--amount-gap); }
  .amount-key { --keycap-wall: 16px; --keycap-inset: 4px; --keycap-round: 1.25; height: 96px; }
  .amount-key-face { gap: 5px; }
  .amount-key-value { font-size: clamp(23px, 6.8cqi, 34px); }
  .amount-key-hint { font-size: 12px; }
}
</style>

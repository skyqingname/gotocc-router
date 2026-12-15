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
          <!-- 没按金额键时吉祥物趴在输入槽上：还没填金额就睡觉 -->
          <span v-if="!keySelected" class="amount-mascot amount-mascot--field"><RechargeMascot :sleeping="modelValue === null" /></span>
        </span>
      </label>
      <slot name="readout" />
    </div>

    <!-- 金额键：游戏机按键，选中的压下点亮，吉祥物趴在上面 -->
    <div class="amount-keypad">
      <button
        v-for="amt in filteredAmounts"
        :key="amt"
        type="button"
        :class="['keycap keycap-amber amount-key', { 'is-selected': modelValue === amt }]"
        :data-testid="`quick-amount-${amt}`"
        :aria-pressed="modelValue === amt"
        @click="selectAmount(amt)"
      >
        <span class="keycap-shadow"></span>
        <span class="keycap-edge"></span>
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
          <!-- 配置了优惠阶梯时，所有按钮都显示第二行，保持高度一致：赠金显示到账积分，折扣显示折后实付 -->
          <span
            v-if="showSecondLine"
            :class="[
              'amount-key-note',
              quoteFor(amt).percent > 0 ? 'text-red-600 dark:text-red-300' : 'surface-muted',
            ]"
            data-testid="quick-amount-credited"
          >{{ secondLine(amt) }}</span>
          <span v-if="modelValue === amt" class="keycap-check" aria-hidden="true"><Icon name="check" size="xs" :stroke-width="3" /></span>
          <span v-if="modelValue === amt" class="amount-mascot"><RechargeMascot /></span>
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/keycap.css'
import Icon from '@/components/icons/Icon.vue'
import RechargeMascot from './RechargeMascot.vue'
import { withCreditUnit } from '@/utils/credits'
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RechargeBonusTier } from '@/types/payment'
import { formatRechargeBonusNumber, quoteRechargeBonus, type RechargeBonusMode } from '@/utils/rechargeBonus'
import { currencySymbol, formatPaymentAmount } from './currency'

const props = withDefaults(defineProps<{
  amounts?: number[]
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
  amounts: () => [10, 20, 50, 100, 200, 500, 1000, 2000, 5000],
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
  props.amounts.filter((a) => (props.min <= 0 || a >= props.min) && (props.max <= 0 || a <= props.max))
)

const showSecondLine = computed(() => props.bonusTiers.length > 0)

// 当前金额正好是某个金额键时吉祥物趴在那个键上，否则趴在自定义金额的输入槽上。
const keySelected = computed(() => props.modelValue !== null && filteredAmounts.value.includes(props.modelValue))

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

/* 屏幕：凹进机身的一条，左边输入槽，右边读数 */
.amount-screen {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 14px 24px;
  padding: 16px 20px;
  border-radius: calc(var(--surface-radius-card) * 1.75);
  background: linear-gradient(180deg, #e9e0d2 0%, #f1eadf 100%);
  box-shadow: inset 0 3px 8px rgb(110 86 56 / 24%), inset 0 -1px 0 rgb(255 255 255 / 90%), 0 1px 0 rgb(255 255 255 / 70%);
}
.dark .amount-screen {
  background: linear-gradient(180deg, #191715 0%, #211e1b 100%);
  box-shadow: inset 0 3px 10px rgb(0 0 0 / 60%), inset 0 -1px 0 rgb(255 255 255 / 5%), 0 1px 0 rgb(255 255 255 / 6%);
}
.amount-custom { display: flex; flex: 1 1 300px; min-width: 0; align-items: center; gap: 14px; }
.amount-custom-label { flex: none; font-size: 14px; font-weight: 700; color: var(--surface-text); }
.amount-custom-field { position: relative; display: block; flex: 1 1 auto; min-width: 0; max-width: 300px; }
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
  height: 52px;
  padding: 0 42px 0 38px;
  border: 1px solid rgb(140 120 95 / 22%);
  border-radius: var(--surface-radius-card);
  background: linear-gradient(180deg, #ffffff, #fbf8f4);
  color: var(--surface-text);
  font-size: 22px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  box-shadow: 0 2px 0 rgb(140 120 95 / 18%), 0 6px 14px -8px rgb(70 52 30 / 30%), inset 0 1px 0 #ffffff;
  outline: none;
}
.amount-custom-input::placeholder { color: var(--surface-muted); font-size: 15px; font-weight: 500; }
.amount-custom-input:focus { border-color: rgb(255 181 20 / 80%); box-shadow: 0 0 0 4px rgb(255 181 20 / 22%), 0 2px 0 rgb(140 120 95 / 18%); }
.dark .amount-custom-input { border-color: rgb(255 255 255 / 10%); background: linear-gradient(180deg, #3d3834, #34302c); box-shadow: 0 2px 0 rgb(0 0 0 / 50%), inset 0 1px 0 rgb(255 255 255 / 8%); }
.amount-custom-edit { position: absolute; right: 16px; top: 50%; transform: translateY(-50%); color: var(--surface-muted); pointer-events: none; }

/* 金额键：五个一排、下一排错开居中，像键盘；卡片窄时三个一排 */
.amount-keypad {
  --amount-columns: 5;
  --amount-gap: 16px;
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 26px var(--amount-gap);
  margin-top: 44px;
}
@container amount-input (max-width: 640px) {
  .amount-keypad { --amount-columns: 3; --amount-gap: 12px; }
}
.amount-key {
  flex: 0 0 calc((100% - (var(--amount-columns) - 1) * var(--amount-gap)) / var(--amount-columns));
  min-width: 0;
  height: 92px;
}
.amount-key-face { flex-direction: column; gap: 4px; padding: 10px 8px; text-align: center; }
.amount-key-value {
  font-size: 32px;
  font-style: italic;
  font-weight: 900;
  line-height: 1;
  letter-spacing: -.035em;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
  text-shadow: 0 1px 0 rgb(255 255 255 / 70%);
}
.dark .amount-key:not(.is-selected) .amount-key-value { text-shadow: 0 1px 0 rgb(0 0 0 / 50%); }
.amount-key-symbol { margin-right: 2px; font-size: .64em; font-weight: 800; }
.amount-key-note { display: block; font-size: 11px; font-weight: 600; line-height: 1.3; }
@container amount-input (max-width: 640px) {
  .amount-key { height: 78px; }
  .amount-key-value { font-size: 22px; }
}

/* 吉祥物：图里 y=80 是键帽上沿，以下还有 1/5 的图高（宽 112 时约 19px）搭在键帽上 */
.amount-mascot { position: absolute; left: 50%; bottom: calc(100% - 19px); z-index: 2; width: 112px; margin-left: -56px; pointer-events: none; }
.amount-mascot--field { left: auto; right: 30px; bottom: calc(100% - 16px); width: 92px; margin-left: 0; }
@container amount-input (max-width: 640px) {
  .amount-mascot { width: 80px; margin-left: -40px; bottom: calc(100% - 13px); }
}
</style>

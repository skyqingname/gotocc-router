<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="show && pack && claim" class="modal-overlay wf-theme" :data-festive="festive || undefined" role="dialog" aria-modal="true" :aria-label="title" @click.self="emit('close')">
        <div ref="panel" tabindex="-1" class="modal-content wd" data-test="welfare-dialog">
          <button type="button" class="wd-close" :aria-label="t('common.close')" @click="emit('close')"><Icon name="x" size="md" /></button>
          <WelfareScene :label="formatPackAmount(claim.codes[0]!.amount)" :doubled="claim.doubled" :festive="festive" :animate="reveal" />

          <div class="wd-body" :data-reveal="reveal || undefined" :data-doubled="claim.doubled || undefined">
            <h3 class="wd-title">{{ title }}</h3>
            <p class="wd-lead">{{ lead }}</p>

            <ul class="wd-codes">
              <li v-for="item in claim.codes" :key="item.code" class="wd-code" :data-used="item.used || undefined">
                <span class="wd-amount">{{ formatPackAmount(item.amount) }}</span>
                <code>{{ item.code }}</code>
                <span v-if="item.used" class="wd-used"><Icon name="checkCircle" size="sm" />{{ t('welfare.dialog.used') }}</span>
                <button v-else type="button" class="wd-copy" :aria-label="t('welfare.dialog.copy')" :data-tip="t('welfare.dialog.copy')" @click="copyToClipboard(item.code, t('welfare.dialog.copied'))"><Icon name="copy" size="sm" /></button>
              </li>
            </ul>

            <button v-if="unused.length" v-support-readonly type="button" class="wf-button wd-redeem" data-test="welfare-redeem" :disabled="redeeming" :data-busy="redeeming || undefined" @click="redeem">
              {{ redeeming ? t('welfare.dialog.redeeming') : t('welfare.dialog.redeem', { amount: formatPackAmount(unusedAmount) }) }}
            </button>
            <p v-else class="wd-done" data-test="welfare-redeemed"><Icon name="checkCircle" size="sm" />{{ t(festive === 'christmas' ? 'welfare.festive.redeemed' : 'welfare.dialog.redeemed', { amount: formatPackAmount(claim.total_amount) }) }}</p>
            <p class="wd-hint">{{ t(unused.length ? 'welfare.dialog.hint' : 'welfare.dialog.hintUsed') }}</p>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { FestiveTheme } from '@/components/gotocc/festive/festive'
import { redeemAPI } from '@/api/redeem'
import type { WelfarePack } from '@/api/welfare'
import { useClipboard } from '@/composables/useClipboard'
import { useDialogFocus } from '@/composables/useDialogFocus'
import { supportReadonly as vSupportReadonly } from '@/directives/supportReadonly'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorMessage } from '@/utils/apiError'
import WelfareScene from './WelfareScene.vue'
import { formatPackAmount } from './welfareFormat'

// 领取弹窗：上半幅是开礼盒的画面，下面列出兑换码，可以复制，也可以一键存进余额（逐个走兑换接口）。
const props = defineProps<{ show: boolean; pack: WelfarePack | null; reveal: boolean; festive: FestiveTheme | null }>()
const emit = defineEmits<{ close: []; redeemed: [pack: WelfarePack] }>()

const { t } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const { copyToClipboard } = useClipboard()
const panel = ref<HTMLElement | null>(null)
const redeeming = ref(false)
useDialogFocus(() => props.show, panel, () => emit('close'), () => true)

const claim = computed(() => props.pack?.claim ?? null)
const unused = computed(() => claim.value!.codes.filter(item => !item.used))
const unusedAmount = computed(() => unused.value.reduce((sum, item) => sum + item.amount, 0))
const title = computed(() => t(claim.value!.doubled ? 'welfare.dialog.titleDoubled' : 'welfare.dialog.title'))
const lead = computed(() => t(props.festive === 'christmas' ? 'welfare.festive.lead' : 'welfare.dialog.lead', {
  pack: props.pack!.title, n: claim.value!.codes.length, amount: formatPackAmount(claim.value!.codes[0]!.amount),
}))

async function redeem() {
  // 用户可以在到账前关闭弹窗，或切换到另一期的领取记录。
  const pack = props.pack!
  const original = pack.claim!
  redeeming.value = true
  const used = new Map<string, string>()
  try {
    for (const item of unused.value) {
      const result = await redeemAPI.redeem(item.code)
      used.set(item.code, result.used_at)
    }
  } catch (err) {
    app.showError(extractApiErrorMessage(err, t('welfare.dialog.redeemFailed')))
  } finally {
    const codes = original.codes.map(item => used.has(item.code) ? { ...item, used: true, used_at: used.get(item.code)! } : item)
    emit('redeemed', { ...pack, claim: { ...original, codes } })
    redeeming.value = false
    await auth.refreshUser()
  }
}
</script>

<style scoped>
.wd { position: relative; width: 100%; max-width: 30rem; overflow: hidden auto; padding: 0; }
.wd-close { position: absolute; right: 12px; top: 12px; z-index: 5; display: grid; height: 34px; width: 34px; place-items: center; border-radius: var(--surface-radius-control); color: #ffffff; background: rgb(20 14 8 / 34%); transition: background-color var(--motion-hover) var(--motion-ease); }
.wd-close:hover { background: rgb(20 14 8 / 54%); }
.wd-body { display: flex; flex-direction: column; align-items: center; padding: 22px 26px 24px; text-align: center; }
.wd-body[data-reveal] { animation: wd-in 460ms var(--motion-ease-fluid) 1500ms both; }
.wd-body[data-reveal][data-doubled] { animation-delay: 2350ms; }
@keyframes wd-in { from { opacity: 0; transform: translateY(12px); } }
.wd-title { font-size: 21px; font-weight: 750; letter-spacing: -.01em; color: var(--surface-text); }
.wd-lead { margin-top: 6px; font-size: 14px; line-height: 1.65; color: var(--surface-muted); }
.wd-codes { display: flex; width: 100%; flex-direction: column; gap: 8px; margin-top: 18px; }
.wd-code { display: flex; min-height: 52px; align-items: center; gap: 12px; border-radius: var(--surface-radius-item); padding: 8px 8px 8px 14px; text-align: left; background: var(--wf-soft); box-shadow: inset 0 0 0 1px var(--wf-edge); }
.wd-amount { flex: none; font-size: 17px; font-weight: 750; color: var(--wf-ink); }
.wd-code code { min-width: 0; flex: 1; overflow-wrap: anywhere; font-size: 12.5px; line-height: 1.5; color: var(--surface-text); user-select: all; }
.wd-code[data-used] code { color: var(--surface-muted); text-decoration: line-through; }
.wd-copy { display: grid; height: 34px; width: 34px; flex: none; place-items: center; border-radius: var(--surface-radius-control); color: var(--wf-ink); transition: background-color var(--motion-hover) var(--motion-ease); }
.wd-copy:hover { background: var(--wf-edge); }
.wd-used { display: inline-flex; flex: none; align-items: center; gap: 4px; padding-right: 8px; font-size: 12px; font-weight: 600; color: var(--wf-ok); }
.wd-redeem { width: 100%; margin-top: 16px; }
.wd-done { display: flex; align-items: center; gap: 6px; margin-top: 18px; font-size: 14px; font-weight: 650; color: var(--wf-ok); }
.wd-hint { margin-top: 10px; font-size: 12px; line-height: 1.6; color: var(--surface-muted); }
@media (max-width: 640px) { .wd-body { padding: 18px 16px 20px; } }
@media (prefers-reduced-motion: reduce) { .wd-body[data-reveal] { animation: none; } }
</style>

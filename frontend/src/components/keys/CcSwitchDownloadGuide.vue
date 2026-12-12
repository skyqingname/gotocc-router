<template>
  <section class="ccd" :class="{ 'ccd-entry': entry, 'ccd-dismissible': dismissible }" data-test="ccs-download">
    <div v-if="entry" class="ccd-strip">
      <span class="ccd-icon" aria-hidden="true"><Icon name="download" size="sm" /></span>
      <span class="ccd-strip-text">{{ t('keyConsole.ccs.download.entry') }}</span>
      <button type="button" class="btn btn-primary btn-sm ccd-strip-btn" :aria-expanded="open" data-test="ccs-download-toggle" @click="open = !open">
        {{ open ? t('keyConsole.ccs.download.entryCollapse') : t('keyConsole.ccs.download.entryAction') }}
        <Icon :name="open ? 'chevronUp' : 'chevronDown'" size="xs" />
      </button>
    </div>
    <div class="gc-collapse" :data-open="!entry || open" :inert="(entry && !open) || undefined">
      <div>
        <div class="ccd-body">
          <div class="ccd-top">
            <header v-if="!entry" class="ccd-head">
              <span class="ccd-icon ccd-icon-lg" aria-hidden="true"><Icon name="download" size="md" /></span>
              <div class="min-w-0 flex-1">
                <h3 class="ccd-title">{{ title ?? t('keyConsole.ccs.download.title') }}</h3>
                <p class="ccd-lead">{{ t('keyConsole.ccs.download.lead') }}</p>
              </div>
            </header>
            <p v-else class="ccd-lead">{{ t('keyConsole.ccs.download.lead') }}</p>
            <div class="ccd-actions">
              <a :href="officialUrl" target="_blank" rel="noopener" class="btn btn-primary btn-sm" data-test="ccs-download-official">
                <Icon name="download" size="sm" />{{ t('keyConsole.ccs.download.official') }}
              </a>
              <a :href="download.github_url" target="_blank" rel="noopener" class="ccd-link" data-test="ccs-download-github">
                {{ t('keyConsole.ccs.download.github') }}<Icon name="externalLink" size="xs" />
              </a>
              <button v-if="fold" type="button" class="ccd-link" :aria-expanded="osOpen" data-test="ccs-download-os-toggle" @click="osOpen = !osOpen">
                {{ t('keyConsole.ccs.download.pickPackage') }}<Icon :name="osOpen ? 'chevronUp' : 'chevronDown'" size="xs" />
              </button>
            </div>
          </div>
          <button v-if="dismissible" type="button" class="ccd-close" :aria-label="t('keyConsole.ccs.download.dismiss')" :title="t('keyConsole.ccs.download.dismiss')" data-test="ccs-download-dismiss" @click="emit('dismiss')">
            <Icon name="x" size="sm" />
          </button>
          <div class="gc-collapse" :data-open="!fold || osOpen" :inert="(fold && !osOpen) || undefined">
            <div>
              <ul class="ccd-os">
                <li>
                  <h4 class="ccd-os-name">Windows</h4>
                  <p class="ccd-os-hint">{{ t('keyConsole.ccs.download.os.windows') }}</p>
                </li>
                <li>
                  <h4 class="ccd-os-name">macOS</h4>
                  <p class="ccd-os-hint">{{ t('keyConsole.ccs.download.os.macos') }}</p>
                  <div class="ccd-cmd">
                    <code>{{ download.brew_command }}</code>
                    <button type="button" class="ccd-cmd-copy" :aria-label="t('keyConsole.ccs.download.copyCommand')" data-test="ccs-download-brew-copy" @click="copyCommand">
                      <Icon :name="copied ? 'check' : 'copy'" size="sm" />
                    </button>
                  </div>
                </li>
                <li>
                  <h4 class="ccd-os-name">Linux</h4>
                  <p class="ccd-os-hint">{{ t('keyConsole.ccs.download.os.linux') }}</p>
                </li>
              </ul>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import keyConsole from '../../../../key-console.json'
import consoleGuide from '../../../../console-guide.json'

// 「下载 CC Switch」引导：一键导入要先装好 CC Switch。entry 时先只露一条醒目的入口，点开才展开全文；
// fold 时各系统怎么选安装包收在「按系统选安装包」后面（密钥页顶部用，免得挤掉密钥列表）；
// 下载地址和安装命令在根目录 key-console.json 的 ccswitch.download。
defineProps<{ entry?: boolean; dismissible?: boolean; fold?: boolean; title?: string }>()
const emit = defineEmits<{ dismiss: [] }>()

const { t, locale } = useI18n()
const { copyToClipboard } = useClipboard()
const download = keyConsole.ccswitch.download
const officialUrl = computed(() => download.official_url[locale.value as keyof typeof download.official_url])
const open = ref(false)
const osOpen = ref(false)

const copied = ref(false)
let copiedTimer: number | undefined
async function copyCommand() {
  if (!(await copyToClipboard(download.brew_command, t('keyConsole.copied')))) return
  copied.value = true
  window.clearTimeout(copiedTimer)
  copiedTimer = window.setTimeout(() => { copied.value = false }, consoleGuide.tooltip.copied_ms)
}
</script>

<style scoped>
.ccd {
  position: relative; container-type: inline-size; border: 1px solid rgb(99 102 241 / 30%); border-radius: var(--surface-radius-card);
  background: linear-gradient(120deg, rgb(99 102 241 / 9%), rgb(139 92 246 / 7%) 60%, transparent), var(--surface-soft);
}
.dark .ccd { border-color: rgb(129 140 248 / 32%); background: linear-gradient(120deg, rgb(99 102 241 / 18%), rgb(139 92 246 / 12%) 60%, transparent), var(--surface-soft); }
.ccd-entry { border-radius: var(--surface-radius-control); }
.ccd-strip { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 10px; padding: 8px 8px 8px 10px; }
.ccd-strip-text { min-width: 0; flex: 1 1 12rem; font-size: 13px; font-weight: 600; line-height: 1.5; color: var(--surface-text); }
.ccd-strip-btn { flex: none; gap: 4px; }
.ccd-icon {
  display: inline-grid; height: 26px; width: 26px; flex: none; place-items: center; border-radius: 9999px;
  background: linear-gradient(135deg, theme('colors.primary.500'), theme('colors.accent.500')); color: white;
  box-shadow: 0 4px 12px -4px rgb(99 102 241 / 60%);
}
.ccd-icon-lg { height: 36px; width: 36px; border-radius: 10px; }
.ccd-body { position: relative; display: flex; flex-direction: column; padding: 14px 16px 16px; }
.ccd-top { display: flex; flex-wrap: wrap; align-items: center; gap: 12px 24px; }
.ccd-top > :first-child { min-width: 0; flex: 1 1 26rem; }
.ccd-dismissible .ccd-top { padding-right: 28px; }
.ccd-entry .ccd-body { padding: 4px 12px 12px; }
.ccd-head { display: flex; align-items: flex-start; gap: 12px; }
.ccd-title { font-size: 15px; font-weight: 700; color: var(--surface-text); }
.ccd-lead { margin-top: 2px; font-size: 13px; line-height: 1.7; color: var(--surface-muted); }
.ccd-close {
  position: absolute; top: 10px; right: 10px; display: grid; height: 28px; width: 28px; flex: none; place-items: center; border-radius: var(--surface-radius-tag); color: var(--surface-muted);
  transition: background-color var(--motion-fast) var(--motion-ease), color var(--motion-fast) var(--motion-ease);
}
.ccd-close:hover { background: var(--surface-hover); color: var(--surface-text); }
.ccd-actions { display: flex; flex: 0 1 auto; flex-wrap: wrap; align-items: center; gap: 8px 16px; }
.ccd-actions .btn { gap: 6px; }
.ccd-link { display: inline-flex; align-items: center; gap: 4px; font-size: 13px; font-weight: 600; color: theme('colors.primary.600'); }
.dark .ccd-link { color: theme('colors.primary.300'); }
.ccd-link:hover { text-decoration: underline; }
.ccd-os { margin-top: 12px; display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.3fr) minmax(0, 1fr); gap: 8px; }
.ccd-os > li {
  display: flex; min-width: 0; flex-direction: column; gap: 4px; padding: 10px 12px;
  border: 1px solid var(--surface-edge); border-radius: var(--surface-radius-control); background: var(--surface-solid);
}
.ccd-os-name { font-size: 13px; font-weight: 700; color: var(--surface-text); }
.ccd-os-hint { font-size: 12px; line-height: 1.65; color: var(--surface-muted); }
.ccd-cmd {
  display: flex; align-items: center; gap: 4px; margin-top: 2px; padding: 4px 4px 4px 10px;
  border-radius: var(--surface-radius-tag); background: #16141f; color: #e9e7f5;
}
.ccd-cmd code { min-width: 0; flex: 1; overflow-x: auto; white-space: nowrap; scrollbar-width: none; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12px; line-height: 1.5; }
.ccd-cmd-copy {
  display: grid; height: 26px; width: 26px; flex: none; place-items: center; border-radius: var(--surface-radius-tag); color: #b9b5d0;
  transition: background-color var(--motion-fast) var(--motion-ease), color var(--motion-fast) var(--motion-ease);
}
.ccd-cmd-copy:hover { background: rgb(255 255 255 / 10%); color: white; }
/* 弹窗、步骤卡里放不下三栏时按容器宽度改成一栏。 */
@container (max-width: 40rem) {
  .ccd-os { grid-template-columns: minmax(0, 1fr); }
}
</style>

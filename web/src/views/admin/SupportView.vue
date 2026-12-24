<script setup lang="ts">
/**
 * Setup › Support details: this copy of MissionFlow and this browser as one
 * block of text, to paste when asking for help. The block is in English
 * whatever the app's language, for whoever helps.
 */
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import { language, t } from '../../i18n'

const server = ref('')
const error = ref('')
const copied = ref(false)
const block = ref<HTMLElement | null>(null)

const agent = navigator.userAgent
const size = `${window.innerWidth} x ${window.innerHeight}, at ${window.devicePixelRatio}x`
const zone = Intl.DateTimeFormat().resolvedOptions().timeZone
const spoken = navigator.language

onMounted(async () => {
  try {
    server.value = (await api.get<{ text: string }>('/admin/support-details')).text
  } catch (e) {
    error.value = (e as Error).message
  }
})

async function copy() {
  error.value = ''
  try {
    await navigator.clipboard.writeText(block.value?.textContent ?? '')
  } catch {
    // Browsers only allow that on https: select it and copy the older way.
    if (block.value) window.getSelection()?.selectAllChildren(block.value)
    if (!document.execCommand('copy')) {
      error.value = t('support.couldNotCopy')
      return
    }
  }
  copied.value = true
  setTimeout(() => (copied.value = false), 2000)
}
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.admin.support') }}</h1>
      <div class="sub">{{ t('support.pasteThisWhen') }}</div>
    </div>
    <button class="btn btn-primary" :disabled="!server" @click="copy">{{ copied ? t('common.copied') : t('common.copy') }}</button>
  </div>
  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <div v-if="server" class="card"><div class="card-body">
    <p>{{ t('support.whatIsLeftOut') }}</p>
    <pre class="details" tabindex="0"><code ref="block">{{ server }}
## Browser
Browser: {{ agent }}
Window: {{ size }}
Language: {{ language.inUse }} (browser: {{ spoken }})
Time zone: {{ zone }}
</code></pre>
  </div></div>
  <div v-else-if="!error" class="muted">{{ t('common.loading') }}</div>
</template>

<style scoped>
.details { margin: 0; padding: 12px; font-size: 12.5px; white-space: pre-wrap; overflow-wrap: anywhere;
  background: var(--bs-tertiary-bg); border: 1px solid var(--bs-border-color); border-radius: 6px; }
.details code { color: inherit; font-size: inherit; }
</style>

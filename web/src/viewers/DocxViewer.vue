<script setup lang="ts">
// The v3 build is imported directly: the package picks between its Vue 2 and
// Vue 3 builds in a postinstall script, which is not something to depend on.
// The .mjs rather than the CommonJS entry, which reaches Vue through `require`
// and drags the compiler — 21 KB gzipped — into the app's shared bundle.
// @ts-expect-error — the package ships no types for this path.
import VueOfficeDocx from '@vue-office/docx/lib/v3/vue-office-docx.mjs'
import '@vue-office/docx/lib/v3/index.css'
import { ref, watch } from 'vue'
import type { ViewerProps } from './registry'
import { t } from '../i18n'

const props = defineProps<ViewerProps>()

const bytes = ref<ArrayBuffer | null>(null)
const failed = ref('')
const loading = ref(true)

/// The renderer accepts a URL, but ours needs the session cookie and returns a
/// response it should not have to interpret, so it is handed the bytes.
async function load() {
  loading.value = true
  failed.value = ''
  bytes.value = null
  try {
    const response = await fetch(props.src, { credentials: 'include' })
    if (!response.ok) throw new Error(t('docxViewer.theFileCouldNot', { status: response.status }))
    bytes.value = await response.arrayBuffer()
  } catch (error) {
    failed.value = (error as Error).message
    loading.value = false
  }
}

watch(() => props.src, load, { immediate: true })
</script>

<template>
  <div v-if="failed" class="viewer-message">
    <p>{{ failed }}</p>
    <p class="muted">{{ t('docxViewer.downloadItToOpen') }}</p>
  </div>
  <div v-else class="viewer-document">
    <div v-if="loading" class="viewer-message">{{ t('docxViewer.loading', { filename: file.filename }) }}</div>
    <VueOfficeDocx
      v-if="bytes"
      :src="bytes"
      style="height: 100%"
      @rendered="loading = false"
      @error="failed = t('docxViewer.thisDocumentCouldNot'); loading = false"
    />
  </div>
</template>

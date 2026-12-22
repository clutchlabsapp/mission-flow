<script setup lang="ts">
// The .mjs v3 build by path, for the same reasons as the Word viewer.
// @ts-expect-error — the package ships no types for this path.
import VueOfficeExcel from '@vue-office/excel/lib/v3/vue-office-excel.mjs'
import '@vue-office/excel/lib/v3/index.css'
import { ref, watch } from 'vue'
import type { ViewerProps } from './registry'
import { t } from '../i18n'

const props = defineProps<ViewerProps>()

const bytes = ref<ArrayBuffer | null>(null)
const failed = ref('')
const loading = ref(true)

async function load() {
  loading.value = true
  failed.value = ''
  bytes.value = null
  try {
    const response = await fetch(props.src, { credentials: 'include' })
    if (!response.ok) throw new Error(t('xlsxViewer.theFileCouldNot', { status: response.status }))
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
    <p class="muted">{{ t('xlsxViewer.downloadItToOpen') }}</p>
  </div>
  <div v-else class="viewer-document">
    <div v-if="loading" class="viewer-message">{{ t('xlsxViewer.loading', { filename: file.filename }) }}</div>
    <VueOfficeExcel
      v-if="bytes"
      :src="bytes"
      style="height: 100%"
      @rendered="loading = false"
      @error="failed = t('xlsxViewer.thisSpreadsheetCouldNot'); loading = false"
    />
  </div>
</template>

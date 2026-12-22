<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import type { ViewerProps } from './registry'
import { t } from '../i18n'

const props = defineProps<ViewerProps>()

const objectUrl = ref('')
const failed = ref('')
const loading = ref(true)

/// The bytes are fetched rather than handed to the frame as a URL: the download
/// response carries a locked-down policy meant for a file opened on its own,
/// and a browser may refuse to run its PDF viewer under it. A blob of the same
/// bytes has no such policy, and the fetch is what carries the session.
async function load() {
  release()
  loading.value = true
  failed.value = ''
  try {
    const response = await fetch(props.src, { credentials: 'include' })
    if (!response.ok) throw new Error(t('pdfViewer.theFileCouldNot', { status: response.status }))
    objectUrl.value = URL.createObjectURL(await response.blob())
  } catch (error) {
    failed.value = (error as Error).message
  } finally {
    loading.value = false
  }
}

function release() {
  if (objectUrl.value) URL.revokeObjectURL(objectUrl.value)
  objectUrl.value = ''
}

watch(() => props.src, load, { immediate: true })
onBeforeUnmount(release)
</script>

<template>
  <div v-if="loading" class="viewer-message">{{ t('pdfViewer.loading', { filename: file.filename }) }}</div>
  <div v-else-if="failed" class="viewer-message">
    <p>{{ failed }}</p>
    <p class="muted">{{ t('pdfViewer.downloadItToOpen') }}</p>
  </div>
  <iframe v-else :src="objectUrl" :title="file.filename" class="viewer-frame"></iframe>
</template>

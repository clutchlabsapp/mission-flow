<script setup lang="ts">
import { ref, watch, type Component } from 'vue'
import type { ViewableFile } from './registry'
import { t } from '../i18n'

/** An office file drawn by one of the @vue-office renderers. */
const props = defineProps<{
  file: ViewableFile
  src: string
  /** The @vue-office component that draws the file. */
  renderer: Component
  /** Said under a failure, such as "Download it to open it in Word". */
  hint: string
  /** Said when the renderer cannot read the file. */
  unreadable: string
}>()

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
    if (!response.ok) throw new Error(t('common.fileNotLoaded', { status: response.status }))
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
    <p class="muted">{{ hint }}</p>
  </div>
  <div v-else class="viewer-document">
    <div v-if="loading" class="viewer-message">{{ t('common.loadingFilename', { filename: file.filename }) }}</div>
    <component
      :is="renderer"
      v-if="bytes"
      :src="bytes"
      style="height: 100%"
      @rendered="loading = false"
      @error="failed = unreadable; loading = false"
    />
  </div>
</template>

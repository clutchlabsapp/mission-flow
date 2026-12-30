<script setup lang="ts">
// The v3 build is imported directly: the package picks between its Vue 2 and
// Vue 3 builds in a postinstall script, which is not something to depend on.
// The .mjs rather than the CommonJS entry, which reaches Vue through `require`
// and drags the compiler — 21 KB gzipped — into the app's shared bundle.
// @ts-expect-error — the package ships no types for this path.
import VueOfficeDocx from '@vue-office/docx/lib/v3/vue-office-docx.mjs'
import '@vue-office/docx/lib/v3/index.css'
import OfficeViewer from './OfficeViewer.vue'
import type { ViewerProps } from './registry'
import { t } from '../i18n'

defineProps<ViewerProps>()
</script>

<template>
  <OfficeViewer :file="file" :src="src" :renderer="VueOfficeDocx" :hint="t('docxViewer.downloadItToOpen')" :unreadable="t('docxViewer.thisDocumentCouldNot')" />
</template>

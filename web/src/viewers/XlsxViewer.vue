<script setup lang="ts">
// The .mjs v3 build by path, for the same reasons as the Word viewer.
// @ts-expect-error — the package ships no types for this path.
import VueOfficeExcel from '@vue-office/excel/lib/v3/vue-office-excel.mjs'
import '@vue-office/excel/lib/v3/index.css'
import OfficeViewer from './OfficeViewer.vue'
import type { ViewerProps } from './registry'
import { t } from '../i18n'

defineProps<ViewerProps>()
</script>

<template>
  <OfficeViewer :file="file" :src="src" :renderer="VueOfficeExcel" :hint="t('xlsxViewer.downloadItToOpen')" :unreadable="t('xlsxViewer.thisSpreadsheetCouldNot')" />
</template>

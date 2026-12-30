<script setup lang="ts">
// The .mjs v3 build by path, for the same reasons as the Word viewer.
// @ts-expect-error — the package ships no types for this path.
import VueOfficePptx from '@vue-office/pptx/lib/v3/vue-office-pptx.mjs'
import OfficeViewer from './OfficeViewer.vue'
import type { ViewerProps } from './registry'
import { t } from '../i18n'

defineProps<ViewerProps>()
</script>

<template>
  <OfficeViewer :file="file" :src="src" :renderer="VueOfficePptx" :hint="t('pptxViewer.downloadItToOpen')" :unreadable="t('pptxViewer.thisPresentationCouldNot')" />
</template>

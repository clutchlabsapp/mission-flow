<script setup lang="ts">
import { ref, watch } from 'vue'
import type { ViewerProps } from './registry'

const props = defineProps<ViewerProps>()

const failed = ref(false)
const actualSize = ref(false)

// A new file starts fitted again, however the last one was left.
watch(() => props.src, () => {
  failed.value = false
  actualSize.value = false
})
</script>

<template>
  <div v-if="failed" class="viewer-message">
    <p>This image could not be displayed.</p>
    <p class="muted">The file may be damaged, or it may not be the kind of image it claims to be.</p>
  </div>
  <!-- Fitted by default, because most of these are photographs; a scan of a
       receipt is the case that needs its own pixels, so a click swaps to them. -->
  <img
    v-else
    :src="src"
    :alt="file.filename"
    class="viewer-image"
    :class="{ actual: actualSize }"
    :title="actualSize ? 'Click to fit' : 'Click to see it at full size'"
    @click="actualSize = !actualSize"
    @error="failed = true"
  />
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { renderHelp } from '../help'

const props = withDefaults(defineProps<{ text: string; label?: string; align?: 'left' | 'right' }>(), {
  align: 'left',
})

const open = ref(false)
let timer: number | undefined

function show() {
  window.clearTimeout(timer)
  open.value = true
}

// A short delay lets the pointer travel from the icon into the bubble, which
// matters when the help text contains a link.
function hide(delay = 150) {
  window.clearTimeout(timer)
  timer = window.setTimeout(() => (open.value = false), delay)
}

onBeforeUnmount(() => window.clearTimeout(timer))
</script>

<template>
  <span class="help-tip" @mouseenter="show" @mouseleave="hide()">
    <button
      type="button"
      class="help-tip-icon"
      :aria-label="props.label ?? 'Help'"
      :aria-expanded="open"
      @click.prevent.stop="open = !open"
      @focus="show"
      @blur="hide(0)"
      @keydown.esc="open = false"
    >
      ?
    </button>
    <span
      v-if="open"
      class="help-tip-bubble"
      :class="{ right: props.align === 'right' }"
      role="tooltip"
      @mouseenter="show"
      @mouseleave="hide()"
      v-html="renderHelp(props.text)"
    ></span>
  </span>
</template>

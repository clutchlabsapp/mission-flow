<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { renderHelp } from '../help'
import { t } from '../i18n'

const props = withDefaults(defineProps<{ text: string; label?: string; align?: 'left' | 'right' }>(), {
  align: 'left',
})

const open = ref(false)
const root = ref<HTMLElement>()
let timer: number | undefined

// A phone's browser doesn't focus a button that is tapped, so the button
// never loses focus and blur can't close the bubble. While it is open, a tap
// or click anywhere outside it closes it, and so does Escape.
function onOutside(event: PointerEvent) {
  if (!root.value?.contains(event.target as Node)) open.value = false
}
function onKey(event: KeyboardEvent) {
  if (event.key === 'Escape') open.value = false
}
function listen(on: boolean) {
  const change = on ? document.addEventListener : document.removeEventListener
  change.call(document, 'pointerdown', onOutside as EventListener, true)
  change.call(document, 'keydown', onKey as EventListener)
}
watch(open, listen)

function show() {
  window.clearTimeout(timer)
  open.value = true
}

// Hover belongs to a mouse. A tap also reports the pointer arriving and then
// leaving, which would close the bubble as soon as it opened; on a touch
// screen it opens on the tap and closes when you tap elsewhere.
function onEnter(event: PointerEvent) {
  if (event.pointerType === 'mouse') show()
}
function onLeave(event: PointerEvent) {
  if (event.pointerType === 'mouse') hide()
}

// A click or tap only ever opens the bubble — it was already open from the
// hover by the time a click arrived, so toggling closed it again.

// A short delay lets the pointer travel from the icon into the bubble, which
// matters when the help text contains a link.
function hide(delay = 150) {
  window.clearTimeout(timer)
  timer = window.setTimeout(() => (open.value = false), delay)
}

onBeforeUnmount(() => {
  window.clearTimeout(timer)
  listen(false)
})
</script>

<template>
  <span ref="root" class="help-tip" @pointerenter="onEnter" @pointerleave="onLeave">
    <button
      type="button"
      class="help-tip-icon"
      :aria-label="props.label ?? t('nav.page.help')"
      :aria-expanded="open"
      @click.prevent.stop="show"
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
      @pointerenter="onEnter"
      @pointerleave="onLeave"
      v-html="renderHelp(props.text)"
    ></span>
  </span>
</template>

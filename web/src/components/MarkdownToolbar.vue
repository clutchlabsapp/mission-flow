<script setup lang="ts">
import { nextTick } from 'vue'
import { type Action, apply } from '../markdownEdit'
import { t } from '../i18n'

/** Buttons above a markdown box for bold, italic, links, headings and
 *  lists. Each changes the words in the box with the id given, then puts
 *  the cursor back in the box: on the wrapped words, or where to type next. */
const props = defineProps<{ for: string; disabled?: boolean }>()
const emit = defineEmits<{ change: [text: string] }>()

const buttons: { action: Action; text: string; label: string }[] = [
  { action: 'bold', text: 'B', label: 'markdownToolbar.bold' },
  { action: 'italic', text: 'I', label: 'markdownToolbar.italic' },
  { action: 'link', text: '🔗', label: 'common.link' },
  { action: 'heading', text: 'H', label: 'markdownToolbar.heading' },
  { action: 'bullets', text: '•', label: 'markdownToolbar.bulletedList' },
  { action: 'numbers', text: '1.', label: 'markdownToolbar.numberedList' },
]

async function press(action: Action) {
  const box = document.getElementById(props.for) as HTMLTextAreaElement | null
  if (!box) return
  const done = apply(action, { text: box.value, start: box.selectionStart, end: box.selectionEnd })
  emit('change', done.text)
  await nextTick()
  box.focus()
  box.setSelectionRange(done.start, done.end)
}
</script>

<template>
  <div class="markdown-toolbar" role="toolbar" :aria-label="t('markdownToolbar.formatting')" :aria-controls="props.for">
    <button
      v-for="b in buttons" :key="b.action" type="button" class="btn btn-outline-secondary btn-sm"
      :class="`md-${b.action}`" :disabled="disabled" :title="t(b.label)" :aria-label="t(b.label)"
      @mousedown.prevent @click="press(b.action)"
    >{{ b.text }}</button>
  </div>
</template>

<style scoped>
.markdown-toolbar { display: flex; gap: 4px; flex-wrap: wrap; margin-bottom: 6px; }
.markdown-toolbar .btn { min-width: 32px; }
.md-bold { font-weight: 700; }
.md-italic { font-style: italic; font-family: Georgia, serif; }
</style>

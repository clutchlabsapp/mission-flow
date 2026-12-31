<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { api } from '../api'
import { t } from '../i18n'
import MarkdownToolbar from './MarkdownToolbar.vue'

/** Words written in markdown, shown beside them as they will look, the way
 *  the help editor shows a page. The server draws the preview, so what is
 *  shown is what is sent. */
const props = defineProps<{ id: string; label: string; modelValue: string; preview: string; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [text: string] }>()

const html = ref('')
let timer: ReturnType<typeof setTimeout> | undefined
watch(() => props.modelValue, (text) => {
  clearTimeout(timer)
  if (!text.trim()) {
    html.value = ''
    return
  }
  timer = setTimeout(async () => {
    try {
      html.value = (await api.post<{ html: string }>(props.preview, { body: text })).html
    } catch { /* sending says what is wrong */ }
  }, 400)
}, { immediate: true })
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div class="panes">
    <div class="field">
      <div class="pane-head">
        <label :for="id">{{ label }} <span class="req">*</span></label>
      </div>
      <MarkdownToolbar :for="id" :disabled="disabled" @change="emit('update:modelValue', $event)" />
      <textarea
        :id="id"
        class="form-control"
        :value="modelValue"
        :disabled="disabled"
        rows="10"
        spellcheck="true"
        @input="emit('update:modelValue', ($event.target as HTMLTextAreaElement).value)"
      ></textarea>
      <div class="help">{{ t('markdownBox.boldItalicLinksAndLists') }}</div>
    </div>
    <div class="field">
      <div class="pane-head"><span class="label">{{ t('helpEditor.howItWillLook') }}</span></div>
      <!-- eslint-disable-next-line vue/no-v-html -- made safe by the server -->
      <div class="help-content preview" role="region" :aria-label="t('helpEditor.howItWillLook')" v-html="html"></div>
    </div>
  </div>
</template>

<style scoped>
.panes { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 16px; }
.pane-head { display: flex; align-items: center; margin-bottom: 4px; min-height: 24px; }
.pane-head label, .pane-head .label { margin: 0; }
textarea { min-height: 220px; }
.preview { border: 1px solid var(--border); border-radius: 8px; padding: 8px 12px; min-height: 220px; max-height: 50vh; overflow: auto; }
.preview :deep(p:last-child) { margin-bottom: 0; }
@media (max-width: 900px) {
  .panes { grid-template-columns: minmax(0, 1fr); }
}
</style>

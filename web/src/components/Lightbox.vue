<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'

// A box over the page for one task, such as writing a formula. It is a
// native dialog, so focus stays inside it and Escape closes it. close is
// sent only when the person backs out (Escape, the backdrop, or Cancel in
// the footer); the parent closes it after saving by setting open to false.
const props = defineProps<{ open: boolean; title: string; wide?: boolean }>()
const emit = defineEmits<{ close: [] }>()
const box = ref<HTMLDialogElement>()

watch(() => props.open, async (open) => {
  await nextTick()
  if (!box.value) return
  if (open && !box.value.open) box.value.showModal()
  if (!open && box.value.open) box.value.close()
}, { immediate: true })
</script>

<template>
  <dialog ref="box" class="dialog" :class="{ wide }" :aria-label="title" @cancel.prevent="emit('close')" @click.self="emit('close')">
    <div class="dialog-body">
      <h2 class="dialog-title">{{ title }}</h2>
      <slot />
      <div class="btn-row dialog-footer"><slot name="footer" /></div>
    </div>
  </dialog>
</template>

<style scoped>
.dialog {
  padding: 0;
  width: min(560px, calc(100vw - 32px));
  max-height: calc(100vh - 32px);
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
  color: var(--text);
  box-shadow: var(--shadow);
}
.dialog.wide { width: min(860px, calc(100vw - 32px)); }
.dialog::backdrop { background: rgba(4, 12, 20, 0.6); }
.dialog-body { padding: 16px 18px; }
.dialog-title { font-size: 18px; margin: 0 0 12px; }
.dialog-footer { justify-content: flex-end; margin-top: 16px; }
</style>

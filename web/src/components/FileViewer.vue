<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { fileKind, fileSize } from '../files'
import { viewerFor } from '../viewers/registry'
import type { AttachedFile } from '../types'
import { t } from '../i18n'

/**
 * The overlay a file opens in. It owns the frame — title, download, closing,
 * stepping between files, keyboard and focus — and nothing about any
 * particular format: what fills the middle comes from the viewer registry, so
 * teaching this to show PDFs or spreadsheets is a change there, not here.
 */
const props = defineProps<{ files: AttachedFile[]; openId: string | null }>()
const emit = defineEmits<{ 'update:openId': [string | null] }>()

const frame = ref<HTMLElement | null>(null)
let restoreFocusTo: HTMLElement | null = null

const index = computed(() => props.files.findIndex((f) => f.id === props.openId))
const file = computed(() => (index.value >= 0 ? props.files[index.value] : null))
const viewer = computed(() => (file.value ? viewerFor(file.value.contentType) : undefined))
const src = computed(() => (file.value ? `/api/files/${file.value.fileId}` : ''))

function close() {
  emit('update:openId', null)
}

function step(by: number) {
  if (props.files.length < 2 || index.value < 0) return
  const next = (index.value + by + props.files.length) % props.files.length
  emit('update:openId', props.files[next].id)
}

/// Listening on the window rather than the overlay: clicking the image itself
/// leaves focus on nothing in particular, and Escape has to work anyway.
function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') return close()
  if (event.key === 'ArrowLeft') return step(-1)
  if (event.key === 'ArrowRight') return step(1)
  if (event.key !== 'Tab' || !frame.value) return

  // Tab must not wander behind the overlay, where the record page still sits.
  const focusable = frame.value.querySelectorAll<HTMLElement>('a[href], button:not([disabled])')
  if (!focusable.length) return
  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault()
    last.focus()
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault()
    first.focus()
  }
}

watch(
  () => props.openId,
  async (id, previous) => {
    if (id && !previous) {
      restoreFocusTo = document.activeElement as HTMLElement | null
      document.body.classList.add('has-overlay')
      window.addEventListener('keydown', onKeydown)
      await nextTick()
      frame.value?.querySelector<HTMLElement>('button')?.focus()
    } else if (!id && previous) {
      release()
      // Back to the file's own row, so the keyboard does not start over.
      restoreFocusTo?.focus()
      restoreFocusTo = null
    }
  },
)

function release() {
  document.body.classList.remove('has-overlay')
  window.removeEventListener('keydown', onKeydown)
}

// Leaving the page with it open would otherwise strand the scroll lock.
onBeforeUnmount(release)
</script>

<template>
  <Teleport to="body">
    <div v-if="file" class="lightbox" role="dialog" aria-modal="true" :aria-label="file.filename">
      <div class="lightbox-backdrop" @click="close"></div>

      <div ref="frame" class="lightbox-frame">
        <header class="lightbox-bar">
          <div class="lightbox-title">
            <strong>{{ file.filename }}</strong>
            <span class="muted">
              {{ fileKind(file.contentType) }} · {{ fileSize(file.size) }}
              <template v-if="files.length > 1"> {{ t('fileViewer.of', { index: index + 1, count: files.length }) }}</template>
            </span>
          </div>
          <a class="btn btn-outline-secondary" :href="src" :download="file.filename">{{ t('fileViewer.download') }}</a>
          <button class="btn btn-outline-secondary" @click="close">{{ t('fileViewer.close') }}</button>
        </header>

        <div class="lightbox-body" :class="`fit-${viewer?.fit ?? 'contain'}`">
          <button v-if="files.length > 1" class="btn btn-outline-secondary lightbox-step" :aria-label="t('fileViewer.previousFile')" @click="step(-1)">‹</button>

          <component :is="viewer.component" v-if="viewer" :file="file" :src="src" />
          <div v-else class="viewer-message">
            <p>{{ t('fileViewer.thereIsNoPreview', { contentType: fileKind(file.contentType) }) }}</p>
            <p class="muted">{{ t('fileViewer.downloadItToOpen') }}</p>
          </div>

          <button v-if="files.length > 1" class="btn btn-outline-secondary lightbox-step" :aria-label="t('fileViewer.nextFile')" @click="step(1)">›</button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

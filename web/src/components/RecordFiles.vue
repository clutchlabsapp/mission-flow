<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import HelpTip from './HelpTip.vue'
import FileViewer from './FileViewer.vue'
import { api, type ApiError } from '../api'
import { fileKind, fileSize } from '../files'
import { canView } from '../viewers/registry'
import type { AttachedFile } from '../types'

const props = defineProps<{ object: string; recordId: string; canEdit: boolean }>()

const files = ref<AttachedFile[]>([])
const loaded = ref(false)
const busy = ref(false)
const error = ref('')
const picker = ref<HTMLInputElement | null>(null)
const dragging = ref(false)

/// The server is the authority on this — it refuses anything larger — but
/// checking here means an 11 MB file fails in a moment with a message that
/// names it, rather than after it has been sent.
const MAXIMUM_BYTES = 10 * 1024 * 1024

/// A file referred to from inside the record's own content is listed apart
/// from one simply attached to it: removing it breaks something.
const attached = computed(() => files.value.filter((f) => f.role === 'attachment'))
const inline = computed(() => files.value.filter((f) => f.role === 'inline'))

const base = () => `/records/${props.object}/${props.recordId}/attachments`

async function load() {
  error.value = ''
  try {
    files.value = await api.get<AttachedFile[]>(base())
  } catch (e) {
    error.value = (e as ApiError).message
  }
  loaded.value = true
}

/** Uploads one at a time, so a failure names the file it was carrying. */
async function upload(list: FileList | null) {
  if (!list?.length) return
  error.value = ''
  busy.value = true
  try {
    for (const file of Array.from(list)) {
      if (file.size > MAXIMUM_BYTES) {
        throw new Error(`${file.name} is ${fileSize(file.size)} — files must be under ${fileSize(MAXIMUM_BYTES)}`)
      }
      const body = new FormData()
      body.append('file', file)
      const res = await fetch(`/api${base()}`, { method: 'POST', credentials: 'include', body })
      if (!res.ok) {
        const payload = await res.json().catch(() => null)
        throw new Error(`${file.name}: ${payload?.reason ?? res.statusText}`)
      }
    }
    await load()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
    if (picker.value) picker.value.value = ''
  }
}

function others(count: number) {
  return count === 1 ? '1 other record' : `${count} other records`
}

function onDrop(event: DragEvent) {
  dragging.value = false
  if (props.canEdit) upload(event.dataTransfer?.files ?? null)
}

async function remove(file: AttachedFile) {
  const shared = file.attachedElsewhere > 0
    ? `\n\nIt stays on ${others(file.attachedElsewhere)}.`
    : '\n\nNothing else uses it, so the file itself is deleted.'
  if (!confirm(`Remove "${file.filename}" from this record?${shared}`)) return
  if (openId.value === file.id) openId.value = null
  error.value = ''
  try {
    await api.del(`${base()}/${file.id}`)
    await load()
  } catch (e) {
    error.value = (e as ApiError).message
  }
}

const downloadUrl = (file: AttachedFile) => `/api/files/${file.fileId}`
const isImage = (file: AttachedFile) => file.contentType.startsWith('image/')

/// Only what the app can show in place is worth stepping through in the
/// lightbox; the rest keeps the plain link, which the browser handles better.
const viewable = computed(() => attached.value.filter((f) => canView(f.contentType)))
const openId = ref<string | null>(null)

/// The link stays a real link — middle-click and ctrl-click still open a tab,
/// and a format the app cannot show is left entirely alone.
function openViewer(file: AttachedFile, event: MouseEvent) {
  if (!canView(file.contentType)) return
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return
  event.preventDefault()
  openId.value = file.id
}

function when(value?: string) {
  return value ? new Date(value).toLocaleDateString() : ''
}

watch(() => [props.object, props.recordId], load, { immediate: true })
</script>

<template>
  <div class="card"><div class="card-body">
    <div class="section-title">
      Files
      <HelpTip
        text="Anything attached to this record — a signed agreement, a receipt, a photo. Stored in the database, so files travel with your backups. Up to 10 MB each. The same file attached in two places is stored once."
        label="Help for Files"
      />
    </div>

    <div v-if="error" class="alert alert-danger">{{ error }}</div>

    <div
      v-if="canEdit"
      class="dropzone"
      :class="{ over: dragging, busy }"
      @dragover.prevent="dragging = true"
      @dragleave="dragging = false"
      @drop.prevent="onDrop"
    >
      <input class="form-control" ref="picker" type="file" multiple aria-label="Choose a file to attach" :disabled="busy" @change="upload(($event.target as HTMLInputElement).files)" />
      <span class="muted">{{ busy ? 'Uploading…' : 'or drop files here' }}</span>
    </div>

    <div v-if="files.length" class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th>Name</th>
            <th style="width: 90px">Kind</th>
            <th style="width: 90px">Size</th>
            <th style="width: 110px">Added</th>
            <th style="width: 140px">By</th>
            <th style="width: 90px">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="file in attached" :key="file.id">
            <td data-label="Name">
              <a :href="downloadUrl(file)" target="_blank" rel="noopener" @click="openViewer(file, $event)">
                <img v-if="isImage(file)" :src="downloadUrl(file)" :alt="file.filename" class="file-thumb" />
                {{ file.filename }}
              </a>
              <div v-if="file.attachedElsewhere > 0" class="muted shared-note">
                also on {{ others(file.attachedElsewhere) }}
              </div>
            </td>
            <td data-label="Kind" class="muted">{{ fileKind(file.contentType) }}</td>
            <td data-label="Size" class="muted">{{ fileSize(file.size) }}</td>
            <td data-label="Added" class="muted">{{ when(file.createdAt) }}</td>
            <td data-label="By" class="muted">{{ file.attachedByName ?? '—' }}</td>
            <td class="right">
              <button v-if="canEdit" class="btn btn-outline-danger" @click="remove(file)">Remove</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else-if="loaded && !canEdit" class="empty">No files.</div>

    <FileViewer :files="viewable" v-model:open-id="openId" />

    <div v-if="inline.length" class="muted inline-note">
      {{ inline.length === 1 ? '1 file is' : inline.length + ' files are' }} used inside this
      record's content and not listed here.
    </div>
  </div></div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import HelpTip from './HelpTip.vue'
import FileViewer from './FileViewer.vue'
import { api, type ApiError, refusal, languageHeaders } from '../api'
import { fileKind, fileSize } from '../files'
import { canView } from '../viewers/registry'
import type { AttachedFile } from '../types'
import { session } from '../session'
import { t } from '../i18n'
import { showDay } from '../zone'

const props = defineProps<{ object: string; recordId: string; canEdit: boolean }>()

const files = ref<AttachedFile[]>([])
const loaded = ref(false)
const busy = ref(false)
const error = ref('')
const picker = ref<HTMLInputElement | null>(null)
const dragging = ref(false)

/// The server is the authority on this — it refuses anything larger — but
/// checking here means one that is too big fails in a moment with a message that
/// names it, rather than after it has been sent.
const maximum = computed(() => session.fileLimitMB * 1024 * 1024)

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
      if (file.size > maximum.value) {
        throw new Error(t('recordFiles.isFilesMustBe', { name: file.name, size: fileSize(file.size), MAXIMUM_BYTES: fileSize(maximum.value) }))
      }
      const body = new FormData()
      body.append('file', file)
      const res = await fetch(`/api${base()}`, { method: 'POST', credentials: 'include', headers: languageHeaders(), body })
      if (!res.ok) {
        const payload = await res.json().catch(() => null)
        throw new Error(`${file.name}: ${refusal(payload, res.statusText).message}`)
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
  return t('recordFiles.otherRecords', { count })
}

function onDrop(event: DragEvent) {
  dragging.value = false
  if (props.canEdit) upload(event.dataTransfer?.files ?? null)
}

async function remove(file: AttachedFile) {
  const shared = file.attachedElsewhere > 0
    ? t('recordFiles.itStaysOn', { attachedElsewhere: others(file.attachedElsewhere) })
    : t('recordFiles.nothingElseUsesIt')
  if (!confirm(t('recordFiles.removeFromThisRecord', { filename: file.filename, shared }))) return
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
  return value ? showDay(value) : ''
}

watch(() => [props.object, props.recordId], load, { immediate: true })
</script>

<template>
  <div class="card"><div class="card-body">
    <div class="section-title">
      {{ t('common.files') }}
      <HelpTip
        :text="t('recordFiles.anythingAttachedToThis', { size: fileSize(maximum) })"
        :label="t('recordFiles.helpForFiles')"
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
      <input class="form-control" ref="picker" type="file" multiple :aria-label="t('recordFiles.chooseAFileTo')" :disabled="busy" @change="upload(($event.target as HTMLInputElement).files)" />
      <span class="muted">{{ busy ? t('recordFiles.uploading') : t('recordFiles.orDropFilesHere') }}</span>
    </div>

    <div v-if="files.length" class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th>{{ t('common.name') }}</th>
            <th style="width: 90px">{{ t('recordFiles.kind') }}</th>
            <th style="width: 90px">{{ t('common.size') }}</th>
            <th style="width: 110px">{{ t('recordFiles.added') }}</th>
            <th style="width: 140px">{{ t('common.by') }}</th>
            <th style="width: 90px">{{ t('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="file in attached" :key="file.id">
            <td :data-label="t('common.name')">
              <a :href="downloadUrl(file)" target="_blank" rel="noopener" @click="openViewer(file, $event)">
                <img v-if="isImage(file)" :src="downloadUrl(file)" alt="" class="file-thumb" />
                {{ file.filename }}
              </a>
              <div v-if="file.attachedElsewhere > 0" class="muted shared-note">
                {{ t('recordFiles.alsoOn', { attachedElsewhere: others(file.attachedElsewhere) }) }}
              </div>
            </td>
            <td :data-label="t('recordFiles.kind')" class="muted">{{ fileKind(file.contentType) }}</td>
            <td :data-label="t('common.size')" class="muted">{{ fileSize(file.size) }}</td>
            <td :data-label="t('recordFiles.added')" class="muted">{{ when(file.createdAt) }}</td>
            <td :data-label="t('common.by')" class="muted">{{ file.attachedByName ?? '—' }}</td>
            <td class="right">
              <button v-if="canEdit" class="btn btn-outline-danger" @click="remove(file)">{{ t('common.remove') }}</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else-if="loaded && !canEdit" class="empty">{{ t('recordFiles.noFiles') }}</div>

    <FileViewer :files="viewable" v-model:open-id="openId" />

    <div v-if="inline.length" class="muted inline-note">
      {{ t('recordFiles.usedInsideThisRecords', { count: inline.length }) }}
    </div>
  </div></div>
</template>

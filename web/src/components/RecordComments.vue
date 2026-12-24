<script setup lang="ts">
import { TYPING_PAUSE } from '../typing'
import { computed, ref, watch } from 'vue'
import { api, type ApiError } from '../api'
import { session } from '../session'
import type { RecordComment } from '../types'
import T from './T.vue'
import { t } from '../i18n'
import { showMoment } from '../zone'

const props = defineProps<{ object: string; recordId: string }>()

const comments = ref<RecordComment[]>([])
const draft = ref('')
const error = ref('')
const busy = ref(false)
const textarea = ref<HTMLTextAreaElement | null>(null)

/** Records picked while writing, shown in the box as `@Label`. */
const picked = ref<{ label: string; object: string; id: string }[]>([])

// The `@word` being typed at the cursor, if any.
const mentionQuery = ref<string | null>(null)
const mentionStart = ref(0)
const results = ref<{ id: string; label: string; object: string; objectLabel: string }[]>([])
const highlighted = ref(0)
let searchTimer: ReturnType<typeof setTimeout> | undefined
let searchSeq = 0

const readableObjects = computed(() => session.objects.filter((o) => o.permission.read))

async function load() {
  error.value = ''
  try {
    comments.value = await api.get<RecordComment[]>(`/records/${props.object}/${props.recordId}/comments`)
  } catch (e) {
    error.value = (e as ApiError).message
  }
}

function onInput() {
  const el = textarea.value
  if (!el) return
  const before = el.value.slice(0, el.selectionStart)
  const match = /(^|\s)@([^\s@]{0,40})$/.exec(before)
  if (!match) {
    mentionQuery.value = null
    results.value = []
    return
  }
  mentionStart.value = before.length - match[2].length - 1
  mentionQuery.value = match[2]
  clearTimeout(searchTimer)
  searchTimer = setTimeout(searchRecords, TYPING_PAUSE)
}

/// Every object this user can read, a few matches each.
async function searchRecords() {
  const q = mentionQuery.value
  if (q === null) return
  const seq = ++searchSeq
  const found = await Promise.all(readableObjects.value.map(async (o) => {
    try {
      const rows = await api.get<{ id: string; label: string }[]>(`/lookup/${o.apiName}?q=${encodeURIComponent(q)}`)
      return rows.slice(0, 4).map((r) => ({ ...r, object: o.apiName, objectLabel: o.label }))
    } catch {
      return []
    }
  }))
  if (seq !== searchSeq) return
  results.value = found.flat().slice(0, 12)
  highlighted.value = 0
}

function choose(result: { id: string; label: string; object: string }) {
  const el = textarea.value
  const end = el ? el.selectionStart : draft.value.length
  const text = `@${result.label} `
  draft.value = draft.value.slice(0, mentionStart.value) + text + draft.value.slice(end)
  picked.value.push({ label: result.label, object: result.object, id: result.id })
  mentionQuery.value = null
  results.value = []
  const caret = mentionStart.value + text.length
  requestAnimationFrame(() => {
    el?.focus()
    el?.setSelectionRange(caret, caret)
  })
}

function onKeydown(event: KeyboardEvent) {
  if (results.value.length && mentionQuery.value !== null) {
    if (event.key === 'ArrowDown') {
      highlighted.value = Math.min(highlighted.value + 1, results.value.length - 1)
      event.preventDefault()
      return
    }
    if (event.key === 'ArrowUp') {
      highlighted.value = Math.max(highlighted.value - 1, 0)
      event.preventDefault()
      return
    }
    if (event.key === 'Enter' || event.key === 'Tab') {
      choose(results.value[highlighted.value])
      event.preventDefault()
      return
    }
    if (event.key === 'Escape') {
      mentionQuery.value = null
      results.value = []
      return
    }
  }
  if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) post()
}

/// `@Acme` in the box becomes `@[Acme](org/<id>)` in what is saved. A mention
/// whose text was edited away is simply plain text.
function encode(text: string): string {
  let out = text
  for (const mention of picked.value) {
    const plain = `@${mention.label}`
    const at = out.indexOf(plain)
    if (at < 0) continue
    out = `${out.slice(0, at)}@[${mention.label.replace(/]/g, ')')}](${mention.object}/${mention.id})${out.slice(at + plain.length)}`
  }
  return out
}

async function post() {
  if (!draft.value.trim() || busy.value) return
  busy.value = true
  error.value = ''
  try {
    const created = await api.post<RecordComment>(`/records/${props.object}/${props.recordId}/comments`, {
      body: encode(draft.value),
    })
    comments.value = [created, ...comments.value]
    draft.value = ''
    picked.value = []
  } catch (e) {
    error.value = (e as ApiError).message
  } finally {
    busy.value = false
  }
}

async function remove(comment: RecordComment) {
  if (!confirm(t('recordComments.deleteThisComment'))) return
  try {
    await api.del(`/records/${comment.objectApiName}/${comment.recordId}/comments/${comment.id}`)
    comments.value = comments.value.filter((c) => c.id !== comment.id)
  } catch (e) {
    error.value = (e as ApiError).message
  }
}

type Part = { text: string } | { label: string; to: string }

/** A body split into plain text and links to the records it mentions. */
function parts(body: string): Part[] {
  const out: Part[] = []
  const pattern = /@\[([^\]\n]{1,200})\]\(([A-Za-z][A-Za-z0-9_]*)\/([0-9A-Fa-f-]{36})\)/g
  let last = 0
  for (const match of body.matchAll(pattern)) {
    if (match.index! > last) out.push({ text: body.slice(last, match.index) })
    out.push({ label: `@${match[1]}`, to: `/o/${match[2]}/${match[3]}` })
    last = match.index! + match[0].length
  }
  if (last < body.length) out.push({ text: body.slice(last) })
  return out
}

// Waits a beat, so a click on a result lands before the list goes.
function onBlur() {
  setTimeout(() => { results.value = [] }, 150)
}

function when(iso?: string) {
  return iso ? showMoment(iso) : ''
}

watch(() => [props.object, props.recordId], load, { immediate: true })
</script>

<template>
  <div class="card"><div class="card-body">
    <div class="section-title">{{ t('recordComments.comments', { count: comments.length }) }}</div>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>

    <div class="comment-composer">
      <textarea
        class="form-control"
        ref="textarea"
        v-model="draft"
        rows="3"
        :placeholder="t('recordComments.writeACommentType')"
        @input="onInput"
        @keydown="onKeydown"
        @blur="onBlur"
      />
      <div v-if="results.length" class="lookup-results">
        <div
          v-for="(result, index) in results"
          :key="`${result.object}/${result.id}`"
          :class="{ active: index === highlighted }"
          @mousedown.prevent="choose(result)"
        >
          {{ result.label }} <span class="muted">· {{ result.objectLabel }}</span>
        </div>
      </div>
      <div class="btn-row" style="margin-top: 8px">
        <button class="btn btn-primary" :disabled="busy || !draft.trim()" @click="post">{{ busy ? t('recordComments.posting') : t('recordComments.post') }}</button>
        <span class="muted">{{ t('recordComments.ctrlEnterToPost') }}</span>
      </div>
    </div>

    <div v-for="comment in comments" :key="comment.id" class="comment">
      <div class="comment-meta">
        <strong>{{ comment.authorName ?? t('recordComments.someone') }}</strong>
        <span class="muted">{{ when(comment.createdAt) }}</span>
        <span v-if="comment.mentionsThis" class="muted">
          <T k="recordComments.mentionedThisOn"><template #link><router-link :to="`/o/${comment.objectApiName}/${comment.recordId}`">{{ comment.recordLabel }}</router-link></template></T>
        </span>
        <span class="spacer"></span>
        <button v-if="comment.canDelete" class="btn btn-outline-danger" @click="remove(comment)">{{ t('common.delete') }}</button>
      </div>
      <div class="comment-body">
        <template v-for="(part, index) in parts(comment.body)" :key="index">
          <router-link v-if="'to' in part" :to="part.to">{{ part.label }}</router-link>
          <template v-else>{{ part.text }}</template>
        </template>
      </div>
    </div>
    <div v-if="!comments.length" class="empty">{{ t('recordComments.noCommentsYet') }}</div>
  </div></div>
</template>

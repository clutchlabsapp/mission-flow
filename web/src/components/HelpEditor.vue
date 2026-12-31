<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { api, refusal, languageHeaders } from '../api'
import { useUnsavedGuard } from '../unsaved'
import type { HelpEntry, HelpPage } from '../types'
import { t } from '../i18n'
import MarkdownToolbar from './MarkdownToolbar.vue'

// Writes a help page: a new one under parentId, or page. The words are
// markdown, shown beside them as the page will look; pictures are uploaded
// and put where the cursor is.
const props = defineProps<{ page: HelpPage | null; parentId: string | null; pages: HelpEntry[] }>()
const emit = defineEmits<{ saved: [page: HelpPage, moved: boolean]; cancel: [] }>()

const title = ref(props.page?.title ?? '')
const slug = ref(props.page?.slug ?? '')
const slugTouched = ref(!!props.page)
const body = ref(props.page?.body ?? '')
const adminOnly = ref(props.page?.adminOnly ?? false)
const parent = ref<string | null>(props.page ? props.page.parentId : props.parentId)
const error = ref('')
const busy = ref(false)

const { dirty, markSaved } = useUnsavedGuard(() => [title.value, slug.value, body.value, adminOnly.value, parent.value])
markSaved()

/** A new page's address follows its title until someone types one. */
const slugOf = (text: string) => text.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '')
watch(title, (now) => { if (!slugTouched.value) slug.value = slugOf(now) })

/** A page cannot go under itself or a page under it. */
const parents = computed(() => {
  const banned = new Set<string>()
  if (props.page) {
    banned.add(props.page.id)
    let grew = true
    while (grew) {
      grew = false
      for (const p of props.pages) {
        if (p.parentId && banned.has(p.parentId) && !banned.has(p.id)) {
          banned.add(p.id)
          grew = true
        }
      }
    }
  }
  return props.pages.filter((p) => !banned.has(p.id)).map((p) => ({ id: p.id, label: `${'  '.repeat(depth(p))}${p.title}` }))
})
function depth(p: HelpEntry) {
  let n = 0
  let at = p.parentId
  while (at && n < 20) {
    at = props.pages.find((q) => q.id === at)?.parentId ?? null
    n++
  }
  return n
}

// The preview follows the words after a pause in typing.
const preview = ref(props.page?.html ?? '')
let timer: ReturnType<typeof setTimeout> | undefined
watch(body, () => {
  clearTimeout(timer)
  timer = setTimeout(async () => {
    try {
      preview.value = (await api.post<{ html: string }>('/admin/help/preview', { body: body.value, slug: slug.value, pageId: props.page?.id })).html
    } catch { /* the save will say what is wrong */ }
  }, 400)
})
onBeforeUnmount(() => clearTimeout(timer))

const textarea = ref<HTMLTextAreaElement | null>(null)
const picker = ref<HTMLInputElement | null>(null)

async function addPicture(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  error.value = ''
  busy.value = true
  try {
    const form = new FormData()
    form.append('file', file)
    const res = await fetch('/api/admin/help/images', { method: 'POST', credentials: 'include', headers: languageHeaders(), body: form })
    const payload = await res.json()
    if (!res.ok) throw refusal(payload, res.statusText)
    const markdown = (payload.markdown as string).replace('![]', `![${file.name.replace(/\.[^.]+$/, '')}]`)
    const at = textarea.value?.selectionStart ?? body.value.length
    body.value = `${body.value.slice(0, at)}${markdown}${body.value.slice(at)}`
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
    if (picker.value) picker.value.value = ''
  }
}

async function save() {
  error.value = ''
  busy.value = true
  try {
    const fields = { title: title.value, slug: slug.value, body: body.value, adminOnly: adminOnly.value }
    let saved: HelpPage
    let moved = false
    if (props.page) {
      saved = await api.put<HelpPage>(`/admin/help/${props.page.id}`, fields)
      if (parent.value !== props.page.parentId) {
        // Last under its new parent.
        const after = props.pages.filter((p) => p.parentId === parent.value).length
        saved = await api.post<HelpPage>(`/admin/help/${props.page.id}/move`, { parentId: parent.value, position: after })
        moved = true
      }
    } else {
      saved = await api.post<HelpPage>('/admin/help', { ...fields, parentId: parent.value })
    }
    markSaved()
    emit('saved', saved, moved)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

function cancel() {
  if (dirty.value && !confirm(t('common.leaveWithoutSaving'))) return
  markSaved()
  emit('cancel')
}
</script>

<template>
  <div class="help-editor">
    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <div class="grid cols-3">
      <div class="field">
        <label for="help-title">{{ t('common.title') }} <span class="req">*</span></label>
        <input id="help-title" v-model="title" class="form-control" type="text" />
      </div>
      <div class="field">
        <label for="help-slug">{{ t('helpEditor.address') }} <span class="req">*</span></label>
        <input id="help-slug" v-model="slug" class="form-control mono" type="text" @input="slugTouched = true" />
        <div class="help">{{ t('helpEditor.helpLinksToThis', { slug: slug || '…' }) }}</div>
      </div>
      <div class="field">
        <label for="help-parent">{{ t('helpEditor.goesUnder') }}</label>
        <select id="help-parent" v-model="parent" class="form-select">
          <option :value="null">{{ t('helpEditor.nothingATopLevel') }}</option>
          <option v-for="p in parents" :key="p.id" :value="p.id">{{ p.label }}</option>
        </select>
      </div>
    </div>
    <label class="check">
      <input v-model="adminOnly" class="form-check-input" type="checkbox" />
      {{ t('helpEditor.onlyAdministratorsSeeThis') }}
    </label>

    <div class="panes">
      <div class="field">
        <div class="pane-head">
          <label for="help-body">{{ t('helpEditor.wordsInMarkdown') }}</label>
          <button type="button" class="btn btn-outline-secondary btn-sm" :disabled="busy" @click="picker?.click()">{{ t('helpEditor.addPicture') }}</button>
          <input ref="picker" type="file" accept="image/png,image/jpeg,image/gif,image/webp" hidden @change="addPicture" />
        </div>
        <MarkdownToolbar for="help-body" @change="body = $event" />
        <textarea id="help-body" ref="textarea" v-model="body" class="form-control mono" spellcheck="true"></textarea>
        <div class="help">
          {{ t('helpEditor.boldItalicCodeHeadings') }}
        </div>
      </div>
      <div class="field">
        <div class="pane-head"><span class="label">{{ t('helpEditor.howItWillLook') }}</span></div>
        <!-- eslint-disable-next-line vue/no-v-html -- made safe by the server -->
        <div class="help-content preview" v-html="preview"></div>
      </div>
    </div>

    <div class="btn-row">
      <button class="btn btn-primary" :disabled="busy || !title || !slug" @click="save">{{ t('common.save') }}</button>
      <button class="btn btn-outline-secondary" :disabled="busy" @click="cancel">{{ t('common.cancel') }}</button>
    </div>
  </div>
</template>

<style scoped>
.check { display: flex; gap: 8px; align-items: center; margin-bottom: 14px; }
.panes { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 16px; }
.pane-head { display: flex; gap: 8px; align-items: center; justify-content: space-between; margin-bottom: 4px; min-height: 31px; }
.pane-head label, .pane-head .label { margin: 0; }
textarea { min-height: 480px; font-size: 13px; }
.preview { border: 1px solid var(--border); border-radius: 8px; padding: 12px 16px; min-height: 480px; max-height: 70vh; overflow: auto; }
.mono { font-family: var(--bs-font-monospace); }
@media (max-width: 900px) {
  .panes { grid-template-columns: minmax(0, 1fr); }
}
</style>

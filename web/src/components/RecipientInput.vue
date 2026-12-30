<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { api } from '../api'
import { TYPING_PAUSE } from '../typing'
import { readAddresses, same, withRecipients, type Recipient } from '../recipients'
import { t } from '../i18n'

/** A To, Cc or Bcc box: each address is a chip, and typing finds people by
 *  name or by any of their email addresses, as the search at the top does. A
 *  typed or pasted address becomes a chip on Enter, a comma or leaving. */
const props = defineProps<{ id: string; label: string; modelValue: Recipient[]; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [list: Recipient[]] }>()

interface Match { personId: string; name: string; address: string; field: string }

/** People are looked for from this many characters, as the server does. */
const MINIMUM = 2

const input = ref<HTMLInputElement | null>(null)
const term = ref('')
const matches = ref<Match[]>([])
const open = ref(false)
const loading = ref(false)
const error = ref('')
const active = ref(0)

const query = computed(() => term.value.trim())
/** Matches not already chosen. */
const offered = computed(() => matches.value.filter((m) => !props.modelValue.some((r) => same(r.address, m.address))))
const listId = computed(() => `${props.id}-matches`)

// Only the newest search's answer is shown; a slow earlier one is dropped.
let sequence = 0
let timer: number | undefined
watch(term, () => {
  window.clearTimeout(timer)
  sequence++
  active.value = 0
  error.value = ''
  matches.value = []
  loading.value = query.value.length >= MINIMUM
  if (loading.value) timer = window.setTimeout(search, TYPING_PAUSE)
})
onBeforeUnmount(() => window.clearTimeout(timer))

async function search() {
  const mine = ++sequence
  try {
    const found = await api.get<Match[]>(`/email/recipients?q=${encodeURIComponent(query.value)}`)
    if (mine === sequence) matches.value = found
  } catch (e) {
    if (mine === sequence) error.value = (e as Error).message
  } finally {
    if (mine === sequence) loading.value = false
  }
}

function add(list: Recipient[]) {
  emit('update:modelValue', withRecipients(props.modelValue, list))
}

function pick(m: Match | undefined) {
  if (!m) return
  add([{ address: m.address, name: m.name, personId: m.personId }])
  term.value = ''
  input.value?.focus()
}

/** Turns what was typed into chips, keeping what isn't an address yet. */
function commit() {
  const { found, left } = readAddresses(term.value)
  if (found.length) {
    add(found)
    term.value = left
  }
}

function remove(i: number) {
  const list = [...props.modelValue]
  list.splice(i, 1)
  emit('update:modelValue', list)
  input.value?.focus()
}

function onKey(event: KeyboardEvent) {
  const rows = offered.value
  if ((event.key === 'ArrowDown' || event.key === 'ArrowUp') && rows.length) {
    event.preventDefault()
    open.value = true
    active.value = (active.value + (event.key === 'ArrowDown' ? 1 : -1) + rows.length) % rows.length
  } else if (event.key === 'Enter') {
    if (!query.value) return
    event.preventDefault()
    if (open.value && rows.length) pick(rows[active.value])
    else commit()
  } else if (event.key === ',' || event.key === ';') {
    event.preventDefault()
    commit()
  } else if (event.key === 'Backspace' && !term.value && props.modelValue.length) {
    remove(props.modelValue.length - 1)
  } else if (event.key === 'Escape') {
    open.value = false
  }
}

function onPaste(event: ClipboardEvent) {
  const text = event.clipboardData?.getData('text') ?? ''
  if (!/[,;\n<]/.test(text)) return
  event.preventDefault()
  term.value = `${term.value} ${text}`.trim()
  commit()
}

// A click on a match lands before the box loses focus, so this waits.
function onBlur() {
  window.setTimeout(() => {
    open.value = false
    commit()
  }, 150)
}

function chip(r: Recipient) {
  return r.name ? `${r.name} <${r.address}>` : r.address
}

const note = computed(() => {
  if (error.value || !query.value) return ''
  if (query.value.length < MINIMUM) return ''
  if (loading.value) return t('recipientInput.lookingForPeople')
  if (!offered.value.length) return t('recipientInput.noPeopleMatch')
  return ''
})
</script>

<template>
  <div class="recipients" :class="{ disabled }" @click="input?.focus()">
    <span v-for="(r, i) in modelValue" :key="r.address" class="recipient" :title="r.address">
      <span class="recipient-name">{{ r.name || r.address }}</span>
      <button
        type="button"
        class="btn-close"
        :aria-label="t('common.removeOf', { name: chip(r) })"
        :disabled="disabled"
        @click.stop="remove(i)"
      ></button>
    </span>
    <input
      :id="id"
      ref="input"
      v-model="term"
      class="recipient-term"
      type="text"
      role="combobox"
      autocomplete="off"
      :aria-label="label"
      aria-autocomplete="list"
      :aria-controls="listId"
      :aria-expanded="open && offered.length > 0"
      :aria-activedescendant="open && offered.length ? `${listId}-${active}` : undefined"
      :disabled="disabled"
      maxlength="2000"
      @focus="open = true"
      @input="open = true"
      @blur="onBlur"
      @keydown="onKey"
      @paste="onPaste"
    />
    <div v-if="open && (offered.length || note || error)" :id="listId" class="recipient-matches" role="listbox">
      <div
        v-for="(m, i) in offered"
        :id="`${listId}-${i}`"
        :key="`${m.personId}/${m.address}`"
        role="option"
        class="recipient-match"
        :class="{ active: i === active }"
        :aria-selected="i === active"
        @mousedown.prevent
        @mouseenter="active = i"
        @click="pick(m)"
      >
        <span class="recipient-match-name">{{ m.name }}</span>
        <span class="recipient-match-address">{{ m.address }}</span>
        <span v-if="m.field" class="recipient-match-field">{{ m.field }}</span>
      </div>
      <div v-if="error" class="recipient-note text-danger">{{ error }}</div>
      <div v-if="note" class="recipient-note">{{ note }}</div>
    </div>
  </div>
</template>

<style scoped>
.recipients {
  position: relative;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  min-height: 38px;
  padding: 4px 8px;
  border: var(--bs-border-width) solid var(--bs-border-color);
  border-radius: var(--bs-border-radius);
  background: var(--bs-body-bg);
  cursor: text;
}
.recipients:focus-within { border-color: #86b7fe; box-shadow: 0 0 0 .25rem rgba(13, 110, 253, .25); }
.recipients.disabled { background: var(--bs-secondary-bg); }
.recipient {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  padding: 2px 6px 2px 10px;
  border-radius: 999px;
  background: var(--bs-secondary-bg);
  font-size: 14px;
}
.recipient-name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.recipient .btn-close { width: 8px; height: 8px; background-size: 8px; padding: 4px; }
.recipient-term { flex: 1; min-width: 140px; border: 0; outline: 0; background: transparent; color: inherit; padding: 2px 0; }
.recipient-matches {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  right: 0;
  z-index: 1050;
  max-height: 50vh;
  overflow-y: auto;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 6px;
  box-shadow: var(--shadow);
  padding: 4px 0;
  cursor: default;
}
.recipient-match { display: flex; align-items: baseline; gap: 8px; padding: 6px 12px; }
.recipient-match.active { background: var(--bs-secondary-bg); }
.recipient-match-name { font-weight: 500; }
.recipient-match-address { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--muted); font-size: 13px; }
.recipient-match-field {
  flex: none;
  font-size: 11px;
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--bs-secondary-bg);
  color: var(--muted);
}
.recipient-match.active .recipient-match-field { background: var(--surface); }
.recipient-note { padding: 8px 12px; color: var(--muted); font-size: 13px; }
</style>

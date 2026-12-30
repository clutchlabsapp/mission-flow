<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api, type ApiError } from '../api'
import { t } from '../i18n'
import { showMoment } from '../zone'
import { MAX_RECIPIENTS, type Recipient } from '../recipients'
import RecipientInput from './RecipientInput.vue'
import MarkdownBox from './MarkdownBox.vue'

/** Email written from a record, and everything sent about it. */
const props = defineProps<{ object: string; recordId: string; addresses: string[] }>()

/** A From someone may pick: an address an administrator listed, or
 *  themselves through an account that may send as them. */
interface FromChoice { id: string; address: string; name?: string; via: string; self?: boolean }
interface Sent {
  id: string
  accountName?: string
  fromAddress: string
  fromName?: string
  toAddress: string
  cc?: string[]
  bcc?: string[]
  subject: string
  body: string
  /** A markdown body as it was sent, made safe by the server. */
  html?: string
  status: 'queued' | 'sending' | 'sent' | 'failed'
  lastError?: string
  sentAt?: string
  createdAt: string
}

const froms = ref<FromChoice[]>([])
const sent = ref<Sent[]>([])
const writing = ref(false)
const blank = () => ({ from: '', to: [] as Recipient[], cc: [] as Recipient[], bcc: [] as Recipient[], subject: '', body: '' })
const draft = ref(blank())
const copies = ref(false)
const error = ref('')
const busy = ref(false)
const opened = ref<string | null>(null)

const shown = computed(() => froms.value.length > 0 || sent.value.length > 0)
const ids = computed(() => `email-${props.recordId}`)
const count = computed(() => draft.value.to.length + draft.value.cc.length + draft.value.bcc.length)
const ready = computed(() => !!draft.value.from && draft.value.to.length > 0 && count.value <= MAX_RECIPIENTS &&
  !!draft.value.subject.trim() && !!draft.value.body.trim())

/** The accounts behind the choices: with more than one, sending as
 *  yourself says which. */
const senders = computed(() => new Set(froms.value.map((f) => f.via)).size)
function fromLabel(f: FromChoice) {
  const who = f.name ? `${f.name} <${f.address}>` : f.address
  return f.self && senders.value > 1 ? t('recordEmails.viaAccount', { who, via: f.via }) : who
}

async function load() {
  error.value = ''
  try {
    const [mine, list] = await Promise.all([
      api.get<FromChoice[]>('/email/from'),
      api.get<Sent[]>(`/records/${props.object}/${props.recordId}/emails`),
    ])
    froms.value = mine
    sent.value = list
  } catch (e) {
    error.value = (e as ApiError).message
  }
}

function write() {
  error.value = ''
  draft.value = { ...blank(), from: froms.value.length === 1 ? froms.value[0].id : '' }
  if (props.addresses[0]) draft.value.to = [{ address: props.addresses[0] }]
  copies.value = false
  writing.value = true
}

async function send() {
  error.value = ''
  busy.value = true
  const addresses = (list: Recipient[]) => list.map((r) => r.address)
  try {
    await api.post(`/records/${props.object}/${props.recordId}/emails`, {
      from: draft.value.from,
      to: addresses(draft.value.to),
      cc: addresses(draft.value.cc),
      bcc: addresses(draft.value.bcc),
      subject: draft.value.subject,
      body: draft.value.body,
      format: 'markdown',
    })
    writing.value = false
    await load()
  } catch (e) {
    error.value = (e as ApiError).message
  } finally {
    busy.value = false
  }
}

function when(m: Sent) {
  return showMoment(m.sentAt ?? m.createdAt)
}

const statusWords: Record<Sent['status'], string> = {
  queued: 'recordEmails.status.queued', sending: 'recordEmails.status.sending', sent: 'recordEmails.status.sent', failed: 'common.failedStatus',
}
const statusClass: Record<Sent['status'], string> = {
  queued: 'bg-body-secondary text-body-secondary',
  sending: 'bg-info-subtle text-info-emphasis',
  sent: 'bg-success-subtle text-success-emphasis',
  failed: 'bg-danger-subtle text-danger-emphasis',
}

watch(() => [props.object, props.recordId], load, { immediate: true })
</script>

<template>
  <div v-if="shown" class="card"><div class="card-body">
    <div class="emails-head">
      <div class="section-title">{{ t('recordEmails.emails', { count: sent.length }) }}</div>
      <button v-if="froms.length && !writing" class="btn btn-outline-secondary" @click="write">{{ t('recordEmails.writeAnEmail') }}</button>
    </div>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>

    <div v-if="writing" class="composer">
      <div class="field">
        <label :for="`${ids}-from`">{{ t('common.fromSender') }} <span class="req">*</span></label>
        <select :id="`${ids}-from`" v-model="draft.from" class="form-select">
          <option value="">{{ t('recordEmails.chooseWhoItsFrom') }}</option>
          <option v-for="f in froms" :key="f.id" :value="f.id">{{ fromLabel(f) }}</option>
        </select>
      </div>
      <div class="field">
        <div class="label-row">
          <label :for="`${ids}-to`">{{ t('common.toRecipient') }} <span class="req">*</span></label>
          <button v-if="!copies" type="button" class="btn btn-link btn-sm" @click="copies = true">{{ t('recordEmails.addCcOrBcc') }}</button>
        </div>
        <RecipientInput :id="`${ids}-to`" v-model="draft.to" :label="t('common.toRecipient')" :disabled="busy" />
      </div>
      <div v-if="copies" class="grid cols-2">
        <div class="field">
          <label :for="`${ids}-cc`">{{ t('recordEmails.cc') }}</label>
          <RecipientInput :id="`${ids}-cc`" v-model="draft.cc" :label="t('recordEmails.cc')" :disabled="busy" />
        </div>
        <div class="field">
          <label :for="`${ids}-bcc`">{{ t('recordEmails.bcc') }}</label>
          <RecipientInput :id="`${ids}-bcc`" v-model="draft.bcc" :label="t('recordEmails.bcc')" :disabled="busy" />
          <div class="help">{{ t('recordEmails.bccIsHidden') }}</div>
        </div>
      </div>
      <div v-if="count > MAX_RECIPIENTS" class="alert alert-warning small">{{ t('recordEmails.tooManyRecipients', { total: count, MAX_RECIPIENTS }) }}</div>
      <div class="field">
        <label :for="`${ids}-subject`">{{ t('common.subject') }} <span class="req">*</span></label>
        <input :id="`${ids}-subject`" v-model="draft.subject" class="form-control" type="text" maxlength="300" />
      </div>
      <MarkdownBox :id="`${ids}-body`" v-model="draft.body" :label="t('common.message')" preview="/email/preview" :disabled="busy" />
      <div class="btn-row">
        <button class="btn btn-primary" :disabled="busy || !ready" @click="send">{{ busy ? t('common.sending') : t('recordEmails.send') }}</button>
        <button class="btn btn-outline-secondary" @click="writing = false">{{ t('common.cancel') }}</button>
      </div>
    </div>

    <div v-for="m in sent" :key="m.id" class="email">
      <button class="email-row" type="button" :aria-expanded="opened === m.id" @click="opened = opened === m.id ? null : m.id">
        <span class="email-subject">{{ m.subject }}</span>
        <span class="muted">{{ t('recordEmails.to2', { toAddress: m.toAddress, m: when(m) }) }}</span>
        <span class="badge rounded-pill" :class="statusClass[m.status]">{{ t(statusWords[m.status]) }}</span>
      </button>
      <div v-if="opened === m.id" class="email-open">
        <div class="muted small email-from">{{ t('recordEmails.from2', { fromAddress: m.fromName ? `${m.fromName} <${m.fromAddress}>` : m.fromAddress }) }}</div>
        <div v-if="m.cc?.length" class="muted small email-cc">{{ t('recordEmails.ccList', { addresses: m.cc.join(', ') }) }}</div>
        <div v-if="m.bcc?.length" class="muted small email-bcc">{{ t('recordEmails.bccList', { addresses: m.bcc.join(', ') }) }}</div>
        <div v-if="m.status === 'failed' && m.lastError" class="alert alert-danger small">{{ m.lastError }}</div>
        <!-- eslint-disable-next-line vue/no-v-html -- made safe by the server -->
        <div v-if="m.html" class="help-content email-html" v-html="m.html"></div>
        <pre v-else class="email-body">{{ m.body }}</pre>
      </div>
    </div>
    <div v-if="!sent.length && !writing" class="empty">{{ t('recordEmails.noEmailsSentAbout') }}</div>
  </div></div>
</template>

<style scoped>
.emails-head { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
.composer { margin-bottom: 16px; }
.label-row { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; }
.label-row .btn-link { padding: 0; }
.email { border-top: 1px solid var(--bs-border-color); }
.email-row {
  display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; width: 100%;
  padding: 10px 0; background: none; border: 0; color: inherit; text-align: left;
}
.email-subject { font-weight: 600; }
.email-row .badge { margin-left: auto; }
.email-open { padding: 0 0 12px; }
.email-body { white-space: pre-wrap; font-family: inherit; margin: 8px 0 0; }
.email-html { margin: 8px 0 0; font-size: inherit; }
.email-html :deep(p:last-child) { margin-bottom: 0; }
</style>

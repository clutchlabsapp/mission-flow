<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api, type ApiError } from '../api'
import { t } from '../i18n'

/** Email written from a record, and everything sent about it. */
const props = defineProps<{ object: string; recordId: string; addresses: string[] }>()

interface Account { id: string; name: string; fromAddress: string; fromName?: string }
interface Sent {
  id: string
  accountName?: string
  fromAddress: string
  toAddress: string
  subject: string
  body: string
  status: 'queued' | 'sending' | 'sent' | 'failed'
  lastError?: string
  sentAt?: string
  createdAt: string
}

const accounts = ref<Account[]>([])
const sent = ref<Sent[]>([])
const writing = ref(false)
const draft = ref({ accountId: '', to: '', subject: '', body: '' })
const error = ref('')
const busy = ref(false)
const opened = ref<string | null>(null)

const shown = computed(() => accounts.value.length > 0 || sent.value.length > 0)
const datalist = computed(() => `email-to-${props.recordId}`)

async function load() {
  error.value = ''
  try {
    const [mine, list] = await Promise.all([
      api.get<Account[]>('/email/accounts'),
      api.get<Sent[]>(`/records/${props.object}/${props.recordId}/emails`),
    ])
    accounts.value = mine
    sent.value = list
  } catch (e) {
    error.value = (e as ApiError).message
  }
}

function write() {
  error.value = ''
  draft.value = {
    accountId: accounts.value.length === 1 ? accounts.value[0].id : '',
    to: props.addresses[0] ?? '',
    subject: '',
    body: '',
  }
  writing.value = true
}

async function send() {
  error.value = ''
  busy.value = true
  try {
    await api.post(`/records/${props.object}/${props.recordId}/emails`, draft.value)
    writing.value = false
    await load()
  } catch (e) {
    error.value = (e as ApiError).message
  } finally {
    busy.value = false
  }
}

function when(m: Sent) {
  return new Date(m.sentAt ?? m.createdAt).toLocaleString()
}

const statusClass: Record<Sent['status'], string> = {
  queued: 'bg-body-secondary text-body-secondary',
  sending: 'bg-info-subtle text-info-emphasis',
  sent: 'bg-success-subtle text-success-emphasis',
  failed: 'bg-danger-subtle text-danger-emphasis',
}
const statusText: Record<Sent['status'], string> = { queued: 'waiting', sending: 'sending', sent: 'sent', failed: 'failed' }

watch(() => [props.object, props.recordId], load, { immediate: true })
</script>

<template>
  <div v-if="shown" class="card"><div class="card-body">
    <div class="emails-head">
      <div class="section-title">{{ t('recordEmails.emails', { count: sent.length }) }}</div>
      <button v-if="accounts.length && !writing" class="btn btn-outline-secondary" @click="write">{{ t('recordEmails.writeAnEmail') }}</button>
    </div>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>

    <div v-if="writing" class="composer">
      <div class="grid cols-2">
        <div class="field">
          <label :for="`${datalist}-from`">{{ t('recordEmails.from') }} <span class="req">*</span></label>
          <select :id="`${datalist}-from`" class="form-select" v-model="draft.accountId">
            <option value="">{{ t('recordEmails.chooseAnAccount') }}</option>
            <option v-for="a in accounts" :key="a.id" :value="a.id">{{ a.fromName ? `${a.fromName} <${a.fromAddress}>` : a.fromAddress }}</option>
          </select>
        </div>
        <div class="field">
          <label :for="`${datalist}-to`">{{ t('recordEmails.to') }} <span class="req">*</span></label>
          <input :id="`${datalist}-to`" class="form-control" v-model="draft.to" type="email" :list="datalist" />
          <datalist :id="datalist">
            <option v-for="address in addresses" :key="address" :value="address" />
          </datalist>
        </div>
      </div>
      <div class="field">
        <label :for="`${datalist}-subject`">{{ t('recordEmails.subject') }} <span class="req">*</span></label>
        <input :id="`${datalist}-subject`" class="form-control" v-model="draft.subject" type="text" maxlength="300" />
      </div>
      <div class="field">
        <label :for="`${datalist}-body`">{{ t('recordEmails.message') }} <span class="req">*</span></label>
        <textarea :id="`${datalist}-body`" class="form-control" v-model="draft.body" rows="6" />
      </div>
      <div class="btn-row">
        <button
          class="btn btn-primary"
          :disabled="busy || !draft.accountId || !draft.to.trim() || !draft.subject.trim() || !draft.body.trim()"
          @click="send"
        >{{ busy ? t('recordEmails.sending') : t('recordEmails.send') }}</button>
        <button class="btn btn-outline-secondary" @click="writing = false">{{ t('recordEmails.cancel') }}</button>
      </div>
    </div>

    <div v-for="m in sent" :key="m.id" class="email">
      <button class="email-row" type="button" :aria-expanded="opened === m.id" @click="opened = opened === m.id ? null : m.id">
        <span class="email-subject">{{ m.subject }}</span>
        <span class="muted">{{ t('recordEmails.to2', { toAddress: m.toAddress, m: when(m) }) }}</span>
        <span class="badge rounded-pill" :class="statusClass[m.status]">{{ statusText[m.status] }}</span>
      </button>
      <div v-if="opened === m.id" class="email-open">
        <div class="muted small">{{ t('recordEmails.from2', { fromAddress: m.accountName ? `${m.accountName} <${m.fromAddress}>` : m.fromAddress }) }}</div>
        <div v-if="m.status === 'failed' && m.lastError" class="alert alert-danger small">{{ m.lastError }}</div>
        <pre class="email-body">{{ m.body }}</pre>
      </div>
    </div>
    <div v-if="!sent.length && !writing" class="empty">{{ t('recordEmails.noEmailsSentAbout') }}</div>
  </div></div>
</template>

<style scoped>
.emails-head { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
.composer { margin-bottom: 16px; }
.email { border-top: 1px solid var(--bs-border-color); }
.email-row {
  display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; width: 100%;
  padding: 10px 0; background: none; border: 0; color: inherit; text-align: left;
}
.email-subject { font-weight: 600; }
.email-row .badge { margin-left: auto; }
.email-open { padding: 0 0 12px; }
.email-body { white-space: pre-wrap; font-family: inherit; margin: 8px 0 0; }
</style>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { docs } from '../../help'

type Provider = 'smtp' | 'office365' | 'gmail' | 'ses' | 'sendgrid'
type Security = 'starttls' | 'tls' | 'none'

interface Settings {
  host?: string
  port?: number
  security?: Security
  username?: string
  region?: string
  clientId?: string
  tenantId?: string
}

interface Account {
  id: string
  name: string
  fromAddress: string
  fromName: string
  provider: Provider
  settings: Settings
  hasSecret: boolean
  isConnected: boolean
  connectedAs?: string
  allowedProfiles: string[]
  isActive: boolean
  isReady: boolean
}

interface Message {
  id: string
  accountName?: string
  fromAddress: string
  toAddress: string
  subject: string
  body: string
  status: 'queued' | 'sending' | 'sent' | 'failed'
  attempts: number
  nextAttemptAt?: string
  lastError?: string
  sentAt?: string
  objectApiName?: string
  recordId?: string
  formId?: string
  createdAt: string
}

interface Profile { id: string; name: string }

const providers: { value: Provider; label: string; secret: string }[] = [
  { value: 'smtp', label: 'SMTP server', secret: 'Password' },
  { value: 'office365', label: 'Office 365', secret: 'Client secret' },
  { value: 'gmail', label: 'Gmail / Google Workspace', secret: 'Client secret' },
  { value: 'ses', label: 'Amazon SES', secret: 'SMTP password' },
  { value: 'sendgrid', label: 'Twilio SendGrid', secret: 'API key' },
]
const providerLabel = (p: Provider) => providers.find((x) => x.value === p)?.label ?? p

const route = useRoute()
const router = useRouter()
const accounts = ref<Account[]>([])
const profiles = ref<Profile[]>([])
const redirectUrl = ref('')
const logOnly = ref(false)
const error = ref('')
const notice = ref('')

/** The account being added or changed; id is empty for a new one. */
interface Draft {
  id: string
  name: string
  fromAddress: string
  fromName: string
  provider: Provider
  settings: Settings
  secret: string
  hasSecret: boolean
  allowedProfiles: string[]
  isActive: boolean
}
const draft = ref<Draft | null>(null)
const secretLabel = computed(() => providers.find((p) => p.value === draft.value?.provider)?.secret ?? 'Password')
const signsIn = computed(() => draft.value?.provider === 'office365' || draft.value?.provider === 'gmail')

const messages = ref<Message[]>([])
const statusFilter = ref('')
const more = ref(false)
const opened = ref<string | null>(null)

async function load() {
  const list = await api.get<{ accounts: Account[]; redirectUrl: string; logOnly: boolean }>('/admin/email/accounts')
  accounts.value = list.accounts
  redirectUrl.value = list.redirectUrl
  logOnly.value = list.logOnly
  profiles.value = await api.get<Profile[]>('/admin/profiles')
  await loadMessages()
}

async function loadMessages(offset = 0) {
  const query = new URLSearchParams({ offset: String(offset) })
  if (statusFilter.value) query.set('status', statusFilter.value)
  const page = await api.get<{ messages: Message[]; more: boolean }>(`/admin/email/messages?${query}`)
  messages.value = offset ? [...messages.value, ...page.messages] : page.messages
  more.value = page.more
}

function startNew() {
  notice.value = ''
  draft.value = {
    id: '', name: '', fromAddress: '', fromName: '', provider: 'smtp', settings: { security: 'starttls' },
    secret: '', hasSecret: false, allowedProfiles: [], isActive: true,
  }
}

function edit(account: Account) {
  notice.value = ''
  draft.value = {
    id: account.id, name: account.name, fromAddress: account.fromAddress, fromName: account.fromName,
    provider: account.provider, settings: { ...account.settings }, secret: '', hasSecret: account.hasSecret,
    allowedProfiles: [...account.allowedProfiles], isActive: account.isActive,
  }
}

async function save() {
  if (!draft.value) return
  error.value = ''
  const d = draft.value
  const body: Record<string, unknown> = {
    name: d.name, fromAddress: d.fromAddress, fromName: d.fromName, provider: d.provider,
    settings: d.settings, allowedProfiles: d.allowedProfiles, isActive: d.isActive,
  }
  // A blank secret on a saved account keeps the one it has.
  if (d.secret || !d.id) body.secret = d.secret
  try {
    const saved = d.id
      ? await api.patch<Account>(`/admin/email/accounts/${d.id}`, body)
      : await api.post<Account>('/admin/email/accounts', body)
    draft.value = null
    const next = saved.isReady
      ? 'Send a test to check it works.'
      : saved.provider === 'office365' || saved.provider === 'gmail' ? 'Sign in to finish setting it up.' : ''
    notice.value = `Saved ${saved.name}. ${next}`
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function remove(account: Account) {
  if (!confirm(`Delete "${account.name}"? Forms and people using it can no longer send from it. Its send log stays.`)) return
  error.value = ''
  try {
    await api.del(`/admin/email/accounts/${account.id}`)
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function signIn(account: Account) {
  error.value = ''
  try {
    const { url } = await api.post<{ url: string }>(`/admin/email/accounts/${account.id}/sign-in`, {})
    window.location.assign(url)
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function sendTest(account: Account) {
  const to = prompt('Send a test email to:', '')
  if (to === null) return
  error.value = ''
  try {
    const m = await api.post<Message>(`/admin/email/accounts/${account.id}/test`, { to })
    notice.value = `Test email queued to ${m.toAddress}. Watch the send log below.`
    await loadMessages()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function retry(m: Message) {
  error.value = ''
  try {
    await api.post(`/admin/email/messages/${m.id}/retry`, {})
    await loadMessages()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function copyRedirect() {
  await navigator.clipboard.writeText(redirectUrl.value)
  notice.value = 'Copied the redirect address.'
}

function when(value?: string) {
  return value ? new Date(value).toLocaleString() : '—'
}

const statusClass: Record<Message['status'], string> = {
  queued: 'bg-body-secondary text-body-secondary',
  sending: 'bg-info-subtle text-info-emphasis',
  sent: 'bg-success-subtle text-success-emphasis',
  failed: 'bg-danger-subtle text-danger-emphasis',
}

onMounted(async () => {
  // Back from Microsoft or Google: say how it went, then tidy the address.
  const { connected, signInError } = route.query
  if (typeof connected === 'string') notice.value = 'Signed in. The account is ready to send; send a test to check.'
  if (typeof signInError === 'string') error.value = signInError
  if (connected || signInError) router.replace({ query: {} })
  await load()
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Email</h1>
      <div class="sub">The addresses MissionFlow sends from, and everything it has sent</div>
    </div>
    <button class="btn btn-primary" @click="startNew">New Account</button>
  </div>

  <div v-if="logOnly" class="alert alert-warning">
    EMAIL_DELIVERY is set to <code>log</code> on this server: email is written to the server log and marked sent, but
    never delivered.
  </div>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-success">{{ notice }}</div>

  <div v-if="draft" class="card"><div class="card-body">
    <div class="section-title">{{ draft.id ? `Change ${draft.name}` : 'New email account' }}</div>
    <div class="grid cols-3">
      <div class="field">
        <label for="email-name">Name <span class="req">*</span></label>
        <input id="email-name" class="form-control" v-model="draft.name" placeholder="Front desk" />
      </div>
      <div class="field">
        <label for="email-from-address">From address <span class="req">*</span></label>
        <input id="email-from-address" class="form-control" v-model="draft.fromAddress" type="email" placeholder="hello@example.org" />
      </div>
      <div class="field">
        <label for="email-from-name">From name</label>
        <input id="email-from-name" class="form-control" v-model="draft.fromName" placeholder="Example Org" />
      </div>
      <div class="field">
        <label for="email-provider">
          Provider <span class="req">*</span>
          <HelpTip
            :text="`Who delivers the email. Use the one your organization already sends with. [Setting up each provider](${docs.email})`"
            label="Help for Provider"
          />
        </label>
        <select id="email-provider" class="form-select" v-model="draft.provider">
          <option v-for="p in providers" :key="p.value" :value="p.value">{{ p.label }}</option>
        </select>
      </div>

      <template v-if="draft.provider === 'smtp'">
        <div class="field">
          <label for="email-server">Server <span class="req">*</span></label>
          <input id="email-server" class="form-control" v-model="draft.settings.host" placeholder="mail.example.org" />
        </div>
        <div class="field">
          <label for="email-security">Security</label>
          <select id="email-security" class="form-select" v-model="draft.settings.security">
            <option value="starttls">STARTTLS (usually port 587)</option>
            <option value="tls">TLS (usually port 465)</option>
            <option value="none">None — a relay on your own network only</option>
          </select>
        </div>
        <div class="field">
          <label for="email-port">Port</label>
          <input id="email-port" class="form-control" v-model.number="draft.settings.port" type="number" placeholder="Default for the security" />
        </div>
        <div class="field">
          <label for="email-user-name">User name</label>
          <input id="email-user-name" class="form-control" v-model="draft.settings.username" autocomplete="off" />
        </div>
      </template>

      <template v-if="draft.provider === 'ses'">
        <div class="field">
          <label for="email-aws-region">AWS region <span class="req">*</span></label>
          <input id="email-aws-region" class="form-control" v-model="draft.settings.region" placeholder="us-east-1" />
        </div>
        <div class="field">
          <label for="email-smtp-user-name">SMTP user name <span class="req">*</span></label>
          <input id="email-smtp-user-name" class="form-control" v-model="draft.settings.username" autocomplete="off" />
        </div>
      </template>

      <template v-if="signsIn">
        <div class="field">
          <label for="email-client-id">Client ID <span class="req">*</span></label>
          <input id="email-client-id" class="form-control" v-model="draft.settings.clientId" autocomplete="off" />
        </div>
        <div v-if="draft.provider === 'office365'" class="field">
          <label for="email-tenant-id">
            Tenant ID
            <HelpTip text="Your Microsoft directory's ID, from the app's Overview page. Leave blank for an app that any organization can use." label="Help for Tenant ID" />
          </label>
          <input id="email-tenant-id" class="form-control" v-model="draft.settings.tenantId" autocomplete="off" />
        </div>
      </template>

      <div class="field">
        <label for="email-field">{{ secretLabel }} <span v-if="!draft.hasSecret && draft.provider !== 'smtp'" class="req">*</span></label>
        <input id="email-field"
          class="form-control"
          v-model="draft.secret"
          type="password"
          autocomplete="new-password"
          :placeholder="draft.hasSecret ? 'Saved — leave blank to keep it' : ''"
        />
      </div>
    </div>

    <div v-if="signsIn" class="field">
      <label>Redirect address to register with your app</label>
      <div class="redirect-row">
        <input class="form-control" :value="redirectUrl" readonly />
        <button class="btn btn-outline-secondary" @click="copyRedirect">Copy</button>
      </div>
      <div class="muted small">After saving, use Sign in on the account to connect the mailbox.</div>
    </div>

    <div class="field">
      <label>
        Profiles that may send from it
        <HelpTip text="People with these profiles can pick this account when they email from a record. Administrators always can." label="Help for Profiles" />
      </label>
      <div class="profile-list">
        <label v-for="p in profiles" :key="p.id" class="form-check">
          <input class="form-check-input" type="checkbox" :value="p.id" v-model="draft.allowedProfiles" />
          {{ p.name }}
        </label>
        <span v-if="!profiles.length" class="muted">No profiles yet.</span>
      </div>
    </div>
    <label class="form-check">
      <input class="form-check-input" type="checkbox" v-model="draft.isActive" /> On
    </label>
    <div class="btn-row">
      <button class="btn btn-primary" :disabled="!draft.name || !draft.fromAddress" @click="save">Save</button>
      <button class="btn btn-outline-secondary" @click="draft = null">Cancel</button>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">Accounts</div>
    <div class="table-wrap" role="region" aria-label="Email accounts" tabindex="0">
      <table class="table table-hover align-middle">
        <thead>
          <tr><th>Name</th><th>From</th><th>Provider</th><th>Status</th><th>Actions</th></tr>
        </thead>
        <tbody>
          <tr v-for="account in accounts" :key="account.id">
            <td>{{ account.name }}</td>
            <td>
              {{ account.fromAddress }}
              <div v-if="account.connectedAs && account.connectedAs !== account.fromAddress" class="muted small">
                signed in as {{ account.connectedAs }}
              </div>
            </td>
            <td>{{ providerLabel(account.provider) }}</td>
            <td>
              <span v-if="!account.isActive" class="badge rounded-pill bg-body-secondary text-body-secondary">Off</span>
              <span v-else-if="account.isReady" class="badge rounded-pill bg-success-subtle text-success-emphasis">Ready</span>
              <span v-else class="badge rounded-pill bg-warning-subtle text-warning-emphasis">
                {{ account.provider === 'office365' || account.provider === 'gmail' ? 'Needs sign-in' : 'Needs its password or key' }}
              </span>
            </td>
            <td class="right">
              <div class="btn-row end">
                <button
                  v-if="account.provider === 'office365' || account.provider === 'gmail'"
                  class="btn btn-outline-secondary"
                  @click="signIn(account)"
                >{{ account.isConnected ? 'Sign in again' : 'Sign in' }}</button>
                <button class="btn btn-outline-secondary" :disabled="!account.isReady" @click="sendTest(account)">Send test</button>
                <button class="btn btn-outline-secondary" @click="edit(account)">Change</button>
                <button class="btn btn-outline-secondary" @click="remove(account)">Delete</button>
              </div>
            </td>
          </tr>
          <tr v-if="!accounts.length">
            <td colspan="5" class="muted">No accounts yet. Add one to send form confirmations and emails from records.</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="log-header">
      <div class="section-title">Send log</div>
      <select class="form-select log-filter" v-model="statusFilter" @change="loadMessages()" aria-label="Show">
        <option value="">Everything</option>
        <option value="queued">Waiting</option>
        <option value="sent">Sent</option>
        <option value="failed">Failed</option>
      </select>
    </div>
    <!-- On a phone this scrolls sideways, so it takes keyboard focus to scroll it. -->
    <div class="table-wrap" role="region" aria-label="Email sent and waiting" tabindex="0">
      <table class="table table-hover align-middle">
        <thead>
          <tr><th>When</th><th>To</th><th>Subject</th><th>From</th><th>Status</th><th>Actions</th></tr>
        </thead>
        <tbody>
          <template v-for="m in messages" :key="m.id">
            <tr class="clickable" @click="opened = opened === m.id ? null : m.id">
              <td class="muted">{{ when(m.sentAt ?? m.createdAt) }}</td>
              <td>{{ m.toAddress }}</td>
              <td>{{ m.subject }}</td>
              <td class="muted">{{ m.accountName ?? m.fromAddress }}</td>
              <td>
                <span class="badge rounded-pill" :class="statusClass[m.status]">{{ m.status }}</span>
                <div v-if="m.status === 'queued' && m.attempts" class="muted small">try {{ m.attempts + 1 }} at {{ when(m.nextAttemptAt) }}</div>
              </td>
              <td class="right">
                <button v-if="m.status === 'failed'" class="btn btn-outline-secondary" @click.stop="retry(m)">Send again</button>
              </td>
            </tr>
            <tr v-if="opened === m.id">
              <td colspan="6">
                <div v-if="m.lastError" class="alert alert-danger small">{{ m.lastError }}</div>
                <div class="muted small">
                  From {{ m.fromAddress }} ·
                  <router-link v-if="m.recordId && m.objectApiName" :to="`/o/${m.objectApiName}/${m.recordId}`">the record</router-link>
                  <router-link v-else-if="m.formId" :to="`/entries/${m.formId}`">form confirmation</router-link>
                  <span v-else>test</span>
                </div>
                <pre class="email-body">{{ m.body }}</pre>
              </td>
            </tr>
          </template>
          <tr v-if="!messages.length">
            <td colspan="6" class="muted">Nothing sent yet.</td>
          </tr>
        </tbody>
      </table>
    </div>
    <button v-if="more" class="btn btn-outline-secondary" @click="loadMessages(messages.length)">Show more</button>
  </div></div>
</template>

<style scoped>
.redirect-row { display: flex; gap: 8px; }
.profile-list { display: flex; flex-wrap: wrap; gap: 4px 20px; }
.log-header { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
.log-filter { width: auto; }
.clickable { cursor: pointer; }
.email-body { white-space: pre-wrap; font-family: inherit; margin: 8px 0 0; }
.btn-row.end { justify-content: flex-end; }
</style>

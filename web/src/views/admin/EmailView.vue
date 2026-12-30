<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { can } from '../../session'
import { docs } from '../../help'
import T from '../../components/T.vue'
import { t } from '../../i18n'
import { copyText } from '../../copyText'
import { showMoment } from '../../zone'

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
  sendAsUsers: boolean
  sendAsProfiles: string[]
  isActive: boolean
  isReady: boolean
}

/** A From people pick when they write an email, sent through an account. */
interface FromAddress {
  id: string
  address: string
  name: string
  accountId: string
  allowedProfiles: string[]
  isActive: boolean
}

interface Message {
  id: string
  accountName?: string
  fromAddress: string
  toAddress: string
  cc?: string[]
  bcc?: string[]
  subject: string
  body: string
  /** A markdown body as it was sent, made safe by the server. */
  html?: string
  status: 'queued' | 'sending' | 'sent' | 'failed'
  attempts: number
  nextAttemptAt?: string
  lastError?: string
  sentAt?: string
  objectApiName?: string
  recordId?: string
  formId?: string
  /** Set on an email about someone's password. */
  kind?: string
  createdAt: string
}

interface Profile { id: string; name: string }

const providers: { value: Provider; label: string; secret: string }[] = [
  { value: 'smtp', label: t('email.smtpServer'), secret: t('common.password') },
  { value: 'office365', label: t('email.office365'), secret: t('email.clientSecret') },
  { value: 'gmail', label: t('email.gmailGoogleWorkspace'), secret: t('email.clientSecret') },
  { value: 'ses', label: t('email.amazonSes'), secret: t('email.smtpPassword') },
  { value: 'sendgrid', label: t('email.twilioSendgrid'), secret: t('email.apiKey') },
]
const providerLabel = (p: Provider) => providers.find((x) => x.value === p)?.label ?? p

const route = useRoute()
const router = useRouter()
const accounts = ref<Account[]>([])
const profiles = ref<Profile[]>([])
const redirectUrl = ref('')
/** The account chosen to send password emails, or '' for whichever can. */
const passwordSender = ref('')
const senderSaved = ref(false)
const canSend = (account: Account) => account.isActive && account.isReady
/** The ones that can send, and the chosen one even when it can't. */
const senderChoices = computed(() => accounts.value.filter((a) => canSend(a) || a.id === passwordSender.value))
/** The one sending instead, while the chosen one can't. */
const standIn = computed(() => {
  const chosen = accounts.value.find((a) => a.id === passwordSender.value)
  return chosen && !canSend(chosen) ? { chosen: chosen.name, account: accounts.value.find(canSend)?.name } : null
})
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
  sendAsUsers: boolean
  sendAsProfiles: string[]
  isActive: boolean
}
const draft = ref<Draft | null>(null)

const addresses = ref<FromAddress[]>([])
/** The From address being added or changed; id is empty for a new one. */
const addressDraft = ref<FromAddress | null>(null)
const accountName = (id: string) => accounts.value.find((a) => a.id === id)?.name ?? '—'
function profileNames(ids: string[]) {
  const names = ids.map((id) => profiles.value.find((p) => p.id === id)?.name).filter(Boolean)
  return names.length ? names.join(', ') : t('email.administratorsOnly')
}
const secretLabel = computed(() => providers.find((p) => p.value === draft.value?.provider)?.secret ?? t('common.password'))
const signsIn = computed(() => draft.value?.provider === 'office365' || draft.value?.provider === 'gmail')

const messages = ref<Message[]>([])
const statusFilter = ref('')
const more = ref(false)
const opened = ref<string | null>(null)

async function load() {
  const list = await api.get<{ accounts: Account[]; redirectUrl: string; logOnly: boolean; passwordSender: string }>('/admin/email/accounts')
  accounts.value = list.accounts
  redirectUrl.value = list.redirectUrl
  // One deleted since is the same as none.
  passwordSender.value = list.accounts.some((a) => a.id === list.passwordSender) ? list.passwordSender : ''
  logOnly.value = list.logOnly
  profiles.value = await api.get<Profile[]>('/admin/profiles')
  addresses.value = await api.get<FromAddress[]>('/admin/email/addresses')
  await loadMessages()
}

async function choosePasswordSender(event: Event) {
  const select = event.target as HTMLSelectElement
  error.value = ''
  senderSaved.value = false
  try {
    passwordSender.value = (await api.put<{ passwordSender: string }>('/admin/email/password-sender', { accountId: select.value })).passwordSender
    senderSaved.value = true
  } catch (e) {
    error.value = (e as Error).message
    select.value = passwordSender.value
  }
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
    secret: '', hasSecret: false, allowedProfiles: [], sendAsUsers: false, sendAsProfiles: [], isActive: true,
  }
}

function edit(account: Account) {
  notice.value = ''
  draft.value = {
    id: account.id, name: account.name, fromAddress: account.fromAddress, fromName: account.fromName,
    provider: account.provider, settings: { ...account.settings }, secret: '', hasSecret: account.hasSecret,
    allowedProfiles: [...account.allowedProfiles], sendAsUsers: account.sendAsUsers,
    sendAsProfiles: [...account.sendAsProfiles], isActive: account.isActive,
  }
}

async function save() {
  if (!draft.value) return
  error.value = ''
  const d = draft.value
  const body: Record<string, unknown> = {
    name: d.name, fromAddress: d.fromAddress, fromName: d.fromName, provider: d.provider,
    settings: d.settings, allowedProfiles: d.allowedProfiles, sendAsUsers: d.sendAsUsers,
    sendAsProfiles: d.sendAsUsers ? d.sendAsProfiles : [], isActive: d.isActive,
  }
  // A blank secret on a saved account keeps the one it has.
  if (d.secret || !d.id) body.secret = d.secret
  try {
    const saved = d.id
      ? await api.patch<Account>(`/admin/email/accounts/${d.id}`, body)
      : await api.post<Account>('/admin/email/accounts', body)
    draft.value = null
    const next = saved.isReady
      ? t('email.sendATestTo')
      : saved.provider === 'office365' || saved.provider === 'gmail' ? t('email.signInToFinish') : ''
    notice.value = t('email.saved', { name: saved.name, next })
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function remove(account: Account) {
  if (!confirm(t('email.deleteFormsAndPeople', { name: account.name }))) return
  error.value = ''
  try {
    await api.del(`/admin/email/accounts/${account.id}`)
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

function newAddress() {
  notice.value = ''
  addressDraft.value = { id: '', address: '', name: '', accountId: accounts.value.length === 1 ? accounts.value[0].id : '', allowedProfiles: [], isActive: true }
}

function editAddress(a: FromAddress) {
  notice.value = ''
  addressDraft.value = { ...a, allowedProfiles: [...a.allowedProfiles] }
}

async function saveAddress() {
  const d = addressDraft.value
  if (!d) return
  error.value = ''
  const body = { address: d.address, name: d.name, accountId: d.accountId, allowedProfiles: d.allowedProfiles, isActive: d.isActive }
  try {
    const saved = d.id
      ? await api.patch<FromAddress>(`/admin/email/addresses/${d.id}`, body)
      : await api.post<FromAddress>('/admin/email/addresses', body)
    addressDraft.value = null
    notice.value = t('email.saved', { name: saved.address, next: '' })
    addresses.value = await api.get<FromAddress[]>('/admin/email/addresses')
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function removeAddress(a: FromAddress) {
  if (!confirm(t('email.deleteFromAddress', { address: a.address }))) return
  error.value = ''
  try {
    await api.del(`/admin/email/addresses/${a.id}`)
    addresses.value = await api.get<FromAddress[]>('/admin/email/addresses')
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
  const to = prompt(t('email.sendATestEmail'), '')
  if (to === null) return
  error.value = ''
  try {
    const m = await api.post<Message>(`/admin/email/accounts/${account.id}/test`, { to })
    notice.value = t('email.testEmailQueuedTo', { toAddress: m.toAddress })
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
  error.value = ''
  notice.value = ''
  if (await copyText(redirectUrl.value)) notice.value = t('email.copiedTheRedirectAddress')
  else error.value = t('pluginConnections.couldNotCopySelect')
}

function when(value?: string) {
  return value ? showMoment(value) : '—'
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
  if (typeof connected === 'string') notice.value = t('email.signedInTheAccount')
  if (typeof signInError === 'string') error.value = signInError
  if (connected || signInError) router.replace({ query: {} })
  await load()
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.admin.email') }}</h1>
      <div class="sub">{{ t('email.theAddressesMissionflowSends') }}</div>
    </div>
    <button v-if="can('email')" class="btn btn-primary" @click="startNew">{{ t('email.newAccount') }}</button>
  </div>

  <div v-if="logOnly" class="alert alert-warning">
    <T k="email.emailDeliveryIsSet"><template #code><code>log</code></template></T>
  </div>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-success">{{ notice }}</div>

  <div v-if="draft" class="card"><div class="card-body">
    <div class="section-title">{{ draft.id ? t('email.change', { name: draft.name }) : t('email.newEmailAccount') }}</div>
    <div class="grid cols-3">
      <div class="field">
        <label for="email-name">{{ t('common.name') }} <span class="req">*</span></label>
        <input id="email-name" class="form-control" v-model="draft.name" :placeholder="t('email.frontDesk')" />
      </div>
      <div class="field">
        <label for="email-from-address">{{ t('email.fromAddress') }} <span class="req">*</span></label>
        <input id="email-from-address" class="form-control" v-model="draft.fromAddress" type="email" placeholder="hello@example.org" />
      </div>
      <div class="field">
        <label for="email-from-name">{{ t('email.fromName') }}</label>
        <input id="email-from-name" class="form-control" v-model="draft.fromName" :placeholder="t('email.exampleOrg')" />
      </div>
      <div class="field">
        <label for="email-provider">
          {{ t('email.provider') }} <span class="req">*</span>
          <HelpTip
            :text="t('email.whoDeliversTheEmail', { email: docs.email })"
            :label="t('email.helpForProvider')"
          />
        </label>
        <select id="email-provider" class="form-select" v-model="draft.provider">
          <option v-for="p in providers" :key="p.value" :value="p.value">{{ p.label }}</option>
        </select>
      </div>

      <template v-if="draft.provider === 'smtp'">
        <div class="field">
          <label for="email-server">{{ t('email.server') }} <span class="req">*</span></label>
          <input id="email-server" class="form-control" v-model="draft.settings.host" placeholder="mail.example.org" />
        </div>
        <div class="field">
          <label for="email-security">{{ t('email.security') }}</label>
          <select id="email-security" class="form-select" v-model="draft.settings.security">
            <option value="starttls">{{ t('email.starttlsUsuallyPort587') }}</option>
            <option value="tls">{{ t('email.tlsUsuallyPort465') }}</option>
            <option value="none">{{ t('email.noneARelayOn') }}</option>
          </select>
        </div>
        <div class="field">
          <label for="email-port">{{ t('email.port') }}</label>
          <input id="email-port" class="form-control" v-model.number="draft.settings.port" type="number" :placeholder="t('email.defaultForTheSecurity')" />
        </div>
        <div class="field">
          <label for="email-user-name">{{ t('email.userName') }}</label>
          <input id="email-user-name" class="form-control" v-model="draft.settings.username" autocomplete="off" />
        </div>
      </template>

      <template v-if="draft.provider === 'ses'">
        <div class="field">
          <label for="email-aws-region">{{ t('email.awsRegion') }} <span class="req">*</span></label>
          <input id="email-aws-region" class="form-control" v-model="draft.settings.region" placeholder="us-east-1" />
        </div>
        <div class="field">
          <label for="email-smtp-user-name">{{ t('email.smtpUserName') }} <span class="req">*</span></label>
          <input id="email-smtp-user-name" class="form-control" v-model="draft.settings.username" autocomplete="off" />
        </div>
      </template>

      <template v-if="signsIn">
        <div class="field">
          <label for="email-client-id">{{ t('email.clientId') }} <span class="req">*</span></label>
          <input id="email-client-id" class="form-control" v-model="draft.settings.clientId" autocomplete="off" />
        </div>
        <div v-if="draft.provider === 'office365'" class="field">
          <label for="email-tenant-id">
            {{ t('email.tenantId') }}
            <HelpTip :text="t('email.yourMicrosoftDirectorysId')" :label="t('email.helpForTenantId')" />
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
          :placeholder="draft.hasSecret ? t('email.savedLeaveBlankTo') : ''"
        />
      </div>
    </div>

    <div v-if="signsIn" class="field">
      <label>{{ t('email.redirectAddressToRegister') }}</label>
      <div class="redirect-row">
        <input class="form-control" :value="redirectUrl" readonly />
        <button class="btn btn-outline-secondary" @click="copyRedirect">{{ t('common.copy') }}</button>
      </div>
      <div class="muted small">{{ t('email.afterSavingUseSign') }}</div>
    </div>

    <div class="field">
      <label>
        {{ t('email.profilesThatMaySend') }}
        <HelpTip :text="t('email.peopleWithTheseProfiles')" :label="t('email.helpForProfiles')" />
      </label>
      <div class="profile-list">
        <label v-for="p in profiles" :key="p.id" class="form-check">
          <input class="form-check-input" type="checkbox" :value="p.id" v-model="draft.allowedProfiles" />
          {{ p.name }}
        </label>
        <span v-if="!profiles.length" class="muted">{{ t('email.noProfilesYet') }}</span>
      </div>
    </div>
    <div class="field">
      <label class="form-check">
        <input class="form-check-input" type="checkbox" v-model="draft.sendAsUsers" /> {{ t('email.peopleMaySendAsThemselves') }}
      </label>
      <div class="muted small">{{ t('email.sendAsNeedsPermission') }} <a :href="`${docs.email}#sending-as-someone-else`" target="_blank" rel="noopener">{{ t('email.howToAllowIt') }}</a></div>
    </div>
    <div v-if="draft.sendAsUsers" class="field">
      <label>{{ t('email.profilesThatMaySendAs') }}</label>
      <div class="profile-list">
        <label v-for="p in profiles" :key="p.id" class="form-check">
          <input class="form-check-input" type="checkbox" :value="p.id" v-model="draft.sendAsProfiles" />
          {{ p.name }}
        </label>
        <span v-if="!profiles.length" class="muted">{{ t('email.noProfilesYet') }}</span>
      </div>
    </div>
    <label class="form-check">
      <input class="form-check-input" type="checkbox" v-model="draft.isActive" /> {{ t('common.on') }}
    </label>
    <div class="btn-row">
      <button class="btn btn-primary" :disabled="!draft.name || !draft.fromAddress" @click="save">{{ t('common.save') }}</button>
      <button class="btn btn-outline-secondary" @click="draft = null">{{ t('common.cancel') }}</button>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">{{ t('email.accounts') }}</div>
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr><th>{{ t('common.name') }}</th><th>{{ t('common.fromSender') }}</th><th>{{ t('email.provider') }}</th><th>{{ t('common.status') }}</th><th>{{ t('common.actions') }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="account in accounts" :key="account.id">
            <td>{{ account.name }}</td>
            <td>
              {{ account.fromAddress }}
              <div v-if="account.connectedAs && account.connectedAs !== account.fromAddress" class="muted small">
                {{ t('email.signedInAs', { connectedAs: account.connectedAs }) }}
              </div>
              <div v-if="account.sendAsUsers" class="muted small">{{ t('email.alsoSendsAsPeople') }}</div>
            </td>
            <td>{{ providerLabel(account.provider) }}</td>
            <td>
              <span v-if="!account.isActive" class="badge rounded-pill bg-body-secondary text-body-secondary">{{ t('common.off') }}</span>
              <span v-else-if="account.isReady" class="badge rounded-pill bg-success-subtle text-success-emphasis">{{ t('email.ready') }}</span>
              <span v-else class="badge rounded-pill bg-warning-subtle text-warning-emphasis">
                {{ account.provider === 'office365' || account.provider === 'gmail' ? t('email.needsSignIn') : t('email.needsItsPasswordOr') }}
              </span>
            </td>
            <td class="right">
              <div v-if="can('email')" class="btn-row end">
                <button
                  v-if="account.provider === 'office365' || account.provider === 'gmail'"
                  class="btn btn-outline-secondary"
                  @click="signIn(account)"
                >{{ account.isConnected ? t('email.signInAgain') : t('common.signIn') }}</button>
                <button class="btn btn-outline-secondary" :disabled="!account.isReady" @click="sendTest(account)">{{ t('email.sendTest') }}</button>
                <button class="btn btn-outline-secondary" @click="edit(account)">{{ t('email.change2') }}</button>
                <button class="btn btn-outline-secondary" @click="remove(account)">{{ t('common.delete') }}</button>
              </div>
            </td>
          </tr>
          <tr v-if="!accounts.length">
            <td colspan="5" class="muted">{{ t('email.noAccountsYetOne') }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="accounts.length" class="field password-sender">
      <label for="email-password-sender">{{ t('email.passwordSender') }}</label>
      <select
        id="email-password-sender" class="form-select" :value="passwordSender" :disabled="!can('email')"
        aria-describedby="email-password-sender-help" @change="choosePasswordSender"
      >
        <option value="">{{ t('email.anyThatCanSend') }}</option>
        <option v-for="account in senderChoices" :key="account.id" :value="account.id">{{ account.name }} ({{ account.fromAddress }})</option>
      </select>
      <div id="email-password-sender-help" class="muted small">
        {{ t('email.passwordSenderHelp') }} <span role="status"><template v-if="senderSaved">{{ t('common.saved') }}</template></span>
      </div>
      <div v-if="standIn" class="alert alert-warning small">
        {{ standIn.account ? t('email.senderStandIn', { chosen: standIn.chosen, account: standIn.account }) : t('email.senderCannot', { chosen: standIn.chosen }) }}
      </div>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="log-header">
      <div>
        <div class="section-title">{{ t('email.fromAddresses') }}</div>
        <div class="muted small">{{ t('email.fromAddressesHelp') }} <a :href="`${docs.email}#sending-as-someone-else`" target="_blank" rel="noopener">{{ t('email.howToAllowIt') }}</a></div>
      </div>
      <button v-if="can('email') && accounts.length && !addressDraft" class="btn btn-outline-secondary" @click="newAddress">{{ t('email.newFromAddress') }}</button>
    </div>

    <div v-if="addressDraft" class="address-form">
      <div class="grid cols-3">
        <div class="field">
          <label for="from-address">{{ t('email.fromAddress') }} <span class="req">*</span></label>
          <input id="from-address" v-model="addressDraft.address" class="form-control" type="email" placeholder="hello@example.org" />
        </div>
        <div class="field">
          <label for="from-address-name">{{ t('email.fromName') }}</label>
          <input id="from-address-name" v-model="addressDraft.name" class="form-control" :placeholder="t('email.exampleOrg')" />
        </div>
        <div class="field">
          <label for="from-address-account">{{ t('email.sentThrough') }} <span class="req">*</span></label>
          <select id="from-address-account" v-model="addressDraft.accountId" class="form-select">
            <option value="">{{ t('common.chooseAnAccount') }}</option>
            <option v-for="account in accounts" :key="account.id" :value="account.id">{{ account.name }}</option>
          </select>
        </div>
      </div>
      <div class="field">
        <label>
          {{ t('email.profilesThatMayUseIt') }}
          <HelpTip :text="t('email.peopleWithTheseProfilesCanPick')" :label="t('email.helpForProfiles')" />
        </label>
        <div class="profile-list">
          <label v-for="p in profiles" :key="p.id" class="form-check">
            <input v-model="addressDraft.allowedProfiles" class="form-check-input" type="checkbox" :value="p.id" />
            {{ p.name }}
          </label>
          <span v-if="!profiles.length" class="muted">{{ t('email.noProfilesYet') }}</span>
        </div>
      </div>
      <label class="form-check">
        <input v-model="addressDraft.isActive" class="form-check-input" type="checkbox" /> {{ t('common.on') }}
      </label>
      <div class="btn-row">
        <button class="btn btn-primary" :disabled="!addressDraft.address || !addressDraft.accountId" @click="saveAddress">{{ t('common.save') }}</button>
        <button class="btn btn-outline-secondary" @click="addressDraft = null">{{ t('common.cancel') }}</button>
      </div>
    </div>

    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr><th>{{ t('email.fromAddress') }}</th><th>{{ t('email.sentThrough') }}</th><th>{{ t('email.profilesThatMayUseIt') }}</th><th>{{ t('common.status') }}</th><th>{{ t('common.actions') }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="a in addresses" :key="a.id">
            <td>{{ a.name ? `${a.name} <${a.address}>` : a.address }}</td>
            <td>{{ accountName(a.accountId) }}</td>
            <td class="muted">{{ profileNames(a.allowedProfiles) }}</td>
            <td>
              <span v-if="a.isActive" class="badge rounded-pill bg-success-subtle text-success-emphasis">{{ t('common.on') }}</span>
              <span v-else class="badge rounded-pill bg-body-secondary text-body-secondary">{{ t('common.off') }}</span>
            </td>
            <td class="right">
              <div v-if="can('email')" class="btn-row end">
                <button class="btn btn-outline-secondary" @click="editAddress(a)">{{ t('email.change2') }}</button>
                <button class="btn btn-outline-secondary" @click="removeAddress(a)">{{ t('common.delete') }}</button>
              </div>
            </td>
          </tr>
          <tr v-if="!addresses.length">
            <td colspan="5" class="muted">{{ t('email.noFromAddressesYet') }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="log-header">
      <div class="section-title">{{ t('email.sendLog') }}</div>
      <select class="form-select log-filter" v-model="statusFilter" @change="loadMessages()" :aria-label="t('common.show')">
        <option value="">{{ t('common.everything') }}</option>
        <option value="queued">{{ t('email.waiting') }}</option>
        <option value="sent">{{ t('email.sent') }}</option>
        <option value="failed">{{ t('common.failed') }}</option>
      </select>
    </div>
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr><th>{{ t('common.when') }}</th><th>{{ t('common.toRecipient') }}</th><th>{{ t('common.subject') }}</th><th>{{ t('common.fromSender') }}</th><th>{{ t('common.status') }}</th><th>{{ t('common.actions') }}</th></tr>
        </thead>
        <tbody>
          <template v-for="m in messages" :key="m.id">
            <tr class="clickable" @click="opened = opened === m.id ? null : m.id">
              <td class="muted">{{ when(m.sentAt ?? m.createdAt) }}</td>
              <td>{{ m.toAddress }}</td>
              <td>{{ m.subject }}</td>
              <td class="muted">
                {{ m.fromAddress }}
                <div v-if="m.accountName" class="small">{{ t('email.via', { account: m.accountName }) }}</div>
              </td>
              <td>
                <span class="badge rounded-pill" :class="statusClass[m.status]">{{ m.status }}</span>
                <div v-if="m.status === 'queued' && m.attempts" class="muted small">{{ t('email.tryAt', { attempts: m.attempts + 1, nextAttemptAt: when(m.nextAttemptAt) }) }}</div>
              </td>
              <td class="right">
                <button v-if="m.status === 'failed' && can('email')" class="btn btn-outline-secondary" @click.stop="retry(m)">{{ t('email.sendAgain') }}</button>
              </td>
            </tr>
            <tr v-if="opened === m.id">
              <td colspan="6">
                <div v-if="m.lastError" class="alert alert-danger small">{{ m.lastError }}</div>
                <div v-if="m.cc?.length" class="muted small">{{ t('recordEmails.ccList', { addresses: m.cc.join(', ') }) }}</div>
                <div v-if="m.bcc?.length" class="muted small">{{ t('recordEmails.bccList', { addresses: m.bcc.join(', ') }) }}</div>
                <div class="muted small">
                  {{ t('email.from2', { fromAddress: m.fromAddress }) }}
                  <router-link v-if="m.recordId && m.objectApiName" :to="`/o/${m.objectApiName}/${m.recordId}`">{{ t('email.theRecord') }}</router-link>
                  <router-link v-else-if="m.formId" :to="`/entries/${m.formId}`">{{ t('email.formConfirmation') }}</router-link>
                  <span v-else>{{ m.kind ? t('email.passwordEmail') : t('email.test') }}</span>
                </div>
                <!-- eslint-disable-next-line vue/no-v-html -- made safe by the server -->
                <div v-if="m.html" class="help-content email-html" v-html="m.html"></div>
                <pre v-else class="email-body">{{ m.body }}</pre>
              </td>
            </tr>
          </template>
          <tr v-if="!messages.length">
            <td colspan="6" class="muted">{{ t('email.nothingSentYet') }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <button v-if="more" class="btn btn-outline-secondary" @click="loadMessages(messages.length)">{{ t('email.showMore') }}</button>
  </div></div>
</template>

<style scoped>
.password-sender { max-width: 480px; margin-top: 16px; }
.redirect-row { display: flex; gap: 8px; }
.profile-list { display: flex; flex-wrap: wrap; gap: 4px 20px; }
.log-header { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
.log-filter { width: auto; }
.log-header > .btn { flex: none; white-space: nowrap; }
.clickable { cursor: pointer; }
.email-body { white-space: pre-wrap; font-family: inherit; margin: 8px 0 0; }
.email-html { margin: 8px 0 0; font-size: inherit; }
.email-html :deep(p:last-child) { margin-bottom: 0; }
.btn-row.end { justify-content: flex-end; }
.address-form { border-bottom: 1px solid var(--bs-border-color); padding: 12px 0 16px; margin-bottom: 12px; }
</style>

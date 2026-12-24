<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import { can } from '../../session'
import T from '../../components/T.vue'
import { t } from '../../i18n'
import { showMoment } from '../../zone'

// A plugin's connections to outside services, such as a payment processor.
// Saving keys asks for the admin's password and two-step code, and every
// admin is emailed. If the keys belong to a different account than before,
// the server asks once more before saving.

interface Field { key: string; label: string; help?: string; secret?: boolean; options?: string[]; optional?: boolean }

interface Saved {
  settings: Record<string, string>
  secretsSet: string[]
  accountId: string
  accountName: string
  updatedAt?: string
}

interface ConnectionView {
  id: string
  label: string
  hosts: string[]
  fields: Field[]
  webhooks?: boolean
  saved: Saved | null
  webhookUrl?: string
  /** The desktop app, which no service can call. */
  desktop?: boolean
  auth: { kind: string }
}

interface AccountChange { message: string; accountFrom: string; accountTo: string; nameTo: string }

const props = defineProps<{ pluginId: string }>()

const list = ref<ConnectionView[]>([])
/** Those whose keys do something here: signing in needs a server. */
const usable = computed(() => list.value.filter((c) => !(c.desktop && c.auth.kind === 'signin')))
const values = ref<Record<string, Record<string, string>>>({})
const password = ref('')
const code = ref('')
const change = ref<{ id: string; account: AccountChange } | null>(null)
const error = ref('')
const notice = ref('')
const busy = ref(false)

function fill(c: ConnectionView) {
  const v: Record<string, string> = {}
  for (const f of c.fields) v[f.key] = f.secret ? '' : c.saved?.settings[f.key] ?? f.options?.[0] ?? ''
  values.value[c.id] = v
}

async function load() {
  list.value = await api.get<ConnectionView[]>(`/admin/plugins/${props.pluginId}/connections`)
  list.value.forEach(fill)
}

async function step(work: () => Promise<void>) {
  error.value = ''
  notice.value = ''
  busy.value = true
  try {
    await work()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

function save(c: ConnectionView, confirmAccount = '') {
  return step(async () => {
    const answer = await api.put<ConnectionView | { confirmAccount: AccountChange }>(
      `/admin/plugins/${props.pluginId}/connections/${c.id}`,
      { values: values.value[c.id], password: password.value, code: code.value, confirmAccount },
    )
    if ('confirmAccount' in answer) {
      change.value = { id: c.id, account: answer.confirmAccount }
      return
    }
    change.value = null
    password.value = ''
    code.value = ''
    notice.value = t('pluginConnections.savedEveryAdministratorHas', { label: c.label })
    await load()
  })
}

function remove(c: ConnectionView) {
  if (!confirm(t('pluginConnections.removeTheKeysFor', { label: c.label }))) return
  return step(async () => {
    await api.del(`/admin/plugins/${props.pluginId}/connections/${c.id}`)
    notice.value = t('pluginConnections.removedTheKeysFor', { label: c.label })
    await load()
  })
}

function replaceAddress(c: ConnectionView) {
  if (!confirm(t('pluginConnections.replaceAddressConfirm', { label: c.label }))) return
  return step(async () => {
    c.webhookUrl = (await api.post<{ webhookUrl: string }>(`/admin/plugins/${props.pluginId}/connections/${c.id}/replace-address`, {})).webhookUrl
    notice.value = t('pluginConnections.replacedTheAddress', { label: c.label })
  })
}

async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    notice.value = t('pluginConnections.copiedTheWebhookAddress')
  } catch {
    error.value = t('pluginConnections.couldNotCopySelect')
  }
}

const when = (at?: string) => (at ? showMoment(at) : '')

onMounted(() => step(load))
</script>

<template>
  <div class="connections">
    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <div v-if="notice" class="alert alert-success">{{ notice }}</div>

    <div v-for="c in usable" :key="c.id" class="connection">
      <div class="section-title">{{ c.label }}</div>
      <p class="small">
        <template v-if="c.saved">
          <T k="pluginConnections.connectedTo"><template #bold><strong>{{ c.saved.accountName || c.saved.accountId }}</strong></template></T>
          <span v-if="c.saved.accountName" class="muted">({{ c.saved.accountId }})</span>
          <span class="muted">{{ t('pluginConnections.saved', { updatedAt: when(c.saved.updatedAt) }) }}</span>
        </template>
        <span v-else class="muted">{{ t('pluginConnections.notSetUpThe', { hosts: c.hosts.join(', ') }) }}</span>
      </p>

      <div v-if="can('plugins')" class="form-grid">
        <div v-for="f in c.fields" :key="f.key" class="field">
          <label :for="`${c.id}-${f.key}`">{{ f.label }}<span v-if="f.optional" class="muted"> {{ t('pluginConnections.optional') }}</span></label>
          <select v-if="f.options?.length" :id="`${c.id}-${f.key}`" class="form-select" v-model="values[c.id][f.key]">
            <option v-for="o in f.options" :key="o" :value="o">{{ o }}</option>
          </select>
          <input
            v-else
            :id="`${c.id}-${f.key}`"
            class="form-control"
            :type="f.secret ? 'password' : 'text'"
            autocomplete="off"
            :placeholder="f.secret && c.saved?.secretsSet.includes(f.key) ? t('pluginConnections.savedLeaveBlankTo') : ''"
            v-model="values[c.id][f.key]"
          />
          <div v-if="f.help" class="muted small">{{ f.help }}</div>
        </div>
      </div>

      <div v-if="change?.id === c.id" class="alert alert-warning">
        <p>{{ change.account.message }}</p>
        <p class="small mb-2">
          <T k="pluginConnections.fromTo"><template #code><code>{{ change.account.accountFrom }}</code></template><template #bold><strong>{{ change.account.nameTo || change.account.accountTo }}</strong></template></T>
          <code v-if="change.account.nameTo">{{ change.account.accountTo }}</code>
        </p>
        <div class="btn-row">
          <button class="btn btn-warning" :disabled="busy" @click="save(c, change.account.accountTo)">
            {{ t('pluginConnections.switchTo', { accountTo: change.account.nameTo || change.account.accountTo }) }}
          </button>
          <button class="btn btn-outline-secondary" :disabled="busy" @click="change = null">{{ t('common.cancel') }}</button>
        </div>
      </div>

      <div v-if="can('plugins')" class="btn-row">
        <button class="btn btn-primary" :disabled="busy || !password || !code" @click="save(c)">{{ t('pluginConnections.saveKeys') }}</button>
        <button v-if="c.saved" class="btn btn-outline-danger" :disabled="busy" @click="remove(c)">{{ t('pluginConnections.removeKeys') }}</button>
      </div>

      <div v-if="c.webhooks && c.desktop" class="muted small">{{ t('pluginDesktop.noWebhooks', { label: c.label }) }}</div>
      <div v-if="c.webhooks && c.webhookUrl" class="webhook">
        <label class="small" :for="`${c.id}-webhook`">{{ t('pluginConnections.webhookAddressPasteIt', { label: c.label }) }}</label>
        <div class="input-group">
          <input :id="`${c.id}-webhook`" class="form-control" readonly :value="c.webhookUrl" />
          <button class="btn btn-outline-secondary" @click="copy(c.webhookUrl)">{{ t('common.copy') }}</button>
          <button class="btn btn-outline-secondary" :disabled="busy" @click="replaceAddress(c)">{{ t('pluginConnections.replaceAddress') }}</button>
        </div>
      </div>
    </div>

    <div v-if="usable.length && can('plugins')" class="confirm">
      <p class="muted small">
        {{ t('pluginConnections.savingKeysNeedsYour') }}
      </p>
      <div class="form-grid">
        <div class="field">
          <label for="connection-password">{{ t('common.yourPassword') }}</label>
          <input id="connection-password" class="form-control" type="password" autocomplete="current-password" v-model="password" />
        </div>
        <div class="field">
          <label for="connection-code">{{ t('pluginConnections.twoStepCode') }}</label>
          <input id="connection-code" class="form-control" inputmode="numeric" autocomplete="one-time-code" v-model="code" />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.connections { display: grid; gap: 16px; }
.connection { padding-bottom: 16px; border-bottom: 1px solid var(--bs-border-color); display: grid; gap: 10px; }
.form-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); gap: 10px 16px; }
.webhook { display: grid; gap: 4px; max-width: 640px; }
</style>

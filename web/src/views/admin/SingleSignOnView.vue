<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import { can } from '../../session'
import { t } from '../../i18n'
import { copyText } from '../../copyText'
import { ssoError } from '../../sso'
import { showMoment } from '../../zone'

// Single sign-on providers: OpenID Connect identity providers people sign in
// with beside their password. Each has ordered profile rules: the first rule
// listing one of a person's groups sets their profile at every sign-in.
// Saving asks for the admin's password and two-step code, and every admin
// is emailed, as for plugins' keys.

interface Provider { slug: string; settings: Record<string, string>; secretsSet: string[]; redirectUri: string; updatedAt?: string }
interface Settings { providers: Provider[]; redirectBase: string; desktop: boolean }
interface Profile { id: string; name: string; builtin?: string; permissions?: { adminTypes?: string[] } }
interface Rule { groups: string[]; profileId: string; typing: string }
interface AccountChange { message: string; accountFrom: string; accountTo: string; nameTo: string }
interface TestResult { provider: string; claims: Record<string, unknown>; groupClaim: string; groups: string[]; hasGroups: boolean; rule: number; profileId: string; refusal: string }

const route = useRoute()
const router = useRouter()
const settings = ref<Settings | null>(null)
const profiles = ref<Profile[]>([])
const error = ref('')
const notice = ref('')
const busy = ref(false)
const password = ref('')
const code = ref('')
const change = ref<AccountChange | null>(null)
const tested = ref<TestResult | null>(null)

/** The provider being added or changed; null when none is open. */
const editing = ref<{ slug: string; isNew: boolean } | null>(null)
const form = ref<Record<string, string>>({})
const rules = ref<Rule[]>([])
const trustMfa = ref(true)
const enabled = ref(false)
const secretSaved = ref(false)

const mayChange = computed(() => can('users'))
const holdsAdmin = (p: Profile) => p.builtin === 'admin' || !!p.permissions?.adminTypes?.length
/** The default may not open Setup; a rule may. */
const defaultChoices = computed(() => profiles.value.filter((p) => !holdsAdmin(p)))
const profileName = (id: string) => profiles.value.find((p) => p.id === id)?.name ?? id

/** A short name for addresses, from the display name. */
const slugOf = (name: string) => name.toLowerCase().normalize('NFKD').replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 40)
const slug = computed(() => (editing.value?.isNew ? slugOf(form.value.displayName ?? '') : editing.value?.slug ?? ''))
const redirectUri = computed(() => (settings.value && slug.value ? `${settings.value.redirectBase}${slug.value}/callback` : ''))

/** What is still missing, by field, so each can say so beside it. */
const missing = computed(() => {
  const m: Record<string, boolean> = {}
  for (const key of ['displayName', 'issuer', 'clientId']) m[key] = !form.value[key]?.trim()
  m.clientSecret = !secretSaved.value && !form.value.clientSecret
  m.rules = !rules.value.length || rules.value.some((r) => !r.groups.length || !r.profileId)
  m.defaultProfile = !form.value.defaultProfile
  m.slug = !slug.value
  return m
})
const ready = computed(() => !Object.values(missing.value).some(Boolean))

async function load() {
  const [s, p] = await Promise.all([api.get<Settings>('/admin/plugins/_sso/connections'), api.get<Profile[]>('/admin/profiles')])
  settings.value = s
  profiles.value = p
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

function open(p: Provider | null) {
  change.value = null
  const s = p?.settings ?? {}
  editing.value = p ? { slug: p.slug, isNew: false } : { slug: '', isNew: true }
  form.value = { displayName: '', issuer: '', clientId: '', clientSecret: '', defaultProfile: '', groupClaim: '', allowedDomains: '',
    extraScopes: '', authorizationUrl: '', tokenUrl: '', keysUrl: '', extraParams: '', ...s }
  form.value.clientSecret = ''
  secretSaved.value = !!p?.secretsSet.includes('clientSecret')
  rules.value = (s.rules ? (JSON.parse(s.rules) as Rule[]) : [{ groups: [], profileId: '' }]).map((r) => ({ ...r, typing: '' }))
  trustMfa.value = s.trustMfa !== 'off'
  enabled.value = s.enabled === 'on'
}

// Groups are typed one at a time: Enter or a comma adds one.
function addGroup(rule: Rule) {
  for (const g of rule.typing.split(',').map((x) => x.trim()).filter(Boolean)) if (!rule.groups.includes(g)) rule.groups.push(g)
  rule.typing = ''
}

function move(from: number, to: number) {
  if (to < 0 || to >= rules.value.length) return
  const [r] = rules.value.splice(from, 1)
  rules.value.splice(to, 0, r)
  seedDefault()
}

// The default starts as the bottom rule's profile, if it may be one.
function seedDefault() {
  if (form.value.defaultProfile) return
  const bottom = rules.value.at(-1)?.profileId
  if (bottom && defaultChoices.value.some((p) => p.id === bottom)) form.value.defaultProfile = bottom
}

let dragging = -1
const drop = (to: number) => { if (dragging >= 0) move(dragging, to); dragging = -1 }

function save(confirmAccount = '') {
  return step(async () => {
    rules.value.forEach(addGroup)
    const values: Record<string, string> = { ...form.value, rules: JSON.stringify(rules.value.map(({ groups, profileId }) => ({ groups, profileId }))),
      trustMfa: trustMfa.value ? 'on' : 'off', enabled: enabled.value ? 'on' : 'off' }
    const answer = await api.put<Provider | { confirmAccount: AccountChange }>(`/admin/plugins/_sso/connections/${slug.value}`,
      { values, password: password.value, code: code.value, confirmAccount })
    if ('confirmAccount' in answer) {
      change.value = answer.confirmAccount
      return
    }
    change.value = null
    password.value = ''
    code.value = ''
    editing.value = null
    notice.value = t('sso.saved', { name: values.displayName })
    await load()
  })
}

function remove(p: Provider) {
  if (!confirm(t('sso.removeConfirm', { name: p.settings.displayName }))) return
  return step(async () => {
    await api.del(`/admin/plugins/_sso/connections/${p.slug}`)
    notice.value = t('sso.removed', { name: p.settings.displayName })
    if (editing.value?.slug === p.slug) editing.value = null
    await load()
  })
}

const testAddress = (p: Provider) => `/api/auth/sso/${encodeURIComponent(p.slug)}/start?test=1`

async function copy(text: string) {
  if (await copyText(text)) notice.value = t('sso.copied')
  else error.value = t('pluginConnections.couldNotCopySelect')
}

onMounted(() => step(async () => {
  // Back from a test sign-in: what came back is after the #, taken out of
  // the address at once.
  const result = new URLSearchParams(window.location.hash.slice(1)).get('result')
  if (result) {
    try {
      const text = atob(result.replace(/-/g, '+').replace(/_/g, '/'))
      tested.value = JSON.parse(new TextDecoder().decode(Uint8Array.from(text, (c) => c.charCodeAt(0)))) as TestResult
    } catch {
      error.value = t('sso.testUnreadable')
    }
  }
  if (route.query.ssoError) error.value = ssoError(route.query.ssoError)
  if (result || route.query.ssoError || route.query.tested) router.replace({ query: {}, hash: '' })
  await load()
}))
</script>

<template>
  <div class="page">
    <h1>{{ t('nav.admin.singleSignOn') }}</h1>
    <p class="muted">{{ t('sso.intro') }}</p>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <div v-if="notice" class="alert alert-success">{{ notice }}</div>
    <div v-if="settings?.desktop" class="alert alert-secondary">{{ t('sso.desktop') }}</div>

    <div v-if="tested" class="card tested">
      <div class="section-title">{{ t('sso.testTitle', { name: settings?.providers.find((p) => p.slug === tested!.provider)?.settings.displayName ?? tested.provider }) }}</div>
      <p v-if="tested.refusal" class="text-danger">{{ t('sso.testRefused', { reason: ssoError(tested.refusal) }) }}</p>
      <p v-else class="text-success">{{ t('sso.testWorks', { profile: profileName(tested.profileId) }) }}</p>
      <p v-if="!tested.hasGroups">{{ t('sso.testNoGroups', { claim: tested.groupClaim }) }}</p>
      <template v-else>
        <p>{{ t('sso.testGroups', { claim: tested.groupClaim }) }}</p>
        <ul class="plain-list">
          <li v-for="g in tested.groups" :key="g"><code>{{ g }}</code> <button class="btn btn-sm btn-link" @click="copy(g)">{{ t('common.copy') }}</button></li>
        </ul>
        <p>{{ tested.rule >= 0 ? t('sso.testRule', { n: tested.rule + 1 }) : t('sso.testNoRule') }}</p>
      </template>
      <details>
        <summary>{{ t('sso.testClaims') }}</summary>
        <pre>{{ JSON.stringify(tested.claims, null, 2) }}</pre>
      </details>
      <div><button class="btn btn-outline-secondary btn-sm" @click="tested = null">{{ t('common.close') }}</button></div>
    </div>

    <table v-if="settings?.providers.length" class="table">
      <thead><tr><th>{{ t('sso.displayName') }}</th><th>{{ t('sso.issuer') }}</th><th>{{ t('common.status') }}</th><th>{{ t('common.actions') }}</th></tr></thead>
      <tbody>
        <tr v-for="p in settings.providers" :key="p.slug">
          <td>{{ p.settings.displayName }} <span class="muted small">({{ p.slug }})</span></td>
          <td><code>{{ p.settings.issuer }}</code></td>
          <td>{{ p.settings.enabled === 'on' ? t('common.on') : t('common.off') }}<div v-if="p.updatedAt" class="muted small">{{ showMoment(p.updatedAt) }}</div></td>
          <td class="btn-row">
            <button v-if="mayChange" class="btn btn-sm btn-outline-primary" :disabled="busy" @click="open(p)">{{ t('common.edit') }}</button>
            <a v-if="mayChange" class="btn btn-sm btn-outline-secondary" :href="testAddress(p)" target="_blank" rel="noopener">{{ t('sso.test') }}</a>
            <button v-if="mayChange" class="btn btn-sm btn-outline-danger" :disabled="busy" @click="remove(p)">{{ t('common.delete') }}</button>
          </td>
        </tr>
      </tbody>
    </table>
    <p v-else-if="settings" class="muted">{{ t('sso.none') }}</p>
    <div v-if="mayChange && !editing && !settings?.desktop"><button class="btn btn-primary" @click="open(null)">{{ t('sso.add') }}</button></div>

    <form v-if="editing" class="card provider" @submit.prevent="save()">
      <div class="section-title">{{ editing.isNew ? t('sso.add') : form.displayName }}</div>

      <div class="form-grid">
        <div class="field">
          <label for="sso-name">{{ t('sso.displayName') }}</label>
          <input id="sso-name" v-model="form.displayName" class="form-control" maxlength="60" />
          <div class="muted small">{{ t('sso.displayNameHelp') }}</div>
          <div v-if="missing.displayName" class="text-danger small">{{ t('common.required') }}</div>
        </div>
        <div class="field">
          <label for="sso-issuer">{{ t('sso.issuer') }}</label>
          <input id="sso-issuer" v-model="form.issuer" class="form-control" type="url" placeholder="https://" />
          <div v-if="missing.issuer" class="text-danger small">{{ t('common.required') }}</div>
        </div>
        <div class="field">
          <label for="sso-client">{{ t('email.clientId') }}</label>
          <input id="sso-client" v-model="form.clientId" class="form-control" autocomplete="off" />
          <div v-if="missing.clientId" class="text-danger small">{{ t('common.required') }}</div>
        </div>
        <div class="field">
          <label for="sso-secret">{{ t('email.clientSecret') }}</label>
          <input id="sso-secret" v-model="form.clientSecret" class="form-control" type="password" autocomplete="off"
            :placeholder="secretSaved ? t('sso.secretSet') : ''" />
          <div v-if="missing.clientSecret" class="text-danger small">{{ t('common.required') }}</div>
        </div>
      </div>

      <div class="field">
        <label for="sso-redirect">{{ t('sso.redirectUri') }}</label>
        <div class="input-group">
          <input id="sso-redirect" class="form-control" readonly :value="redirectUri" />
          <button type="button" class="btn btn-outline-secondary" :disabled="!redirectUri" @click="copy(redirectUri)">{{ t('common.copy') }}</button>
        </div>
        <div class="muted small">{{ t('sso.redirectUriHelp') }}</div>
      </div>

      <div class="field">
        <div class="label">{{ t('sso.rules') }}</div>
        <div class="muted small">{{ t('sso.rulesHelp') }}</div>
        <div v-for="(rule, i) in rules" :key="i" class="rule" draggable="true" @dragstart="dragging = i" @dragover.prevent @drop="drop(i)">
          <span class="handle" :aria-label="t('sso.drag')">⠿</span>
          <span class="order">{{ i + 1 }}</span>
          <div class="groups">
            <span v-for="g in rule.groups" :key="g" class="badge text-bg-light tag">{{ g }}
              <button type="button" class="btn-close btn-sm" :aria-label="t('common.removeOf', { name: g })" @click="rule.groups = rule.groups.filter((x) => x !== g)"></button>
            </span>
            <input v-model="rule.typing" class="form-control form-control-sm" :aria-label="t('sso.groupsFor', { n: i + 1 })" :placeholder="t('sso.addGroup')"
              @keydown.enter.prevent="addGroup(rule)" @keydown="$event.key === ',' && ($event.preventDefault(), addGroup(rule))" @blur="addGroup(rule)" />
          </div>
          <select v-model="rule.profileId" class="form-select form-select-sm" :aria-label="t('sso.profileFor', { n: i + 1 })" @change="seedDefault">
            <option value="" disabled>{{ t('sso.pickProfile') }}</option>
            <option v-for="p in profiles" :key="p.id" :value="p.id">{{ p.name }}</option>
          </select>
          <button type="button" class="btn btn-sm btn-outline-secondary" :disabled="i === 0" :aria-label="t('sso.up', { n: i + 1 })" @click="move(i, i - 1)">↑</button>
          <button type="button" class="btn btn-sm btn-outline-secondary" :disabled="i === rules.length - 1" :aria-label="t('sso.down', { n: i + 1 })" @click="move(i, i + 1)">↓</button>
          <button type="button" class="btn btn-sm btn-outline-danger" :aria-label="t('lookupEditor.removeRule', { n: i + 1 })" @click="rules.splice(i, 1)">✕</button>
        </div>
        <div><button type="button" class="btn btn-sm btn-outline-primary" @click="rules.push({ groups: [], profileId: '', typing: '' })">{{ t('lookupEditor.addARule') }}</button></div>
        <div v-if="missing.rules" class="text-danger small">{{ t('sso.rulesRequired') }}</div>
      </div>

      <div class="form-grid">
        <div class="field">
          <label for="sso-default">{{ t('sso.defaultProfile') }}</label>
          <select id="sso-default" v-model="form.defaultProfile" class="form-select">
            <option value="" disabled>{{ t('sso.pickProfile') }}</option>
            <option v-for="p in defaultChoices" :key="p.id" :value="p.id">{{ p.name }}</option>
          </select>
          <div class="muted small">{{ t('sso.defaultProfileHelp') }}</div>
          <div v-if="missing.defaultProfile" class="text-danger small">{{ t('common.required') }}</div>
        </div>
        <div class="field">
          <label for="sso-claim">{{ t('sso.groupClaim') }} <span class="muted">{{ t('pluginConnections.optional') }}</span></label>
          <input id="sso-claim" v-model="form.groupClaim" class="form-control" />
        </div>
        <div class="field">
          <label for="sso-domains">{{ t('sso.allowedDomains') }} <span class="muted">{{ t('pluginConnections.optional') }}</span></label>
          <input id="sso-domains" v-model="form.allowedDomains" class="form-control" />
          <div class="muted small">{{ t('sso.allowedDomainsHelp') }}</div>
        </div>
      </div>

      <div class="form-check">
        <input id="sso-trust" v-model="trustMfa" class="form-check-input" type="checkbox" />
        <label class="form-check-label" for="sso-trust">{{ t('sso.trustMfa') }}</label>
        <div class="muted small">{{ t('sso.trustMfaHelp') }}</div>
      </div>
      <div class="form-check">
        <input id="sso-enabled" v-model="enabled" class="form-check-input" type="checkbox" />
        <label class="form-check-label" for="sso-enabled">{{ t('sso.enabled') }}</label>
        <div class="muted small">{{ t('sso.enabledHelp') }}</div>
      </div>

      <details>
        <summary>{{ t('sso.advanced') }}</summary>
        <div class="form-grid mt-2">
          <div class="field">
            <label for="sso-scopes">{{ t('sso.extraScopes') }}</label>
            <input id="sso-scopes" v-model="form.extraScopes" class="form-control" />
            <div class="muted small">{{ t('sso.extraScopesHelp') }}</div>
          </div>
          <div class="field">
            <label for="sso-auth-url">{{ t('sso.authorizationUrl') }}</label>
            <input id="sso-auth-url" v-model="form.authorizationUrl" class="form-control" type="url" />
          </div>
          <div class="field">
            <label for="sso-token-url">{{ t('sso.tokenUrl') }}</label>
            <input id="sso-token-url" v-model="form.tokenUrl" class="form-control" type="url" />
          </div>
          <div class="field">
            <label for="sso-keys-url">{{ t('sso.keysUrl') }}</label>
            <input id="sso-keys-url" v-model="form.keysUrl" class="form-control" type="url" />
          </div>
        </div>
        <div class="muted small">{{ t('sso.overridesHelp') }}</div>
        <div class="field mt-2">
          <label for="sso-params">{{ t('sso.extraParams') }}</label>
          <textarea id="sso-params" v-model="form.extraParams" class="form-control" rows="3"></textarea>
          <div class="muted small">{{ t('sso.extraParamsHelp') }}</div>
        </div>
      </details>

      <div v-if="change" class="alert alert-warning">
        <p>{{ change.message }}</p>
        <div class="btn-row">
          <button type="button" class="btn btn-warning" :disabled="busy" @click="save(change.accountTo)">{{ t('sso.confirmIssuer') }}</button>
          <button type="button" class="btn btn-outline-secondary" :disabled="busy" @click="change = null">{{ t('common.cancel') }}</button>
        </div>
      </div>

      <p class="muted small">{{ t('pluginConnections.savingKeysNeedsYour') }}</p>
      <div class="form-grid">
        <div class="field">
          <label for="sso-password">{{ t('common.yourPassword') }}</label>
          <input id="sso-password" v-model="password" class="form-control" type="password" autocomplete="current-password" />
        </div>
        <div class="field">
          <label for="sso-code">{{ t('pluginConnections.twoStepCode') }}</label>
          <input id="sso-code" v-model="code" class="form-control" inputmode="numeric" autocomplete="one-time-code" />
        </div>
      </div>
      <div class="btn-row">
        <button class="btn btn-primary" :disabled="busy || !ready || !password || !code">{{ t('common.save') }}</button>
        <button type="button" class="btn btn-outline-secondary" :disabled="busy" @click="editing = null">{{ t('common.cancel') }}</button>
      </div>
    </form>
  </div>
</template>

<style scoped>
.page { display: grid; gap: 16px; }
.card { padding: 16px; display: grid; gap: 12px; }
/* A grid item is as wide as its content unless told it may shrink, which
   on a phone pushed the form past the screen's edge. */
.card > * { min-width: 0; }
.form-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(240px, 100%), 1fr)); gap: 10px 16px; }
.field { display: grid; gap: 4px; }
.rule { display: grid; grid-template-columns: auto auto 1fr minmax(160px, 220px) auto auto auto; gap: 8px; align-items: center; }
.handle { cursor: grab; }
.groups { display: flex; flex-wrap: wrap; gap: 4px; align-items: center; }
.groups input { width: auto; flex: 1; min-width: 120px; }
.tag { display: inline-flex; gap: 4px; align-items: center; }
.tested pre { max-height: 300px; overflow: auto; }
/* On a narrow screen a rule's groups and profile each take a whole line,
   and the buttons that move and remove it wrap under them. */
@media (max-width: 720px) {
  .rule { display: flex; flex-wrap: wrap; }
  .rule .groups, .rule select { flex: 1 1 100%; }
}
</style>

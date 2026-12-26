<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { docs } from '../../help'
import { can } from '../../session'
import type { UserPublic } from '../../types'
import { t } from '../../i18n'
import { copyText } from '../../copyText'
import { fromBox, showDay } from '../../zone'

interface TokenDTO {
  id: string
  name: string
  prefix: string
  userId: string
  userName: string | null
  userIsAdmin: boolean
  userHoldsAdmin?: boolean
  isActive: boolean
  expiresAt: string | null
  lastUsedAt: string | null
  createdAt: string | null
}

const tokens = ref<TokenDTO[]>([])
const users = ref<UserPublic[]>([])
const error = ref('')
const creating = ref(false)
const draft = ref({ name: '', userId: '', expiresAt: '' })
/// Held only until the admin dismisses it — the server cannot show it again.
const issued = ref<{ name: string; plaintext: string } | null>(null)
const copied = ref(false)

const activeUsers = computed(() => users.value.filter((user) => user.isActive && (can('profiles') || !user.holdsAdmin)))
// A token for someone holding an admin permission type can use it, so only
// those who can edit profiles may touch one.
const locked = (token: TokenDTO) => !!token.userHoldsAdmin && !can('profiles')

async function load() {
  tokens.value = await api.get<TokenDTO[]>('/admin/tokens')
  users.value = await api.get<UserPublic[]>('/admin/users')
}

async function create() {
  error.value = ''
  try {
    const result = await api.post<{ token: TokenDTO; plaintext: string }>('/admin/tokens', {
      name: draft.value.name,
      userId: draft.value.userId,
      expiresAt: draft.value.expiresAt ? fromBox(`${draft.value.expiresAt}T00:00`) : null,
    })
    issued.value = { name: result.token.name, plaintext: result.plaintext }
    copied.value = false
    creating.value = false
    draft.value = { name: '', userId: '', expiresAt: '' }
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function update(token: TokenDTO, patch: Record<string, unknown>) {
  error.value = ''
  try {
    await api.patch(`/admin/tokens/${token.id}`, patch)
  } catch (e) {
    error.value = (e as Error).message
  }
  await load()
}

async function revoke(token: TokenDTO) {
  if (!confirm(t('apiTokens.revokeAnythingUsingIt', { name: token.name }))) return
  error.value = ''
  try {
    await api.del(`/admin/tokens/${token.id}`)
  } catch (e) {
    error.value = (e as Error).message
  }
  await load()
}

async function copy() {
  if (!issued.value) return
  error.value = ''
  if (await copyText(issued.value.plaintext)) copied.value = true
  else error.value = t('support.couldNotCopy')
}

function formatDate(value: string | null) {
  return value ? showDay(value) : '—'
}

const selectedUser = computed(() => users.value.find((user) => user.id === draft.value.userId))

onMounted(load)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.admin.tokens') }}</h1>
      <div class="sub">{{ t('apiTokens.credentialsForIntegrationsReading') }}</div>
    </div>
    <button class="btn btn-primary" @click="creating = !creating">{{ t('apiTokens.newToken') }}</button>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="issued" class="card"><div class="card-body">
    <div class="section-title">{{ t('apiTokens.copyNow', { name: issued.name }) }}</div>
    <p class="muted">
      {{ t('apiTokens.thisIsTheOnly') }}
    </p>
    <div class="field">
      <input class="form-control" :value="issued.plaintext" readonly :aria-label="t('apiTokens.theToken', { name: issued.name })" @focus="($event.target as HTMLInputElement).select()" />
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" @click="copy">{{ copied ? t('common.copied') : t('common.copy') }}</button>
      <button class="btn btn-outline-secondary" @click="issued = null">{{ t('common.done') }}</button>
    </div>
  </div></div>

  <div v-if="creating" class="card"><div class="card-body">
    <div class="section-title">{{ t('apiTokens.newToken2') }}</div>
    <div class="grid cols-3">
      <div class="field">
        <label for="token-name">{{ t('common.name') }} <span class="req">*</span></label>
        <input id="token-name" class="form-control" v-model="draft.name" :placeholder="t('apiTokens.windmill')" />
      </div>
      <div class="field">
        <label for="token-acts-as">
          {{ t('apiTokens.actsAs') }} <span class="req">*</span>
          <HelpTip
            :text="t('apiTokens.theTokenInheritsThis', { permissions: docs.permissions })"
            :label="t('apiTokens.helpForActsAs')"
          />
        </label>
        <select id="token-acts-as" class="form-select" v-model="draft.userId">
          <option value="">{{ t('apiTokens.chooseAUser') }}</option>
          <option v-for="user in activeUsers" :key="user.id" :value="user.id">
            {{ user.name }} ({{ user.email }})
          </option>
        </select>
      </div>
      <div class="field">
        <label for="token-expires">{{ t('apiTokens.expires') }}</label>
        <input id="token-expires" class="form-control" v-model="draft.expiresAt" type="date" />
      </div>
    </div>
    <div v-if="selectedUser?.isAdmin" class="alert alert-warning">
      {{ t('apiTokens.isAnAdministratorSo', { name: selectedUser?.name }) }}
    </div>
    <div v-else-if="selectedUser?.holdsAdmin" class="alert alert-warning">
      {{ t('apiTokens.holdsAdminPermissionTypes', { name: selectedUser?.name }) }}
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" :disabled="!draft.name || !draft.userId" @click="create">{{ t('apiTokens.createToken') }}</button>
      <button class="btn btn-outline-secondary" @click="creating = false">{{ t('common.cancel') }}</button>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr>
            <th>{{ t('common.name') }}</th>
            <th>{{ t('apiTokens.token') }}</th>
            <th>{{ t('apiTokens.actsAs') }}</th>
            <th>
              {{ t('common.active') }}
              <HelpTip
                :text="t('apiTokens.untickingStopsTheToken')"
                :label="t('common.helpForActive')"
              />
            </th>
            <th>{{ t('apiTokens.expires') }}</th>
            <th>
              {{ t('apiTokens.lastUsed') }}
              <HelpTip
                :text="t('apiTokens.stampedAtMostEvery')"
                :label="t('apiTokens.helpForLastUsed')"
              />
            </th>
            <th>{{ t('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="token in tokens" :key="token.id">
            <td>{{ token.name }}</td>
            <td class="muted">{{ token.prefix }}…</td>
            <td>
              {{ token.userName ?? '—' }}
              <span v-if="token.userIsAdmin" class="badge rounded-pill bg-body-secondary text-body-secondary" style="margin-left: 6px">{{ t('apiTokens.admin') }}</span>
              <span v-else-if="token.userHoldsAdmin" class="badge rounded-pill bg-body-secondary text-body-secondary" style="margin-left: 6px">{{ t('apiTokens.someOfSetup') }}</span>
            </td>
            <td>
              <input
                class="form-check-input"
                type="checkbox"
                :checked="token.isActive"
                :disabled="locked(token)"
                :aria-label="t('common.isActive', { name: token.name })"
                @change="update(token, { isActive: ($event.target as HTMLInputElement).checked })"
              />
            </td>
            <td class="muted">{{ formatDate(token.expiresAt) }}</td>
            <td class="muted">{{ formatDate(token.lastUsedAt) }}</td>
            <td class="right"><button class="btn btn-outline-secondary" :disabled="locked(token)" @click="revoke(token)">{{ t('apiTokens.revoke') }}</button></td>
          </tr>
          <tr v-if="!tokens.length">
            <td colspan="7" class="muted">
              {{ t('apiTokens.noTokensYetAn') }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
</template>

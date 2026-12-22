<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { docs } from '../../help'
import { can } from '../../session'
import type { UserPublic } from '../../types'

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
      expiresAt: draft.value.expiresAt ? new Date(draft.value.expiresAt).toISOString() : null,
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
  if (!confirm(`Revoke "${token.name}"? Anything using it stops working immediately.`)) return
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
  await navigator.clipboard.writeText(issued.value.plaintext)
  copied.value = true
}

function formatDate(value: string | null) {
  return value ? new Date(value).toLocaleDateString() : '—'
}

const selectedUser = computed(() => users.value.find((user) => user.id === draft.value.userId))

onMounted(load)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>API Tokens</h1>
      <div class="sub">Credentials for integrations reading the event feed</div>
    </div>
    <button class="btn btn-primary" @click="creating = !creating">New Token</button>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="issued" class="card"><div class="card-body">
    <div class="section-title">Copy “{{ issued.name }}” now</div>
    <p class="muted">
      This is the only time the token is shown. Only a hash is stored, so it cannot be
      recovered — if you lose it, revoke this one and issue another.
    </p>
    <div class="field">
      <input class="form-control" :value="issued.plaintext" readonly :aria-label="`The token “${issued.name}”`" @focus="($event.target as HTMLInputElement).select()" />
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" @click="copy">{{ copied ? 'Copied' : 'Copy' }}</button>
      <button class="btn btn-outline-secondary" @click="issued = null">Done</button>
    </div>
  </div></div>

  <div v-if="creating" class="card"><div class="card-body">
    <div class="section-title">New token</div>
    <div class="grid cols-3">
      <div class="field">
        <label for="token-name">Name <span class="req">*</span></label>
        <input id="token-name" class="form-control" v-model="draft.name" placeholder="Windmill" />
      </div>
      <div class="field">
        <label for="token-acts-as">
          Acts as <span class="req">*</span>
          <HelpTip
            :text="`The token inherits this user's profile, and every permission check applies to it unchanged. Point it at a limited user — usually one created just for the integration — rather than an administrator. [Permissions](${docs.permissions})`"
            label="Help for Acts as"
          />
        </label>
        <select id="token-acts-as" class="form-select" v-model="draft.userId">
          <option value="">Choose a user</option>
          <option v-for="user in activeUsers" :key="user.id" :value="user.id">
            {{ user.name }} ({{ user.email }})
          </option>
        </select>
      </div>
      <div class="field">
        <label for="token-expires">Expires</label>
        <input id="token-expires" class="form-control" v-model="draft.expiresAt" type="date" />
      </div>
    </div>
    <div v-if="selectedUser?.isAdmin" class="alert alert-warning">
      {{ selectedUser?.name }} is an administrator, so this token will be able to do anything
      an administrator can, including changing the schema.
    </div>
    <div v-else-if="selectedUser?.holdsAdmin" class="alert alert-warning">
      {{ selectedUser?.name }} holds admin permission types, so this token will be able to change those parts of Setup.
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" :disabled="!draft.name || !draft.userId" @click="create">Create token</button>
      <button class="btn btn-outline-secondary" @click="creating = false">Cancel</button>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr>
            <th>Name</th>
            <th>Token</th>
            <th>Acts as</th>
            <th>
              Active
              <HelpTip
                text="Unticking stops the token working but keeps the row, so you can see it existed. Revoke deletes it."
                label="Help for Active"
              />
            </th>
            <th>Expires</th>
            <th>
              Last used
              <HelpTip
                text="Stamped at most every five minutes — accurate enough to spot a token nothing calls any more."
                label="Help for Last used"
              />
            </th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="token in tokens" :key="token.id">
            <td>{{ token.name }}</td>
            <td class="muted">{{ token.prefix }}…</td>
            <td>
              {{ token.userName ?? '—' }}
              <span v-if="token.userIsAdmin" class="badge rounded-pill bg-body-secondary text-body-secondary" style="margin-left: 6px">admin</span>
              <span v-else-if="token.userHoldsAdmin" class="badge rounded-pill bg-body-secondary text-body-secondary" style="margin-left: 6px">some of Setup</span>
            </td>
            <td>
              <input
                class="form-check-input"
                type="checkbox"
                :checked="token.isActive"
                :disabled="locked(token)"
                :aria-label="`${token.name} is active`"
                @change="update(token, { isActive: ($event.target as HTMLInputElement).checked })"
              />
            </td>
            <td class="muted">{{ formatDate(token.expiresAt) }}</td>
            <td class="muted">{{ formatDate(token.lastUsedAt) }}</td>
            <td class="right"><button class="btn btn-outline-secondary" :disabled="locked(token)" @click="revoke(token)">Revoke</button></td>
          </tr>
          <tr v-if="!tokens.length">
            <td colspan="7" class="muted">
              No tokens yet. An integration needs one to read the event feed.
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
</template>

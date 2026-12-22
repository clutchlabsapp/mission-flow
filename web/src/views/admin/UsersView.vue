<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { offered } from '../../i18n'
import { can } from '../../session'
import type { PermissionSet, UserPublic } from '../../types'

interface ProfileDTO {
  id: string
  name: string
  /** Only someone who can edit profiles may give it. */
  holdsAdmin?: boolean
  permissions?: PermissionSet
}

const route = useRoute()
const users = ref<UserPublic[]>([])
const profiles = ref<ProfileDTO[]>([])
const error = ref('')
const creating = ref(false)
// Users and access changes people; Profiles gives out the profiles that hold
// admin permission types, and may change those who have one.
const locked = (user: UserPublic) => !!user.holdsAdmin && !can('profiles')
const canGive = (p: ProfileDTO) => can('profiles') || !p.holdsAdmin
const draft = ref({ email: '', name: '', password: '', profileId: '' })

async function load() {
  users.value = await api.get<UserPublic[]>('/admin/users')
  profiles.value = await api.get<ProfileDTO[]>('/admin/profiles')
}

async function create() {
  error.value = ''
  try {
    await api.post('/admin/users', {
      email: draft.value.email,
      name: draft.value.name,
      password: draft.value.password,
      profileId: draft.value.profileId || null,
    })
    creating.value = false
    draft.value = { email: '', name: '', password: '', profileId: '' }
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function update(user: UserPublic, patch: Record<string, unknown>) {
  error.value = ''
  try {
    await api.patch(`/admin/users/${user.id}`, patch)
    await load()
  } catch (e) {
    error.value = (e as Error).message
    await load()
  }
}

/** The languages this person can be set to: everything on offer, plus whatever
 *  they are already reading, so a language an administrator has withdrawn is
 *  visible enough to be changed back rather than left silently in the row. */
function languageOptions(user: UserPublic) {
  const own = user.language && !offered.languages.some((one) => one.code === user.language)
    ? [{ code: user.language, label: user.language, enabled: false }]
    : []
  return [...offered.languages, ...own]
}

/** For a lost phone: their two-step sign-in is turned off and they are
 *  signed out. A profile that requires it has them set it up again. */
async function resetMfa(user: UserPublic) {
  if (!confirm(`Turn off two-step sign-in for ${user.email}? They will be signed out.`)) return
  error.value = ''
  try {
    await api.post(`/admin/users/${user.id}/reset-mfa`)
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function resetPassword(user: UserPublic) {
  const password = prompt(`New password for ${user.email} (min 10 characters)`)
  if (password) await update(user, { password })
}

// The Setup overview's New user button opens the form straight away.
onMounted(() => {
  creating.value = !!route.query.new
  load()
})
</script>

<template>
  <div class="page-header">
    <h1>Users</h1>
    <button v-if="can('users')" class="btn btn-primary" @click="creating = !creating">New User</button>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="creating && can('users')" class="card"><div class="card-body">
    <div class="grid cols-3">
      <div class="field"><label for="user-email">Email</label><input id="user-email" class="form-control" v-model="draft.email" type="email" /></div>
      <div class="field"><label for="user-name">Name</label><input id="user-name" class="form-control" v-model="draft.name" /></div>
      <div class="field"><label for="user-password">Password</label><input id="user-password" class="form-control" v-model="draft.password" type="password" /></div>
      <div class="field">
        <label for="user-profile">Profile</label>
        <select id="user-profile" class="form-select" v-model="draft.profileId">
          <option value="">None</option>
          <option v-for="profile in profiles.filter(canGive)" :key="profile.id" :value="profile.id">{{ profile.name }}</option>
        </select>
      </div>
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" @click="create">Create user</button>
      <button class="btn btn-outline-secondary" @click="creating = false">Cancel</button>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr>
            <th>Name</th>
            <th>Email</th>
            <th>
              Profile
              <HelpTip
                text="The bundle of permissions this person carries. **Admin** makes them an administrator: they skip every permission and see all of Setup, so keep it rare. A profile can also open just parts of Setup, with admin permission types. New objects are not added to existing profiles automatically — grant access after creating one. [Permissions](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/permissions.md)"
                label="Help for Profile"
              />
            </th>
            <th>
              Language
              <HelpTip
                text="Which language this person reads the app in. Blank means their browser decides. Only the languages on the Languages screen can be chosen, and one still being written keeps its missing words in English."
                label="Help for Language"
              />
            </th>
            <th>
              Active
              <HelpTip
                text="Unticking signs the person out immediately and blocks future sign-ins, while keeping the records they own. Use it instead of deleting people who leave."
                label="Help for Active"
              />
            </th>
            <th>
              Two-step
              <HelpTip
                text="Whether the person types a code from an authenticator app after their password. **Reset** turns it off, for a lost phone; if their profile requires it, they set it up again when they next sign in."
                label="Help for two-step sign-in"
              />
            </th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users" :id="`user-${user.id}`" :key="user.id" :class="{ 'table-active': route.hash === `#user-${user.id}` }">
            <td>
              {{ user.name }}
              <span v-if="user.pronouns" class="muted">({{ user.pronouns }})</span>
              <div v-if="user.namePronunciation" class="muted small">Says it: {{ user.namePronunciation }}</div>
            </td>
            <td class="muted">{{ user.email }}</td>
            <td>
              <select
                class="form-select"
                :value="user.profileID ?? ''"
                :disabled="locked(user)" :aria-label="`Profile for ${user.name}`"
                @change="update(user, { profileId: ($event.target as HTMLSelectElement).value || null })"
              >
                <option value="">None</option>
                <option v-for="profile in profiles" :key="profile.id" :value="profile.id" :disabled="!canGive(profile)">{{ profile.name }}</option>
              </select>
            </td>
            <td>
              <select
                class="form-select"
                :aria-label="`Language for ${user.name}`"
                :disabled="locked(user) || !can('users')"
                :value="user.language ?? ''"
                @change="update(user, { language: ($event.target as HTMLSelectElement).value || '' })"
              >
                <option value="">Their browser decides</option>
                <option v-for="one in languageOptions(user)" :key="one.code" :value="one.code">{{ one.label }}</option>
              </select>
            </td>
            <td>
              <input class="form-check-input" type="checkbox" :disabled="locked(user) || !can('users')" :aria-label="`${user.name} is active`" :checked="user.isActive" @change="update(user, { isActive: ($event.target as HTMLInputElement).checked })" />
            </td>
            <td>
              <span
                class="badge rounded-pill"
                :class="user.mfaEnabled ? 'text-bg-success' : user.mfaRequired ? 'text-bg-warning' : 'bg-body-secondary text-body-secondary'"
              >{{ user.mfaEnabled ? 'On' : user.mfaRequired ? 'Not set up' : 'Off' }}</span>
            </td>
            <td class="right">
              <span v-if="locked(user)" class="muted small">Needs the Profiles type to change</span>
              <div v-else-if="can('users')" class="btn-row" style="justify-content: flex-end; flex-wrap: nowrap">
                <button v-if="user.mfaEnabled" class="btn btn-outline-secondary" @click="resetMfa(user)">Reset two-step</button>
                <button class="btn btn-outline-secondary" @click="resetPassword(user)">Reset password</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
</template>

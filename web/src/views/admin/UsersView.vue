<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { offered } from '../../i18n'
import { can } from '../../session'
import type { PermissionSet, UserPublic } from '../../types'
import { t } from '../../i18n'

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
  if (!confirm(t('users.turnOffTwoStep', { email: user.email }))) return
  error.value = ''
  try {
    await api.post(`/admin/users/${user.id}/reset-mfa`)
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

/** Turning someone off stops them signing in, so it asks first. Cancelled,
 *  the box is ticked again. Turning someone back on needs no question. */
async function setActive(user: UserPublic, box: HTMLInputElement) {
  if (!box.checked && !confirm(t('users.turnOffUser', { name: user.name || user.email }))) {
    box.checked = true
    return
  }
  await update(user, { isActive: box.checked })
}

async function resetPassword(user: UserPublic) {
  const password = prompt(t('users.newPasswordForMin', { email: user.email }))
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
    <h1>{{ t('nav.admin.users') }}</h1>
    <button v-if="can('users')" class="btn btn-primary" @click="creating = !creating">{{ t('users.newUser') }}</button>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="creating && can('users')" class="card"><div class="card-body">
    <div class="grid cols-3">
      <div class="field"><label for="user-email">{{ t('fieldType.email') }}</label><input id="user-email" class="form-control" v-model="draft.email" type="email" /></div>
      <div class="field"><label for="user-name">{{ t('common.personName') }}</label><input id="user-name" class="form-control" v-model="draft.name" /></div>
      <div class="field"><label for="user-password">{{ t('common.password') }}</label><input id="user-password" class="form-control" v-model="draft.password" type="password" /></div>
      <div class="field">
        <label for="user-profile">{{ t('common.profile') }}</label>
        <select id="user-profile" class="form-select" v-model="draft.profileId">
          <option value="">{{ t('common.none') }}</option>
          <option v-for="profile in profiles.filter(canGive)" :key="profile.id" :value="profile.id">{{ profile.name }}</option>
        </select>
      </div>
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" @click="create">{{ t('users.createUser') }}</button>
      <button class="btn btn-outline-secondary" @click="creating = false">{{ t('common.cancel') }}</button>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead>
          <tr>
            <th>{{ t('common.personName') }}</th>
            <th>{{ t('fieldType.email') }}</th>
            <th>
              {{ t('common.profile') }}
              <HelpTip
                :text="t('users.theBundleOfPermissions')"
                :label="t('users.helpForProfile')"
              />
            </th>
            <th>
              {{ t('common.language') }}
              <HelpTip
                :text="t('users.whichLanguageThisPerson')"
                :label="t('users.helpForLanguage')"
              />
            </th>
            <th>
              {{ t('common.active') }}
              <HelpTip
                :text="t('users.untickingSignsThePerson')"
                :label="t('common.helpForActive')"
              />
            </th>
            <th>
              {{ t('users.twoStep') }}
              <HelpTip
                :text="t('users.whetherThePersonTypes')"
                :label="t('users.helpForTwoStep')"
              />
            </th>
            <th>{{ t('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users" :id="`user-${user.id}`" :key="user.id" :class="{ 'table-active': route.hash === `#user-${user.id}` }">
            <td>
              {{ user.name }}
              <span v-if="user.pronouns" class="muted">({{ user.pronouns }})</span>
              <div v-if="user.namePronunciation" class="muted small">{{ t('users.saysIt', { namePronunciation: user.namePronunciation }) }}</div>
            </td>
            <td class="muted">{{ user.email }}</td>
            <td>
              <select
                class="form-select"
                :value="user.profileID ?? ''"
                :disabled="locked(user)" :aria-label="t('users.profileFor', { name: user.name })"
                @change="update(user, { profileId: ($event.target as HTMLSelectElement).value || null })"
              >
                <option value="">{{ t('common.none') }}</option>
                <option v-for="profile in profiles" :key="profile.id" :value="profile.id" :disabled="!canGive(profile)">{{ profile.name }}</option>
              </select>
            </td>
            <td>
              <select
                class="form-select"
                :aria-label="t('users.languageFor', { name: user.name })"
                :disabled="locked(user) || !can('users')"
                :value="user.language ?? ''"
                @change="update(user, { language: ($event.target as HTMLSelectElement).value || '' })"
              >
                <option value="">{{ t('common.theirBrowserDecides') }}</option>
                <option v-for="one in languageOptions(user)" :key="one.code" :value="one.code">{{ one.label }}</option>
              </select>
            </td>
            <td>
              <input class="form-check-input" type="checkbox" :disabled="locked(user) || !can('users')" :aria-label="t('common.isActive', { name: user.name })" :checked="user.isActive" @change="setActive(user, $event.target as HTMLInputElement)" />
            </td>
            <td>
              <span
                class="badge rounded-pill"
                :class="user.mfaEnabled ? 'text-bg-success' : user.mfaRequired ? 'text-bg-warning' : 'bg-body-secondary text-body-secondary'"
              >{{ user.mfaEnabled ? t('common.on') : user.mfaRequired ? t('users.notSetUp') : t('common.off') }}</span>
            </td>
            <td class="right">
              <span v-if="locked(user)" class="muted small">{{ t('users.needsTheProfilesType') }}</span>
              <div v-else-if="can('users')" class="btn-row" style="justify-content: flex-end; flex-wrap: nowrap">
                <button v-if="user.mfaEnabled" class="btn btn-outline-secondary" @click="resetMfa(user)">{{ t('users.resetTwoStep') }}</button>
                <button class="btn btn-outline-secondary" @click="resetPassword(user)">{{ t('users.resetPassword') }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
</template>

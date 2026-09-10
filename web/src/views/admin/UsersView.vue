<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import type { UserPublic } from '../../types'

interface ProfileDTO {
  id: string
  name: string
  userCount: number
}

const users = ref<UserPublic[]>([])
const profiles = ref<ProfileDTO[]>([])
const error = ref('')
const creating = ref(false)
const draft = ref({ email: '', name: '', password: '', isAdmin: false, profileId: '' })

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
      isAdmin: draft.value.isAdmin,
      profileId: draft.value.profileId || null,
    })
    creating.value = false
    draft.value = { email: '', name: '', password: '', isAdmin: false, profileId: '' }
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

async function resetPassword(user: UserPublic) {
  const password = prompt(`New password for ${user.email} (min 10 characters)`)
  if (password) await update(user, { password })
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <h1>Users</h1>
    <button class="primary" @click="creating = !creating">New User</button>
  </div>

  <div v-if="error" class="banner error">{{ error }}</div>

  <div v-if="creating" class="card">
    <div class="grid cols-3">
      <div class="field"><label>Email</label><input v-model="draft.email" type="email" /></div>
      <div class="field"><label>Name</label><input v-model="draft.name" /></div>
      <div class="field"><label>Password</label><input v-model="draft.password" type="password" /></div>
      <div class="field">
        <label>Profile</label>
        <select v-model="draft.profileId">
          <option value="">None</option>
          <option v-for="profile in profiles" :key="profile.id" :value="profile.id">{{ profile.name }}</option>
        </select>
      </div>
      <div class="field"><label>Administrator</label><input v-model="draft.isAdmin" type="checkbox" /></div>
    </div>
    <div class="btn-row">
      <button class="primary" @click="create">Create user</button>
      <button @click="creating = false">Cancel</button>
    </div>
  </div>

  <div class="card">
    <table>
      <thead>
        <tr><th>Name</th><th>Email</th><th>Profile</th><th>Admin</th><th>Active</th><th></th></tr>
      </thead>
      <tbody>
        <tr v-for="user in users" :key="user.id">
          <td>{{ user.name }}</td>
          <td class="muted">{{ user.email }}</td>
          <td>
            <select
              :value="user.profileID ?? ''"
              @change="update(user, { profileId: ($event.target as HTMLSelectElement).value || null })"
            >
              <option value="">None</option>
              <option v-for="profile in profiles" :key="profile.id" :value="profile.id">{{ profile.name }}</option>
            </select>
          </td>
          <td>
            <input type="checkbox" :checked="user.isAdmin" @change="update(user, { isAdmin: ($event.target as HTMLInputElement).checked })" />
          </td>
          <td>
            <input type="checkbox" :checked="user.isActive" @change="update(user, { isActive: ($event.target as HTMLInputElement).checked })" />
          </td>
          <td class="right"><button @click="resetPassword(user)">Reset password</button></td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

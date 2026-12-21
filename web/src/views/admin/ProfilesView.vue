<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import { session } from '../../session'
import HelpTip from '../../components/HelpTip.vue'
import { useUnsavedGuard } from '../../unsaved'
import type { FieldAccess, ObjectDetail, ObjectPermission, PermissionSet } from '../../types'

interface ProfileDTO {
  id: string
  name: string
  description?: string | null
  permissions: PermissionSet
  requireMfa: boolean
  /** 'admin' for the built-in Admin profile, which cannot be deleted. */
  builtin?: string
  userCount: number
}

const profiles = ref<ProfileDTO[]>([])
const selected = ref<ProfileDTO | null>(null)
const schemas = ref<Record<string, ObjectDetail>>({})
const error = ref('')
const notice = ref('')

const permissionKeys: (keyof ObjectPermission)[] = ['create', 'read', 'edit', 'delete', 'viewAll', 'modifyAll']

const route = useRoute()
// Ticked boxes are a draft until Save profile.
const { dirty, markSaved, confirmLeave } = useUnsavedGuard(() => selected.value)

async function load() {
  profiles.value = await api.get<ProfileDTO[]>('/admin/profiles')
  await openFromLink()
}

/** A link with ?profile=<id>, such as from the search box, opens that profile. */
async function openFromLink() {
  const wanted = route.query.profile
  const profile = profiles.value.find((p) => p.id === wanted)
  if (!profile || selected.value?.id === profile.id) return
  await select(profile)
  await nextTick()
  document.getElementById('profile-editor')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
watch(() => route.query.profile, openFromLink)

async function select(profile: ProfileDTO) {
  // Opening another profile replaces the one on screen, changes and all.
  if (selected.value && selected.value.id !== profile.id && dirty.value && !confirmLeave()) return
  notice.value = ''
  // Fill in every object before rendering: a profile stores only the objects
  // it was given, and the checkboxes bind straight to this map.
  const draft: ProfileDTO = JSON.parse(JSON.stringify(profile))
  for (const object of session.objects) {
    if (!draft.permissions.objects[object.apiName]) {
      draft.permissions.objects[object.apiName] = {
        create: false, read: false, edit: false, delete: false, viewAll: false, modifyAll: false,
      }
    }
    if (!schemas.value[object.apiName]) {
      schemas.value[object.apiName] = await api.get<ObjectDetail>(`/metadata/objects/${object.apiName}`)
    }
  }
  selected.value = draft
  markSaved()
}

function fieldAccess(objectApiName: string, fieldApiName: string): FieldAccess {
  return selected.value!.permissions.fields[`${objectApiName}.${fieldApiName}`] ?? 'edit'
}

function setFieldAccess(objectApiName: string, fieldApiName: string, access: FieldAccess) {
  selected.value!.permissions.fields[`${objectApiName}.${fieldApiName}`] = access
}

async function save() {
  error.value = ''
  notice.value = ''
  try {
    await api.put(`/admin/profiles/${selected.value!.id}`, {
      name: selected.value!.name,
      description: selected.value!.description,
      permissions: selected.value!.permissions,
      requireMfa: selected.value!.requireMfa,
    })
    notice.value = 'Profile saved.'
    markSaved()
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function create() {
  const name = prompt('Profile name')
  if (!name) return
  await api.post('/admin/profiles', { name, description: '', permissions: { objects: {}, fields: {} } })
  await load()
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <h1>Profiles</h1>
    <button class="btn btn-primary" @click="create">New Profile</button>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-primary">{{ notice }}</div>

  <div class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead><tr><th>Name</th><th>Description</th><th>Users</th><th>Two-step sign-in</th><th>Actions</th></tr></thead>
        <tbody>
          <tr v-for="profile in profiles" :key="profile.id">
            <td>
              {{ profile.name }}
              <span v-if="profile.builtin" class="badge rounded-pill bg-body-secondary text-body-secondary">Built in</span>
            </td>
            <td class="muted">{{ profile.description }}</td>
            <td>{{ profile.userCount }}</td>
            <td>{{ profile.requireMfa ? 'Required' : 'Optional' }}</td>
            <td class="right"><button class="btn btn-outline-secondary" @click="select(profile)">{{ profile.builtin ? 'Edit' : 'Edit permissions' }}</button></td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>

  <template v-if="selected">
    <div id="profile-editor" class="page-header">
      <h1>{{ selected.name }}</h1>
      <button class="btn btn-primary" @click="save">Save profile</button>
    </div>

    <div class="card"><div class="card-body">
      <div class="section-title">Sign-in</div>
      <label class="require-mfa">
        <input
          v-model="selected.requireMfa" class="form-check-input" type="checkbox"
          :disabled="!session.mfa?.available && !selected.requireMfa"
        />
        Require two-step sign-in
      </label>
      <p class="muted">
        People on this profile type a code from an authenticator app after their password. Anyone who has not set
        it up is signed out when you save, and sets it up when they next sign in.
      </p>
      <p v-if="!session.mfa?.available" class="muted">
        Not available until the server's encryption key (ENCRYPTION_KEY) is set.
      </p>
    </div></div>

    <div v-if="selected.builtin === 'admin'" class="card"><div class="card-body">
      <div class="section-title">Permissions</div>
      <p class="muted">
        People on the Admin profile are administrators: they can see and change everything, and they see Setup.
        There are no permissions to set. This profile is built in, so it can't be renamed or deleted.
      </p>
    </div></div>

    <div v-if="selected.builtin !== 'admin'" class="card"><div class="card-body">
      <div class="section-title">Payments</div>
      <label class="require-mfa">
        <input v-model="selected.permissions.refundPayments" class="form-check-input" type="checkbox" />
        Refund payments
      </label>
      <p class="muted">
        People on this profile can give back a payment in full from a form entry they can see. Administrators always can.
      </p>
    </div></div>

    <div v-for="object in selected.builtin === 'admin' ? [] : session.objects" :key="object.apiName" class="card"><div class="card-body">
      <div class="section-title">
        {{ object.labelPlural }}
        <HelpTip
          text="**create/read/edit/delete** are the basics. **viewAll** shows every record regardless of owner or sharing model; **modifyAll** also allows editing and deleting them. Grant those two sparingly. [Permissions](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/permissions.md)"
          label="Help for object permissions"
        />
      </div>
      <div class="toolbar">
        <label v-for="key in permissionKeys" :key="key" style="margin: 0; display: flex; gap: 5px; color: var(--text)">
          <input class="form-check-input" v-model="selected.permissions.objects[object.apiName][key]" type="checkbox" />
          {{ key }}
        </label>
      </div>
      <div class="table-wrap">
        <table v-if="schemas[object.apiName]" class="table table-hover align-middle">
          <thead>
            <tr>
              <th>Field</th>
              <th style="width: 200px">
                Access
                <HelpTip
                  text="**Hidden** strips the field from every response, so it cannot be seen in a report, an export, or through the API. **Read only** shows it but blocks writes. Unset fields default to Edit."
                  label="Help for field access"
                  align="right"
                />
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="field in schemas[object.apiName].schema.fields" :key="field.apiName">
              <td>{{ field.label }} <span class="muted">({{ field.apiName }})</span></td>
              <td>
                <select
                  class="form-select"
                  :value="fieldAccess(object.apiName, field.apiName)"
                  @change="setFieldAccess(object.apiName, field.apiName, ($event.target as HTMLSelectElement).value as FieldAccess)"
                >
                  <option value="edit">Edit</option>
                  <option value="read">Read only</option>
                  <option value="hidden">Hidden</option>
                </select>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div></div>
  </template>
</template>

<style scoped>
.require-mfa { display: flex; gap: 8px; align-items: center; color: var(--text); margin-bottom: 6px; }
</style>

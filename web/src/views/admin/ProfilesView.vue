<script setup lang="ts">
import { copyOf } from '../../copies'
import { attempt } from '../../attempt'
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import { refreshMe, session } from '../../session'
import HelpTip from '../../components/HelpTip.vue'
import { useUnsavedGuard } from '../../unsaved'
import { ADMIN_TYPES, riskLabel, type AdminType } from '../../adminTypes'
import { useSetupObjects } from '../../setupObjects'
import type { FieldAccess, ObjectPermission, ObjectSchema, PermissionSet } from '../../types'
import { t } from '../../i18n'
import SaveBar from '../../components/SaveBar.vue'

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
const schemas = ref<Record<string, ObjectSchema>>({})
// Every object, not only those this person's own profile reads.
const { objects, loaded: objectsLoaded } = useSetupObjects()
const error = ref('')
const notice = ref('')

const permissionKeys: (keyof ObjectPermission)[] = ['create', 'read', 'edit', 'delete', 'viewAll', 'modifyAll']
const permissionWords: Record<keyof ObjectPermission, string> = {
  create: 'common.create', read: 'common.read', edit: 'common.edit', delete: 'common.delete',
  viewAll: 'profiles.permission.viewAll', modifyAll: 'profiles.permission.modifyAll',
}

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
  const draft: ProfileDTO = copyOf(profile)
  await objectsLoaded
  for (const object of objects.value) {
    if (!draft.permissions.objects[object.apiName]) {
      draft.permissions.objects[object.apiName] = {
        create: false, read: false, edit: false, delete: false, viewAll: false, modifyAll: false,
      }
    }
    if (!schemas.value[object.apiName]) {
      schemas.value[object.apiName] = await api.get<ObjectSchema>(`/admin/objects/${object.apiName}`)
    }
  }
  draft.permissions.adminTypes ??= []
  selected.value = draft
  markSaved()
}

const isAdminProfile = computed(() => selected.value?.builtin === 'admin')
// One switch covers everyone who holds a type: the Admin profile's.
const adminRequiresMfa = computed(() => !!profiles.value.find((p) => p.builtin === 'admin')?.requireMfa)
const followsAdmin = computed(() => !isAdminProfile.value && !!selected.value?.permissions.adminTypes?.length)
const typesHeld = (p: ProfileDTO) => {
  const held = p.permissions.adminTypes ?? []
  return held.length === ADMIN_TYPES.length ? t('profiles.all') : ADMIN_TYPES.filter((t) => held.includes(t.id)).map((t) => t.label).join(', ') || '—'
}

function setType(id: AdminType, on: boolean) {
  const held = selected.value!.permissions.adminTypes ?? []
  selected.value!.permissions.adminTypes = on ? [...held, id] : held.filter((t) => t !== id)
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
  await attempt(error, async () => {
    await api.put(`/admin/profiles/${selected.value!.id}`, {
      name: selected.value!.name,
      description: selected.value!.description,
      permissions: selected.value!.permissions,
      requireMfa: selected.value!.requireMfa,
    })
    notice.value = t('profiles.profileSaved')
    markSaved()
    await load()
    const saved = profiles.value.find((p) => p.id === selected.value?.id)
    if (saved) {
      selected.value!.requireMfa = saved.requireMfa
      markSaved()
    }
    // Their own profile may be the one that changed.
    await refreshMe()
  })
}

async function create() {
  const name = prompt(t('profiles.profileName'))
  if (!name) return
  await api.post('/admin/profiles', { name, description: '', permissions: { objects: {}, fields: {} } })
  await load()
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <h1>{{ t('nav.admin.profiles') }}</h1>
    <button class="btn btn-primary" @click="create">{{ t('profiles.newProfile') }}</button>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-primary">{{ notice }}</div>

  <div class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle">
        <thead><tr><th>{{ t('common.name') }}</th><th>{{ t('common.description') }}</th><th>{{ t('nav.section.setup') }}</th><th>{{ t('nav.admin.users') }}</th><th>{{ t('common.twoStepSignIn') }}</th><th>{{ t('common.actions') }}</th></tr></thead>
        <tbody>
          <tr v-for="profile in profiles" :key="profile.id">
            <td>
              {{ profile.name }}
              <span v-if="profile.builtin" class="badge rounded-pill bg-body-secondary text-body-secondary">{{ t('profiles.builtIn') }}</span>
            </td>
            <td class="muted">{{ profile.description }}</td>
            <td class="muted">{{ typesHeld(profile) }}</td>
            <td>{{ profile.userCount }}</td>
            <td>{{ profile.requireMfa ? t('common.required') : t('profiles.optional') }}</td>
            <td class="right"><button class="btn btn-outline-secondary" @click="select(profile)">{{ profile.builtin ? t('common.edit') : t('profiles.editPermissions') }}</button></td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>

  <template v-if="selected">
    <div id="profile-editor" class="page-header">
      <h1>{{ selected.name }}</h1>
      <button class="btn btn-primary" @click="save">{{ t('profiles.saveProfile') }}</button>
    </div>

    <div class="card"><div class="card-body">
      <label class="section-title" for="profile-description">{{ t('common.description') }}</label>
      <textarea id="profile-description" v-model="selected.description" class="form-control" rows="2" />
      <p class="muted small mt-1 mb-0">{{ t('profiles.descriptionShows') }}</p>
    </div></div>

    <div class="card"><div class="card-body">
      <div class="section-title">{{ t('profiles.signIn') }}</div>
      <label class="require-mfa">
        <input v-if="followsAdmin" class="form-check-input" type="checkbox" :checked="adminRequiresMfa" disabled />
        <input
          v-else v-model="selected.requireMfa" class="form-check-input" type="checkbox"
          :disabled="!session.mfa?.available && !selected.requireMfa"
        />
        {{ t('profiles.requireTwoStepSign') }}
      </label>
      <p class="muted">
        {{ t('profiles.peopleOnThisProfile') }}
      </p>
      <p v-if="followsAdmin" class="muted">
        {{ t('profiles.thisProfileHoldsAdmin') }}
      </p>
      <p v-else-if="isAdminProfile" class="muted">
        {{ t('profiles.thisAlsoCoversEvery') }}
      </p>
      <p v-if="!session.mfa?.available" class="muted">
        {{ t('profiles.notAvailableUntilThe') }}
      </p>
    </div></div>

    <div v-if="selected.builtin === 'admin'" class="card"><div class="card-body">
      <div class="section-title">{{ t('profiles.permissions') }}</div>
      <p class="muted">
        {{ t('profiles.peopleOnTheAdmin') }}
      </p>
    </div></div>

    <div v-if="!isAdminProfile" class="card"><div class="card-body">
      <div class="section-title">
        {{ t('profiles.adminPermissionTypes') }}
        <HelpTip
          :text="t('profiles.eachOneOpensPart')"
          :label="t('profiles.helpForAdminPermission')"
        />
      </div>
      <label v-for="one in ADMIN_TYPES" :key="one.id" class="admin-type">
        <input
          class="form-check-input" type="checkbox" :checked="selected.permissions.adminTypes?.includes(one.id)"
          @change="setType(one.id, ($event.target as HTMLInputElement).checked)"
        />
        <span>
          {{ one.label }}
          <span class="badge rounded-pill" :class="one.risk === 'Full admin' ? 'text-bg-danger' : one.risk === 'High' ? 'text-bg-warning' : 'bg-body-secondary text-body-secondary'">{{ riskLabel(one.risk) }}</span>
          <span class="muted small d-block">{{ one.lets }}</span>
        </span>
      </label>
    </div></div>

    <div v-if="!isAdminProfile" class="card"><div class="card-body">
      <div class="section-title">{{ t('profiles.payments') }}</div>
      <label class="require-mfa">
        <input v-model="selected.permissions.refundPayments" class="form-check-input" type="checkbox" />
        {{ t('profiles.refundPayments') }}
      </label>
      <p class="muted">
        {{ t('profiles.peopleOnThisProfileCan') }}
      </p>
    </div></div>

    <div v-for="object in selected.builtin === 'admin' ? [] : objects" :key="object.apiName" class="card"><div class="card-body">
      <div class="section-title">
        {{ object.labelPlural }}
        <HelpTip
          :text="t('profiles.createReadEditDelete')"
          :label="t('profiles.helpForObjectPermissions')"
        />
      </div>
      <div class="toolbar">
        <label v-for="key in permissionKeys" :key="key" style="margin: 0; display: flex; gap: 5px; color: var(--text)">
          <input class="form-check-input" v-model="selected.permissions.objects[object.apiName][key]" type="checkbox" />
          {{ t(permissionWords[key]) }}
        </label>
      </div>
      <div class="table-wrap">
        <table v-if="schemas[object.apiName]" class="table table-hover align-middle">
          <thead>
            <tr>
              <th>{{ t('common.field') }}</th>
              <th style="width: 200px">
                {{ t('common.access') }}
                <HelpTip
                  :text="t('profiles.hiddenStripsTheField')"
                  :label="t('profiles.helpForFieldAccess')"
                  align="right"
                />
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="field in schemas[object.apiName].fields" :key="field.apiName">
              <td>{{ field.label }} <span class="muted">({{ field.apiName }})</span></td>
              <td>
                <select
                  class="form-select"
                  :value="fieldAccess(object.apiName, field.apiName)"
                  @change="setFieldAccess(object.apiName, field.apiName, ($event.target as HTMLSelectElement).value as FieldAccess)"
                >
                  <option value="edit">{{ t('common.edit') }}</option>
                  <option value="read">{{ t('common.readOnly') }}</option>
                  <option value="hidden">{{ t('common.hidden') }}</option>
                </select>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div></div>
    <SaveBar :label="t('profiles.saveProfile')" :done="notice" @save="save" />
  </template>
</template>

<style scoped>
.admin-type { display: flex; gap: 8px; align-items: flex-start; color: var(--text); margin-bottom: 10px; }
.admin-type .form-check-input { flex-shrink: 0; }
.require-mfa { display: flex; gap: 8px; align-items: center; color: var(--text); margin-bottom: 6px; }
</style>

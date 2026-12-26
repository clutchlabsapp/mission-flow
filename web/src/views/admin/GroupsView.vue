<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { useUnsavedGuard } from '../../unsaved'
import type { UserGroup, UserPublic } from '../../types'
import { t } from '../../i18n'
import SaveBar from '../../components/SaveBar.vue'

const groups = ref<UserGroup[]>([])
const users = ref<UserPublic[]>([])
const selected = ref<UserGroup | null>(null)
const search = ref('')
const error = ref('')
const notice = ref('')

const route = useRoute()
const { dirty, markSaved, confirmLeave } = useUnsavedGuard(() => selected.value)

const userNames = computed(() => new Map(users.value.map((u) => [u.id, u.name])))
const groupNames = computed(() => new Map(groups.value.map((g) => [g.id, g.name])))

/** People matching the search, the group's own first. */
const shownUsers = computed(() => {
  const term = search.value.trim().toLowerCase()
  const inGroup = new Set(selected.value?.users ?? [])
  return users.value
    .filter((u) => !term || u.name.toLowerCase().includes(term) || u.email.toLowerCase().includes(term))
    .sort((a, b) => Number(inGroup.has(b.id)) - Number(inGroup.has(a.id)) || a.name.localeCompare(b.name))
})

/**
 * Groups that can go inside the one open: not itself, and not one that
 * already holds it, however deep, which would make a loop.
 */
const insideable = computed(() => {
  const open = selected.value
  if (!open) return []
  const holders = new Set<string>()
  if (open.id) {
    const queue = [open.id]
    while (queue.length) {
      const id = queue.shift()!
      for (const g of groups.value) {
        if (g.groups.includes(id) && !holders.has(g.id)) {
          holders.add(g.id)
          queue.push(g.id)
        }
      }
    }
  }
  return groups.value.filter((g) => g.id !== open.id && !holders.has(g.id))
})

function members(group: UserGroup): string {
  const parts = [...group.users.map((id) => userNames.value.get(id) ?? t('groups.unknownPerson'))]
  parts.push(...group.groups.map((id) => `${groupNames.value.get(id) ?? t('groups.unknownGroup')} (group)`))
  if (parts.length === 0) return t('common.nobodyYet')
  return parts.length > 4 ? t('groups.andMore', { names: parts.slice(0, 4).join(', '), count: parts.length - 4 }) : parts.join(', ')
}

async function load() {
  const [g, u] = await Promise.all([api.get<UserGroup[]>('/admin/groups'), api.get<UserPublic[]>('/admin/users')])
  groups.value = g
  users.value = u
  await openFromLink()
}

/** A link with ?group=<id>, such as from the search box, opens that group. */
async function openFromLink() {
  const group = groups.value.find((g) => g.id === route.query.group)
  if (group && selected.value?.id !== group.id) await open(group)
}
watch(() => route.query.group, openFromLink)

async function open(group: UserGroup) {
  if (selected.value && selected.value.id !== group.id && dirty.value && !confirmLeave()) return
  error.value = ''
  notice.value = ''
  search.value = ''
  selected.value = JSON.parse(JSON.stringify(group))
  markSaved()
  await nextTick()
  document.getElementById('group-editor')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function startNew() {
  open({ id: '', name: '', description: '', users: [], groups: [] })
}

function toggle(list: string[], id: string) {
  const at = list.indexOf(id)
  if (at >= 0) list.splice(at, 1)
  else list.push(id)
}

async function save() {
  const group = selected.value!
  error.value = ''
  notice.value = ''
  const body = { name: group.name, description: group.description || null, users: group.users, groups: group.groups }
  try {
    const saved = group.id
      ? await api.put<UserGroup>(`/admin/groups/${group.id}`, body)
      : await api.post<UserGroup>('/admin/groups', body)
    selected.value = saved
    markSaved()
    notice.value = t('groups.groupSaved')
    groups.value = await api.get<UserGroup[]>('/admin/groups')
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function remove() {
  const group = selected.value!
  if (!confirm(t('groups.deleteTheGroupPeople', { name: group.name }))) return
  error.value = ''
  try {
    await api.del(`/admin/groups/${group.id}`)
    selected.value = null
    markSaved()
    notice.value = t('groups.groupDeleted')
    groups.value = await api.get<UserGroup[]>('/admin/groups')
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <h1>
      {{ t('nav.admin.groups') }}
      <HelpTip
        :text="t('groups.aGroupIsA')"
        :label="t('groups.helpForUserGroups')"
      />
    </h1>
    <button class="btn btn-primary" @click="startNew">{{ t('common.newGroup') }}</button>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-primary">{{ notice }}</div>

  <div class="card"><div class="card-body">
    <p v-if="groups.length === 0" class="muted">{{ t('groups.noGroupsYet') }}</p>
    <div v-else class="table-wrap">
      <table class="table table-hover align-middle">
        <thead><tr><th>{{ t('common.name') }}</th><th>{{ t('groups.whosInIt') }}</th><th>{{ t('common.actions') }}</th></tr></thead>
        <tbody>
          <tr v-for="group in groups" :key="group.id">
            <td>
              {{ group.name }}
              <div v-if="group.description" class="muted">{{ group.description }}</div>
            </td>
            <td class="muted">{{ members(group) }}</td>
            <td class="right"><button class="btn btn-outline-secondary" @click="open(group)">{{ t('common.edit') }}</button></td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>

  <template v-if="selected">
    <div id="group-editor" class="page-header">
      <h1>{{ selected.id ? selected.name : t('common.newGroup') }}</h1>
      <div class="toolbar">
        <button v-if="selected.id" class="btn btn-outline-danger" @click="remove">{{ t('common.delete') }}</button>
        <button class="btn btn-primary" :disabled="!selected.name.trim()" @click="save">{{ t('groups.saveGroup') }}</button>
      </div>
    </div>

    <div class="card"><div class="card-body">
      <label for="group-name">{{ t('common.name') }}</label>
      <input id="group-name" v-model="selected.name" class="form-control" maxlength="100" />
      <label for="group-description">{{ t('common.description') }}</label>
      <input id="group-description" v-model="selected.description" class="form-control" />
    </div></div>

    <div class="card"><div class="card-body">
      <div class="section-title">{{ t('groups.people', { count: selected.users.length }) }}</div>
      <input v-model="search" class="form-control" type="search" :placeholder="t('groups.findAPerson')" :aria-label="t('groups.findAPerson')" />
      <div class="pick-list">
        <label v-for="user in shownUsers" :key="user.id" class="pick">
          <input
            class="form-check-input" type="checkbox"
            :checked="selected.users.includes(user.id)" @change="toggle(selected.users, user.id)"
          />
          {{ user.name }} <span class="muted">{{ user.email }}</span>
          <span v-if="!user.isActive" class="muted">{{ t('groups.deactivated') }}</span>
        </label>
      </div>
    </div></div>

    <div class="card"><div class="card-body">
      <div class="section-title">
        {{ t('groups.groupsInsideThisOne', { count: selected.groups.length }) }}
        <HelpTip
          :text="t('groups.everyoneInAGroup')"
          :label="t('groups.helpForGroupsInside')"
        />
      </div>
      <p v-if="!groups.some((g) => g.id !== selected!.id)" class="muted">{{ t('groups.noOtherGroupsYet') }}</p>
      <p v-else-if="insideable.length === 0" class="muted">{{ t('groups.noOtherGroupsCan') }}</p>
      <div v-else class="pick-list">
        <label v-for="group in insideable" :key="group.id" class="pick">
          <input
            class="form-check-input" type="checkbox"
            :checked="selected.groups.includes(group.id)" @change="toggle(selected.groups, group.id)"
          />
          {{ group.name }}
        </label>
      </div>
    </div></div>
    <SaveBar :label="t('groups.saveGroup')" :disabled="!selected.name.trim()" :done="notice" @save="save" />
  </template>
</template>

<style scoped>
.pick-list { display: flex; flex-direction: column; gap: 6px; max-height: 320px; overflow-y: auto; margin-top: 10px; }
.pick { display: flex; gap: 8px; align-items: center; color: var(--text); margin: 0; flex-wrap: wrap; }
</style>

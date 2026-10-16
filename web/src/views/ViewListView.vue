<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import HelpTip from '../components/HelpTip.vue'
import { session } from '../session'
import type { SavedView } from '../types'

const views = ref<SavedView[]>([])
const error = ref('')

async function load() {
  views.value = await api.get<SavedView[]>('/views')
}

/// Grouped by object, which is how people look for one.
const byObject = computed(() => {
  const groups = new Map<string, SavedView[]>()
  for (const view of views.value) {
    const list = groups.get(view.objectApiName) ?? []
    list.push(view)
    groups.set(view.objectApiName, list)
  }
  return [...groups.entries()].map(([apiName, list]) => ({
    apiName,
    label: session.objects.find((o) => o.apiName === apiName)?.labelPlural ?? apiName,
    views: list,
  }))
})

function describe(view: SavedView): string {
  const parts: string[] = []
  if (view.definition.summarizeBy.length) parts.push('summarized')
  if (view.definition.filters.length) parts.push(`${view.definition.filters.length} filter(s)`)
  parts.push(view.visibility === 'private' ? 'private' : view.visibility === 'shared' ? 'shared' : 'some profiles')
  return parts.join(' · ')
}

async function remove(view: SavedView) {
  if (!confirm(`Delete the view "${view.name}"?`)) return
  error.value = ''
  try {
    await api.del(`/views/${view.id}`)
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Views</h1>
      <div class="sub">
        Saved questions about one object
        <HelpTip
          text="A view is the list screen and the report in one: which records, which columns, and — when you summarize it — the groups and totals. Views can be private, shared with everyone, or shared with named profiles."
          label="Help for Views"
        />
      </div>
    </div>
    <router-link class="btn btn-primary" to="/views/new">New View</router-link>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-for="group in byObject" :key="group.apiName" class="card"><div class="card-body">
    <div class="section-title">{{ group.label }}</div>
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr><th>Name</th><th>What it is</th><th></th></tr>
        </thead>
        <tbody>
          <tr v-for="view in group.views" :key="view.id">
            <td>
              <router-link :to="`/views/${view.id}`">{{ view.name }}</router-link>
              <span v-if="view.isDefault" class="badge rounded-pill bg-body-secondary text-body-secondary" style="margin-left: 6px">default</span>
              <div v-if="view.description" class="muted">{{ view.description }}</div>
            </td>
            <td data-label="What it is" class="muted">{{ describe(view) }}</td>
            <td class="right">
              <div class="btn-row" style="justify-content: flex-end">
                <router-link v-if="view.canEdit" class="btn btn-outline-secondary" :to="`/views/${view.id}/edit`">Edit</router-link>
                <button v-if="view.canEdit" class="btn btn-outline-danger" @click="remove(view)">Delete</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>

  <div v-if="!views.length" class="empty">No views yet.</div>
</template>

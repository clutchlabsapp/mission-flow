<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'
import HelpTip from '../components/HelpTip.vue'
import type { Dashboard } from '../types'

const dashboards = ref<Dashboard[]>([])
const error = ref('')

async function load() {
  dashboards.value = await api.get<Dashboard[]>('/dashboards')
}

async function remove(dashboard: Dashboard) {
  if (!confirm(`Delete the dashboard "${dashboard.name}"?`)) return
  error.value = ''
  try {
    await api.del(`/dashboards/${dashboard.id}`)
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
      <h1>Dashboards</h1>
      <div class="sub">
        Pages of figures, each one drawn from a view
        <HelpTip
          text="A dashboard tile names a view and draws one of its figures. The view is run as whoever is looking, so nobody sees a number built from records they cannot open."
          label="Help for dashboards"
        />
      </div>
    </div>
    <router-link class="btn btn-primary" to="/dashboards/new">New Dashboard</router-link>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="dashboards.length" class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr><th>Name</th><th>Tiles</th><th>Shared with</th><th>Actions</th></tr>
        </thead>
        <tbody>
          <tr v-for="dashboard in dashboards" :key="dashboard.id">
            <td>
              <router-link :to="`/dashboards/${dashboard.id}`">{{ dashboard.name }}</router-link>
              <div v-if="dashboard.description" class="muted">{{ dashboard.description }}</div>
            </td>
            <td data-label="Tiles">{{ dashboard.tiles.length }}</td>
            <td data-label="Shared with" class="muted">
              {{ dashboard.visibility === 'private' ? 'Only me'
                : dashboard.visibility === 'shared' ? 'Everyone' : 'Chosen profiles' }}
            </td>
            <td class="right">
              <div class="btn-row" style="justify-content: flex-end">
                <router-link v-if="dashboard.canEdit" class="btn btn-outline-secondary" :to="`/dashboards/${dashboard.id}/edit`">Edit</router-link>
                <button v-if="dashboard.canEdit" class="btn btn-outline-danger" @click="remove(dashboard)">Delete</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
  <div v-else class="empty">No dashboards yet.</div>
</template>

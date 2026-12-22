<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'
import HelpTip from '../components/HelpTip.vue'
import type { Dashboard } from '../types'
import { t } from '../i18n'

const dashboards = ref<Dashboard[]>([])
const error = ref('')

async function load() {
  dashboards.value = await api.get<Dashboard[]>('/dashboards')
}

async function remove(dashboard: Dashboard) {
  if (!confirm(t('dashboardList.deleteTheDashboard', { name: dashboard.name }))) return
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
      <h1>{{ t('dashboardList.dashboards') }}</h1>
      <div class="sub">
        {{ t('dashboardList.pagesOfFiguresEach') }}
        <HelpTip
          :text="t('dashboardList.aDashboardTileNames')"
          :label="t('dashboardList.helpForDashboards')"
        />
      </div>
    </div>
    <router-link class="btn btn-primary" to="/dashboards/new">{{ t('dashboardList.newDashboard') }}</router-link>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="dashboards.length" class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr><th>{{ t('dashboardList.name') }}</th><th>{{ t('dashboardList.tiles') }}</th><th>{{ t('dashboardList.sharedWith') }}</th><th>{{ t('dashboardList.actions') }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="dashboard in dashboards" :key="dashboard.id">
            <td>
              <router-link :to="`/dashboards/${dashboard.id}`">{{ dashboard.name }}</router-link>
              <div v-if="dashboard.description" class="muted">{{ dashboard.description }}</div>
            </td>
            <td :data-label="t('dashboardList.tiles')">{{ dashboard.tiles.length }}</td>
            <td :data-label="t('dashboardList.sharedWith')" class="muted">
              {{ dashboard.visibility === 'private' ? t('dashboardList.onlyMe')
                : dashboard.visibility === 'shared' ? t('dashboardList.everyone') : t('dashboardList.chosenProfiles') }}
            </td>
            <td class="right">
              <div class="btn-row" style="justify-content: flex-end">
                <router-link v-if="dashboard.canEdit" class="btn btn-outline-secondary" :to="`/dashboards/${dashboard.id}/edit`">{{ t('dashboardList.edit') }}</router-link>
                <button v-if="dashboard.canEdit" class="btn btn-outline-danger" @click="remove(dashboard)">{{ t('dashboardList.delete') }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
  <div v-else class="empty">{{ t('dashboardList.noDashboardsYet') }}</div>
</template>

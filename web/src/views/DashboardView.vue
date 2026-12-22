<script setup lang="ts">
import { ref } from 'vue'
import { useRoute } from 'vue-router'
import DashboardTiles from '../components/DashboardTiles.vue'
import type { Dashboard } from '../types'
import { t } from '../i18n'

const route = useRoute()
const dashboard = ref<Dashboard | null>(null)
const tiles = ref<InstanceType<typeof DashboardTiles> | null>(null)
</script>

<template>
  <div v-if="dashboard" class="page-header">
    <div>
      <h1>{{ dashboard.name }}</h1>
      <div v-if="dashboard.description" class="sub">{{ dashboard.description }}</div>
    </div>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" :disabled="tiles?.busy" @click="tiles?.load()">{{ tiles?.busy ? t('dashboard.refreshing') : t('dashboard.refresh') }}</button>
      <router-link v-if="dashboard.canEdit" class="btn btn-outline-secondary" :to="`/dashboards/${dashboard.id}/edit`">{{ t('dashboard.edit') }}</router-link>
    </div>
  </div>
  <DashboardTiles ref="tiles" :id="String(route.params.id)" @loaded="dashboard = $event" />
</template>

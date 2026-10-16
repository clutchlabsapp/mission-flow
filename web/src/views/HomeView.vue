<script setup lang="ts">
import { session } from '../session'
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Welcome, {{ session.user?.name }}</h1>
      <div class="sub">Pick an object to get started.</div>
    </div>
  </div>
  <div class="grid cols-3">
    <router-link v-for="o in session.objects.filter((o) => o.showInNavigation)" :key="o.apiName" class="card card-body" :to="`/o/${o.apiName}`">
      <strong>{{ o.labelPlural }}</strong>
      <div class="muted" style="margin-top: 6px">
        {{ o.permission.create ? 'Create, view' : 'View' }}
        {{ o.permission.edit ? 'and edit' : '' }}
      </div>
    </router-link>
  </div>
</template>

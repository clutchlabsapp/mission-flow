<script setup lang="ts">
// The home page: the one an administrator gave the person's profile, or the
// default. Without one, the objects the person can open.
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import HomeBlockCard from '../components/HomeBlockCard.vue'
import { layoutColumns } from '../home'
import { can, session } from '../session'
import type { HomeOut } from '../types'
import T from '../components/T.vue'
import { t } from '../i18n'

const route = useRoute()
const home = ref<HomeOut | null>(null)
const loaded = ref(false)
const error = ref('')
/** An administrator looking at a page before giving it to anyone. */
const preview = computed(() => (typeof route.query.page === 'string' ? route.query.page : ''))

async function load() {
  error.value = ''
  loaded.value = false
  try {
    home.value = (await api.get<HomeOut | undefined>(preview.value ? `/home?page=${encodeURIComponent(preview.value)}` : '/home')) ?? null
  } catch (e) {
    error.value = (e as Error).message
    home.value = null
  } finally {
    loaded.value = true
  }
}
const empty = computed(() => !!home.value && home.value.regions.every((r) => !r.length))
const objects = computed(() => session.objects.filter((o) => o.showInNavigation))

watch(preview, load, { immediate: true })
</script>

<template>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <template v-if="home">
    <div v-if="preview" class="alert alert-info">
      <T k="home.aPreviewOfThis"><template #link><router-link :to="`/admin/home-pages/${home.id}`">{{ t('home.backToEditing') }}</router-link></template></T>
    </div>
    <div class="page-header">
      <h1>{{ home.name }}</h1>
      <router-link v-if="can('look') && !preview" class="btn btn-outline-secondary" :to="`/admin/home-pages/${home.id}`">
        {{ t('home.editPage') }}
      </router-link>
    </div>
    <div v-if="empty" class="empty">{{ t('home.nothingHereForYou') }}</div>
    <div v-else class="home-grid" :style="{ gridTemplateColumns: layoutColumns(home.layout) }">
      <div v-for="(region, i) in home.regions" :key="i" class="home-region">
        <HomeBlockCard v-for="(block, j) in region" :key="`${i}-${j}-${block.type}-${block.ref}`" :block="block" />
      </div>
    </div>
  </template>

  <template v-else-if="loaded && !error">
    <div class="page-header">
      <h1>{{ t('home.welcome', { name: session.user?.name ?? '' }) }}</h1>
      <router-link v-if="can('look')" class="btn btn-outline-secondary" to="/admin/home-pages">{{ t('home.setUpHomePages') }}</router-link>
    </div>
    <div class="grid cols-3">
      <router-link v-for="o in objects" :key="o.apiName" class="card card-body" :to="`/o/${o.apiName}`">
        <strong>{{ o.labelPlural }}</strong>
        <div class="muted" style="margin-top: 6px">
          {{ o.permission.create ? t('home.createView') : t('common.view') }}
          {{ o.permission.edit ? t('home.andEdit') : '' }}
        </div>
      </router-link>
    </div>
  </template>
</template>

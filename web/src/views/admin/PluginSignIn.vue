<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import { can } from '../../session'
import { t } from '../../i18n'

// How people sign in to MissionFlow through a plugin: the address to give
// the provider, and whether someone new gets an account.
interface Settings { label: string; returnUrl: string; ready: boolean; createUsers: boolean; profileId: string; desktop: boolean }

const props = defineProps<{ pluginId: string }>()

const settings = ref<Settings | null>(null)
const profiles = ref<{ id: string; name: string }[]>([])
const error = ref('')
const notice = ref('')
const busy = ref(false)

const path = `/admin/plugins/${props.pluginId}/sign-in`
const mayChange = can('plugins') && can('users')

async function step(work: () => Promise<void>) {
  error.value = notice.value = ''
  busy.value = true
  try {
    await work()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

const save = () => step(async () => {
  const { createUsers, profileId } = settings.value!
  settings.value = await api.put<Settings>(path, { createUsers, profileId })
  notice.value = t('pluginSignIn.saved', { label: settings.value.label })
})

async function copy() {
  try {
    await navigator.clipboard.writeText(settings.value!.returnUrl)
    notice.value = t('pluginSignIn.copied')
  } catch {
    error.value = t('pluginConnections.couldNotCopySelect')
  }
}

onMounted(() => step(async () => {
  [settings.value, profiles.value] = await Promise.all([api.get<Settings>(path), api.get<{ id: string; name: string }[]>('/admin/profiles')])
}))
</script>

<template>
  <div class="sign-in">
    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <div v-if="notice" class="alert alert-success">{{ notice }}</div>
    <template v-if="settings">
      <div class="section-title">{{ t('pluginSignIn.title', { label: settings.label }) }}</div>
      <div v-if="settings.desktop" class="alert alert-secondary">{{ t('pluginSignIn.desktop', { label: settings.label }) }}</div>
      <template v-else>
        <div class="field">
          <label for="sign-in-return">{{ t('pluginSignIn.returnAddress', { label: settings.label }) }}</label>
          <div class="input-group">
            <input id="sign-in-return" class="form-control" readonly :value="settings.returnUrl" />
            <button class="btn btn-outline-secondary" @click="copy">{{ t('common.copy') }}</button>
          </div>
        </div>
        <div class="field">
          <label class="form-check">
            <input v-model="settings.createUsers" class="form-check-input" type="checkbox" :disabled="!mayChange || !settings.ready" />
            {{ t('pluginSignIn.createUsers') }}
          </label>
          <div class="muted small">{{ t('pluginSignIn.createUsersWhy', { label: settings.label }) }}</div>
          <div v-if="can('plugins') && !mayChange" class="muted small">{{ t('pluginSignIn.needsUsers') }}</div>
        </div>
        <div v-if="settings.createUsers" class="field">
          <label for="sign-in-profile">{{ t('pluginSignIn.profile') }}</label>
          <select id="sign-in-profile" v-model="settings.profileId" class="form-select" :disabled="!mayChange">
            <option value="" disabled>{{ t('pluginSignIn.pickProfile') }}</option>
            <option v-for="p in profiles" :key="p.id" :value="p.id">{{ p.name }}</option>
          </select>
        </div>
        <div v-if="mayChange && settings.ready" class="btn-row">
          <button class="btn btn-primary" :disabled="busy || (settings.createUsers && !settings.profileId)" @click="save">{{ t('common.save') }}</button>
        </div>
      </template>
    </template>
  </div>
</template>

<style scoped>
.sign-in { max-width: 640px; }
</style>

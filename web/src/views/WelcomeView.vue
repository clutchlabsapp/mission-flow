<script setup lang="ts">
/**
 * The desktop app's first screen, before anyone has an account. The person
 * who installed MissionFlow makes theirs, as its administrator, then saves a
 * copy of the encryption key and chooses where daily backups go.
 */
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { desktop } from '../desktop'
import { signedIn } from '../session'
import { branding } from '../theme'
import { t } from '../i18n'
import type { UserPublic } from '../types'

const router = useRouter()
const step = ref<'account' | 'safety'>(desktop.firstRun ? 'account' : 'safety')
const name = ref('')
const email = ref('')
const password = ref('')
const again = ref('')
const error = ref('')
const busy = ref(false)
const keySaved = ref('')
const folder = ref('')

async function createAccount() {
  error.value = ''
  if (password.value !== again.value) {
    error.value = t('common.passwordMismatch')
    return
  }
  busy.value = true
  try {
    const user = await api.post<UserPublic>('/desktop/first-run', {
      name: name.value, email: email.value, password: password.value,
    })
    desktop.firstRun = false
    await signedIn(user)
    step.value = 'safety'
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

async function saveKey() {
  error.value = ''
  try {
    const { saved } = await api.post<{ saved: string }>('/desktop/key')
    if (saved) keySaved.value = saved
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function chooseFolder() {
  error.value = ''
  busy.value = true
  try {
    const status = await api.post<{ folder: string }>('/desktop/backups/folder')
    folder.value = status.folder
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="login wide">
    <h1>{{ t('welcome.title', { app: branding.appName }) }}</h1>

    <form v-if="step === 'account'" class="card card-body" @submit.prevent="createAccount">
      <p class="muted">
        {{ t('welcome.firstRun') }}
      </p>
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
      <div class="field">
        <label for="welcome-name">{{ t('welcome.name') }}</label>
        <input id="welcome-name" v-model="name" class="form-control" autocomplete="name" required autofocus />
      </div>
      <div class="field">
        <label for="welcome-email">{{ t('fieldType.email') }}</label>
        <input id="welcome-email" v-model="email" type="email" class="form-control" autocomplete="email" required />
      </div>
      <div class="field">
        <label for="welcome-password">{{ t('common.password') }}</label>
        <input
          id="welcome-password" v-model="password" type="password" class="form-control"
          autocomplete="new-password" required aria-describedby="welcome-password-help"
        />
        <div id="welcome-password-help" class="muted">{{ t('common.passwordWhy') }}</div>
      </div>
      <div class="field">
        <label for="welcome-again">{{ t('common.passwordAgain') }}</label>
        <input id="welcome-again" v-model="again" type="password" class="form-control" autocomplete="new-password" required />
      </div>
      <button class="btn btn-primary w-100" :disabled="busy">{{ busy ? t('welcome.busy') : t('welcome.create') }}</button>
    </form>

    <div v-else class="card card-body">
      <h2 class="h5">{{ t('welcome.safe') }}</h2>
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>

      <h3 class="h6 mt-2">1. {{ t('welcome.keyStep') }}</h3>
      <p class="muted">
        {{ t('welcome.keyWhy') }}
      </p>
      <p>
        <button type="button" class="btn btn-outline-secondary" @click="saveKey">{{ t('welcome.saveKey') }}</button>
        <span v-if="keySaved" class="ms-2 text-success-emphasis">{{ t('welcome.keySavedTo', { where: keySaved }) }}</span>
      </p>

      <h3 class="h6 mt-2">2. {{ t('welcome.backupStep') }}</h3>
      <p class="muted">
        {{ t('welcome.backupWhy') }}
      </p>
      <p>
        <button type="button" class="btn btn-outline-secondary" :disabled="busy" @click="chooseFolder">
          {{ busy ? t('welcome.backingUp') : t('common.chooseAFolder') }}
        </button>
        <span v-if="folder" class="ms-2 text-success-emphasis">{{ t('welcome.backingUpTo', { where: folder }) }}</span>
      </p>

      <p class="muted">{{ t('welcome.later') }}</p>
      <button type="button" class="btn btn-primary w-100" @click="router.push('/')">
        {{ keySaved && folder ? t('common.openName', { name: branding.appName }) : t('welcome.openLater', { app: branding.appName }) }}
      </button>
    </div>
  </div>
</template>

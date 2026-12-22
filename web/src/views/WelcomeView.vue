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
    error.value = "The passwords don't match"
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
    <h1>Welcome to {{ branding.appName }}</h1>

    <form v-if="step === 'account'" class="card card-body" @submit.prevent="createAccount">
      <p class="muted">
        Your data stays on this computer. First, make your account. You'll be the administrator, and can add
        accounts for other people who use this computer later.
      </p>
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
      <div class="field">
        <label for="welcome-name">Your name</label>
        <input id="welcome-name" v-model="name" class="form-control" autocomplete="name" required autofocus />
      </div>
      <div class="field">
        <label for="welcome-email">Email</label>
        <input id="welcome-email" v-model="email" type="email" class="form-control" autocomplete="email" required />
      </div>
      <div class="field">
        <label for="welcome-password">Password</label>
        <input
          id="welcome-password" v-model="password" type="password" class="form-control"
          autocomplete="new-password" required aria-describedby="welcome-password-help"
        />
        <div id="welcome-password-help" class="muted">At least 10 characters. A few words in a row is easy to remember.</div>
      </div>
      <div class="field">
        <label for="welcome-again">Password again</label>
        <input id="welcome-again" v-model="again" type="password" class="form-control" autocomplete="new-password" required />
      </div>
      <button class="btn btn-primary w-100" :disabled="busy">{{ busy ? 'Setting up…' : 'Create my account' }}</button>
    </form>

    <div v-else class="card card-body">
      <h2 class="h5">Keep your data safe</h2>
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>

      <h3 class="h6 mt-2">1. Save your key</h3>
      <p class="muted">
        Some information, such as encrypted fields, is locked with a key kept on this computer. Without it, a
        backup can't be fully read. Save a copy somewhere other than your backups, such as a password manager.
      </p>
      <p>
        <button type="button" class="btn btn-outline-secondary" @click="saveKey">Save key…</button>
        <span v-if="keySaved" class="ms-2 text-success-emphasis">Saved to {{ keySaved }}</span>
      </p>

      <h3 class="h6 mt-2">2. Choose where backups go</h3>
      <p class="muted">
        Every day MissionFlow saves a backup there and keeps the last 30. A USB drive, or a OneDrive or Dropbox
        folder, keeps them safe if this computer fails.
      </p>
      <p>
        <button type="button" class="btn btn-outline-secondary" :disabled="busy" @click="chooseFolder">
          {{ busy ? 'Taking the first backup…' : 'Choose a folder…' }}
        </button>
        <span v-if="folder" class="ms-2 text-success-emphasis">Backing up to {{ folder }}</span>
      </p>

      <p class="muted">You can change both later in Setup › This computer.</p>
      <button type="button" class="btn btn-primary w-100" @click="router.push('/')">
        {{ keySaved && folder ? 'Open MissionFlow' : 'Skip for now and open MissionFlow' }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import MfaSetup from '../components/MfaSetup.vue'
import { login, signedIn, verifyCode } from '../session'
import { branding, logoUrl } from '../theme'
import type { MfaChallenge, MfaConfirmed } from '../types'

const email = ref('')
const password = ref('')
const code = ref('')
const error = ref('')
const busy = ref(false)
/** What comes after the password, when two-step sign-in is on or required. */
const challenge = ref<MfaChallenge | null>(null)
const route = useRoute()
const router = useRouter()

function goOn() {
  router.push((route.query.redirect as string) || '/')
}

async function submit() {
  busy.value = true
  error.value = ''
  try {
    challenge.value = await login(email.value, password.value)
    if (!challenge.value) goOn()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

async function submitCode() {
  busy.value = true
  error.value = ''
  try {
    await verifyCode(challenge.value!.ticket, code.value)
    goOn()
  } catch (e) {
    error.value = (e as Error).message
    code.value = ''
    // An expired ticket means starting from the password again.
    if ((e as { status?: number }).status === 401 && /sign in again/i.test(error.value)) startOver()
  } finally {
    busy.value = false
  }
}

async function enrolled(confirmed: MfaConfirmed) {
  await signedIn(confirmed.user!)
  goOn()
}

function startOver() {
  challenge.value = null
  password.value = ''
  code.value = ''
}
</script>

<template>
  <div class="login" :class="{ wide: challenge?.mfa === 'enroll' }">
    <img :src="logoUrl('page')" :alt="branding.appName" class="login-logo" :class="{ 'default-logo': !branding.hasLogo }" />
    <h1>{{ branding.appName }}</h1>

    <div v-if="challenge?.mfa === 'enroll'" class="card card-body">
      <h2 class="h5">Set up two-step sign-in</h2>
      <p class="muted">Your profile requires a code from your phone each time you sign in. Set it up to continue.</p>
      <MfaSetup :ticket="challenge.ticket" @done="enrolled" @cancel="startOver" />
    </div>

    <form v-else-if="challenge?.mfa === 'code'" class="card card-body" @submit.prevent="submitCode">
      <div v-if="error" class="alert alert-danger">{{ error }}</div>
      <div class="field">
        <label for="login-code">Code from your authenticator app</label>
        <input
          id="login-code" v-model="code" class="form-control" autocomplete="one-time-code" autofocus
          autocapitalize="off" spellcheck="false" required
        />
        <div class="muted">Lost your phone? Type one of your recovery codes instead.</div>
      </div>
      <button class="btn btn-primary" style="width: 100%" :disabled="busy">
        {{ busy ? 'Checking…' : 'Sign in' }}
      </button>
      <button type="button" class="btn btn-link" style="width: 100%" @click="startOver">Start over</button>
    </form>

    <form v-else class="card card-body" @submit.prevent="submit">
      <div v-if="error" class="alert alert-danger">{{ error }}</div>
      <div class="field">
        <label for="login-email">Email</label>
        <input id="login-email" class="form-control" v-model="email" type="email" autocomplete="username" required />
      </div>
      <div class="field">
        <label for="login-password">Password</label>
        <input id="login-password" class="form-control" v-model="password" type="password" autocomplete="current-password" required />
      </div>
      <button class="btn btn-primary" style="width: 100%" :disabled="busy">
        {{ busy ? 'Signing in…' : 'Sign in' }}
      </button>
    </form>
  </div>
</template>

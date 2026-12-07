<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { login } from '../session'
import { branding, logoUrl } from '../theme'

const email = ref('')
const password = ref('')
const error = ref('')
const busy = ref(false)
const route = useRoute()
const router = useRouter()

async function submit() {
  busy.value = true
  error.value = ''
  try {
    await login(email.value, password.value)
    router.push((route.query.redirect as string) || '/')
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="login">
    <img v-if="logoUrl()" :src="logoUrl()!" :alt="branding.appName" class="login-logo" />
    <h1>{{ branding.appName }}</h1>
    <form class="card card-body" @submit.prevent="submit">
      <div v-if="error" class="alert alert-danger">{{ error }}</div>
      <div class="field">
        <label>Email</label>
        <input class="form-control" v-model="email" type="email" autocomplete="username" required />
      </div>
      <div class="field">
        <label>Password</label>
        <input class="form-control" v-model="password" type="password" autocomplete="current-password" required />
      </div>
      <button class="btn btn-primary" style="width: 100%" :disabled="busy">
        {{ busy ? 'Signing in…' : 'Sign in' }}
      </button>
    </form>
  </div>
</template>

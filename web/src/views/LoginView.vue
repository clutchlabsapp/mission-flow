<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { login } from '../session'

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
  <div style="max-width: 380px; margin: 12vh auto">
    <h1 style="text-align: center">Mission Flow</h1>
    <form class="card" @submit.prevent="submit">
      <div v-if="error" class="banner error">{{ error }}</div>
      <div class="field">
        <label>Email</label>
        <input v-model="email" type="email" autocomplete="username" required />
      </div>
      <div class="field">
        <label>Password</label>
        <input v-model="password" type="password" autocomplete="current-password" required />
      </div>
      <button class="primary" style="width: 100%" :disabled="busy">
        {{ busy ? 'Signing in…' : 'Sign in' }}
      </button>
    </form>
  </div>
</template>

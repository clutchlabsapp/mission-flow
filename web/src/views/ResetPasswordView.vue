<script setup lang="ts">
/**
 * For someone who forgot their password. They type their email, then the code
 * sent to it, then a new password. The link in the same email opens this page
 * at the new password, with its secret after the #, where browsers keep it to
 * themselves.
 */
import { nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import NewPassword from '../components/NewPassword.vue'
import { session } from '../session'
import { branding, logoUrl } from '../theme'
import { t } from '../i18n'

const route = useRoute()
const router = useRouter()
const step = ref<'email' | 'code' | 'password' | 'done'>('email')
/** Whether codes can be emailed here; null until the server says. */
const byEmail = ref<boolean | null>(null)
const email = ref('')
const code = ref('')
const link = ref('')
const password = ref('')
const minutes = ref(0)
const tokens = ref(0)
const error = ref('')
const busy = ref(false)
const card = ref<HTMLElement | null>(null)

/** Goes to a step, with the cursor in its first box. */
async function show(next: typeof step.value) {
  step.value = next
  await nextTick()
  card.value?.querySelector<HTMLInputElement>('input:not([readonly])')?.focus()
}

/** What shows they got the email: its code, or the secret from its link. */
const proof = () => (link.value ? { link: link.value } : { email: email.value, code: code.value })

async function attempt(work: () => Promise<void>) {
  busy.value = true
  error.value = ''
  try {
    await work()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

const ask = () => attempt(async () => {
  minutes.value = (await api.post<{ minutes: number }>('/auth/password-reset', { email: email.value })).minutes
  code.value = ''
  await show('code')
})

const check = () => attempt(async () => {
  email.value = (await api.post<{ email: string }>('/auth/password-reset/check', proof())).email
  await show('password')
})

const finish = () => attempt(async () => {
  try {
    tokens.value = (await api.post<{ apiTokens: number }>('/auth/password-reset/finish', { ...proof(), password: password.value })).apiTokens
  } catch (e) {
    // Either the password was refused, or the code ran out while they chose
    // it. Then they need another.
    if ((e as { status?: number }).status === 400) await api.post('/auth/password-reset/check', proof()).catch(startOver)
    throw e
  }
  password.value = ''
  // They were signed out everywhere, here too.
  session.loaded = false
  await show('done')
})

function startOver() {
  link.value = ''
  code.value = ''
  password.value = ''
  error.value = ''
  show('email')
}

/** Reads the email's link, and takes its secret out of the address bar. */
async function openLink() {
  if (route.name !== 'reset-password' || route.hash.length < 2) return
  startOver()
  link.value = route.hash.slice(1)
  await router.replace({ name: 'reset-password' })
  await check()
  if (error.value) link.value = ''
}

// A link opened in a tab already on this page only changes the address.
watch(() => route.hash, openLink)
onMounted(async () => {
  await Promise.all([
    openLink(),
    api.get<{ byEmail: boolean }>('/auth/password-reset')
      .then((offer) => { byEmail.value = offer.byEmail }, () => { byEmail.value = true }),
  ])
  if (step.value === 'email') show('email')
})
</script>

<template>
  <div ref="card" class="login">
    <img :src="logoUrl('page')" :alt="branding.appName" class="login-logo" :class="{ 'default-logo': !branding.hasLogo }" />
    <h1>{{ t('resetPassword.title') }}</h1>

    <form v-if="step === 'code'" class="card card-body" @submit.prevent="check">
      <p role="status">{{ t('resetPassword.sent', { email }) }}</p>
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
      <div class="field">
        <label for="reset-code">{{ t('resetPassword.code') }}</label>
        <input
          id="reset-code" v-model="code" class="form-control" inputmode="numeric" autocomplete="one-time-code"
          spellcheck="false" required aria-describedby="reset-code-help"
        />
        <div id="reset-code-help" class="muted">{{ t('resetPassword.codeHelp', { minutes }) }}</div>
      </div>
      <button class="btn btn-primary w-100" :disabled="busy">{{ busy ? t('common.checking') : t('common.continue') }}</button>
      <button type="button" class="btn btn-link w-100" @click="startOver">{{ t('resetPassword.another') }}</button>
    </form>

    <form v-else-if="step === 'password'" class="card card-body" @submit.prevent="finish">
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
      <div class="field">
        <label for="reset-account">{{ t('fieldType.email') }}</label>
        <input id="reset-account" class="form-control" :value="email" autocomplete="username" readonly />
      </div>
      <NewPassword v-model="password" />
      <p class="muted">{{ t('resetPassword.signsOut') }}</p>
      <button class="btn btn-primary w-100" :disabled="busy">{{ busy ? t('common.saving') : t('resetPassword.save') }}</button>
    </form>

    <div v-else-if="step === 'done'" class="card card-body">
      <p role="status">{{ t('resetPassword.done') }}</p>
      <div v-if="tokens" class="alert alert-warning">{{ t('resetPassword.tokens', { count: tokens }) }}</div>
      <router-link class="btn btn-primary w-100" to="/login">{{ t('common.signIn') }}</router-link>
    </div>

    <div v-else class="card card-body">
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
      <p v-if="byEmail === false">{{ t('common.askForAPassword') }}</p>
      <form v-else @submit.prevent="ask">
        <p class="muted">{{ t('resetPassword.intro') }}</p>
        <div class="field">
          <label for="reset-email">{{ t('fieldType.email') }}</label>
          <input id="reset-email" v-model="email" type="email" class="form-control" autocomplete="username" required />
        </div>
        <button class="btn btn-primary w-100" :disabled="busy">{{ busy ? t('common.sending') : t('resetPassword.send') }}</button>
      </form>
      <router-link class="btn btn-link w-100" to="/login">{{ t('resetPassword.back') }}</router-link>
    </div>
  </div>
</template>

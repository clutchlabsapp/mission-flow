<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import MfaSetup from '../components/MfaSetup.vue'
import { login, signedIn, verifyCode } from '../session'
import { signInAddress, signInError, type SignInChoice } from '../signIns'
import { branding, logoUrl } from '../theme'
import type { MfaChallenge, MfaConfirmed } from '../types'
import { t } from '../i18n'

const email = ref('')
const password = ref('')
const code = ref('')
const error = ref('')
const busy = ref(false)
/** What comes after the password, when two-step sign-in is on or required. */
const challenge = ref<MfaChallenge | null>(null)
const route = useRoute()
const router = useRouter()

/** Whether a forgotten password can be reset by email here; null until the
 *  server says. */
const byEmail = ref<boolean | null>(null)
/** Outside accounts to sign in with, such as Google. */
const choices = ref<SignInChoice[]>([])
onMounted(async () => {
  // Someone back from an outside account with two-step sign-in still to do.
  // The ticket is taken out of the address at once.
  const back = new URLSearchParams(window.location.hash.slice(1))
  const [mfa, ticket] = [back.get('mfa'), back.get('ticket')]
  if (ticket && (mfa === 'code' || mfa === 'enroll')) challenge.value = { mfa, ticket }
  const reason = route.query.signInError
  error.value = signInError(reason)
  if (ticket || reason) {
    const { signInError: _, ...query } = route.query
    router.replace({ query, hash: '' })
  }
  choices.value = await api.get<SignInChoice[]>('/sign-in').catch(() => [])
  // With one to choose from, the message can name it.
  if (error.value && error.value === signInError(reason) && choices.value.length === 1) error.value = signInError(reason, choices.value[0].label)
})
onMounted(async () => {
  byEmail.value = (await api.get<{ byEmail: boolean }>('/auth/password-reset').catch(() => null))?.byEmail ?? null
})

const next = () => (route.query.redirect as string) || '/'

function goOn() {
  router.push(next())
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
      <h2 class="h5">{{ t('common.setUpTwoStepSignIn') }}</h2>
      <p class="muted">{{ t('login.yourProfileRequiresA') }}</p>
      <MfaSetup :ticket="challenge.ticket" @done="enrolled" @cancel="startOver" />
    </div>

    <form v-else-if="challenge?.mfa === 'code'" class="card card-body" @submit.prevent="submitCode">
      <div v-if="error" class="alert alert-danger">{{ error }}</div>
      <div class="field">
        <label for="login-code">{{ t('login.codeFromYourAuthenticator') }}</label>
        <input
          id="login-code" v-model="code" class="form-control" name="totp" autocomplete="one-time-code" autofocus
          autocapitalize="off" spellcheck="false" required maxlength="40"
        />
        <div class="muted">{{ t('login.lostYourPhoneType') }}</div>
      </div>
      <button class="btn btn-primary" style="width: 100%" :disabled="busy">
        {{ busy ? t('common.checking') : t('common.signIn') }}
      </button>
      <button type="button" class="btn btn-link" style="width: 100%" @click="startOver">{{ t('login.startOver') }}</button>
    </form>

    <form v-else class="card card-body" @submit.prevent="submit">
      <div v-if="error" class="alert alert-danger">{{ error }}</div>
      <div class="field">
        <label for="login-email">{{ t('fieldType.email') }}</label>
        <input id="login-email" class="form-control" v-model="email" type="email" autocomplete="username" required />
      </div>
      <div class="field">
        <label for="login-password">{{ t('common.password') }}</label>
        <input id="login-password" class="form-control" v-model="password" type="password" autocomplete="current-password" required />
      </div>
      <button class="btn btn-primary" style="width: 100%" :disabled="busy">
        {{ busy ? t('login.signingIn') : t('common.signIn') }}
      </button>
      <template v-if="choices.length">
        <div class="or muted">{{ t('login.or') }}</div>
        <a v-for="one in choices" :key="one.plugin" class="btn btn-outline-secondary w-100 mb-2" :href="signInAddress(one.plugin, next())">{{ t('login.signInWith', { label: one.label }) }}</a>
      </template>
      <router-link v-if="byEmail" class="btn btn-link w-100" to="/reset-password">{{ t('login.forgot') }}</router-link>
      <details v-else-if="byEmail === false" class="muted mt-3">
        <summary>{{ t('login.forgot') }}</summary>
        {{ t('common.askForAPassword') }}
      </details>
    </form>
  </div>
</template>

<style scoped>
.or { text-align: center; margin: 10px 0; }
</style>

<script setup lang="ts">
import { ref } from 'vue'
import { api } from '../api'
import MfaSetup from '../components/MfaSetup.vue'
import RecoveryCodes from '../components/RecoveryCodes.vue'
import { refreshMe, session } from '../session'
import type { MfaConfirmed, UserPublic } from '../types'

/** The person's own name: the one thing about themselves they can change.
 *  Their email is how they sign in, so only an administrator changes it. */
const name = ref(session.user?.name ?? '')
const nameError = ref('')
const nameSaved = ref(false)
const savingName = ref(false)

/** Letters in the name, in any alphabet; the server checks the same. */
function letters(text: string) {
  return [...text].filter((c) => /\p{L}/u.test(c)).length
}

async function saveName() {
  nameError.value = ''
  nameSaved.value = false
  if (letters(name.value) < 2) {
    nameError.value = 'A name needs at least two letters.'
    return
  }
  savingName.value = true
  try {
    const user = await api.patch<UserPublic>('/auth/me', { name: name.value })
    session.user = user
    name.value = user.name
    nameSaved.value = true
  } catch (e) {
    nameError.value = (e as Error).message
  } finally {
    savingName.value = false
  }
}

/** What the person is doing to their two-step sign-in. Each change asks
 *  for their password first, so a computer left signed in cannot. */
type Action = 'setup' | 'codes' | 'disable'
const action = ref<Action | null>(null)
const password = ref('')
/** The password has been typed: the action's own step is showing. */
const started = ref(false)
const codes = ref<string[]>([])
const error = ref('')
const notice = ref('')
const busy = ref(false)

const titles: Record<Action, string> = {
  setup: 'Set up two-step sign-in',
  codes: 'New recovery codes',
  disable: 'Turn off two-step sign-in',
}

function begin(next: Action) {
  action.value = next
  password.value = ''
  started.value = false
  codes.value = []
  error.value = ''
  notice.value = ''
}

function close() {
  action.value = null
  password.value = ''
  started.value = false
  codes.value = []
}

async function go() {
  error.value = ''
  if (action.value === 'setup') {
    started.value = true
    return
  }
  busy.value = true
  try {
    if (action.value === 'codes') {
      codes.value = (await api.post<MfaConfirmed>('/auth/mfa/recovery-codes', { password: password.value })).recoveryCodes
      started.value = true
    } else {
      await api.post('/auth/mfa/disable', { password: password.value })
      notice.value = 'Two-step sign-in is off.'
      close()
    }
    await refreshMe()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

async function setupDone() {
  notice.value = 'Two-step sign-in is on. You were signed out everywhere else.'
  close()
  await refreshMe()
}
</script>

<template>
  <div class="page-header">
    <div>
      <h1>My account</h1>
    </div>
  </div>

  <div v-if="notice" class="alert alert-primary">{{ notice }}</div>

  <div class="card"><div class="card-body">
    <div class="section-title">Your details</div>
    <form class="details" @submit.prevent="saveName">
      <div class="field" :class="{ invalid: nameError }">
        <label for="account-name">Name</label>
        <input
          id="account-name" v-model="name" class="form-control" autocomplete="name" maxlength="100" required
          @input="nameSaved = false"
        />
        <div v-if="nameError" class="error">{{ nameError }}</div>
        <div v-else-if="nameSaved" class="muted">Saved.</div>
      </div>
      <div class="field">
        <label for="account-email">Email</label>
        <input id="account-email" class="form-control" :value="session.user?.email" readonly disabled />
        <div class="muted">This is how you sign in. Ask an administrator to change it.</div>
      </div>
      <button class="btn btn-primary" :disabled="savingName || name.trim() === session.user?.name">
        {{ savingName ? 'Saving…' : 'Save name' }}
      </button>
    </form>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">Two-step sign-in</div>
    <p class="muted">
      After your password, you also type a code from an app on your phone, so a stolen password is not enough
      to sign in as you.
    </p>

    <div v-if="!session.mfa?.available && !session.mfa?.enabled" class="alert alert-secondary">
      Two-step sign-in is not available on this server yet: an administrator needs to set its encryption key.
    </div>

    <template v-else-if="!action">
      <p>
        <span class="badge rounded-pill" :class="session.mfa?.enabled ? 'text-bg-success' : 'bg-body-secondary text-body-secondary'">
          {{ session.mfa?.enabled ? 'On' : 'Off' }}
        </span>
        <span v-if="session.mfa?.required" class="muted"> · Your profile requires it.</span>
        <span v-if="session.mfa?.enabled" class="muted">
          · {{ session.mfa.recoveryCodesLeft }} recovery code{{ session.mfa.recoveryCodesLeft === 1 ? '' : 's' }} left
        </span>
      </p>
      <div v-if="session.mfa?.enabled && session.mfa.recoveryCodesLeft <= 2" class="alert alert-warning">
        You are running out of recovery codes. Make new ones.
      </div>
      <div class="btn-row">
        <button class="btn btn-primary" @click="begin('setup')">
          {{ session.mfa?.enabled ? 'Move to a new phone' : 'Set up' }}
        </button>
        <template v-if="session.mfa?.enabled">
          <button class="btn btn-outline-secondary" @click="begin('codes')">New recovery codes</button>
          <button
            class="btn btn-outline-danger" :disabled="session.mfa.required"
            :title="session.mfa.required ? 'Your profile requires two-step sign-in' : ''"
            @click="begin('disable')"
          >Turn off</button>
        </template>
      </div>
    </template>

    <template v-else>
      <h2 class="h6">{{ titles[action] }}</h2>
      <div v-if="error" class="alert alert-danger">{{ error }}</div>

      <form v-if="!started" class="password-step" @submit.prevent="go">
        <div class="field">
          <label for="account-password">Your password</label>
          <input
            id="account-password" v-model="password" class="form-control" type="password"
            autocomplete="current-password" required autofocus
          />
        </div>
        <p v-if="action === 'codes'" class="muted">Your old recovery codes stop working.</p>
        <p v-if="action === 'setup' && session.mfa?.enabled" class="muted">
          Your current app keeps working until the new one is confirmed.
        </p>
        <div class="btn-row">
          <button class="btn" :class="action === 'disable' ? 'btn-danger' : 'btn-primary'" :disabled="busy">
            {{ action === 'disable' ? 'Turn off' : 'Continue' }}
          </button>
          <button type="button" class="btn btn-outline-secondary" @click="close">Cancel</button>
        </div>
      </form>

      <MfaSetup v-else-if="action === 'setup'" :password="password" @done="setupDone" @cancel="close" />
      <RecoveryCodes v-else-if="action === 'codes'" :codes="codes" @done="close" />
    </template>
  </div></div>
</template>

<style scoped>
.password-step, .details { max-width: 360px; }
</style>

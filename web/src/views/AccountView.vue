<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import MfaSetup from '../components/MfaSetup.vue'
import NewPassword from '../components/NewPassword.vue'
import OtherSignIns from '../components/OtherSignIns.vue'
import RecoveryCodes from '../components/RecoveryCodes.vue'
import { refreshMe, session, refreshObjects } from '../session'
import { offered, setLanguage, t } from '../i18n'
import type { MfaConfirmed, UserPublic } from '../types'

/** What the person says about themselves: their name, pronouns and how to
 *  say their name. Their email is how they sign in, so only an
 *  administrator changes it. */
const name = ref(session.user?.name ?? '')
const pronouns = ref(session.user?.pronouns ?? '')
const pronunciation = ref(session.user?.namePronunciation ?? '')
/** The pronouns to choose from: the Person object's pronouns choices. */
const pronounChoices = ref<string[]>([])
onMounted(async () => {
  pronounChoices.value = (await api.get<{ choices: string[] }>('/auth/pronouns')).choices
})
/** Their current pronouns stay choosable after an admin retires them. */
const pronounOptions = computed(() =>
  pronouns.value && !pronounChoices.value.includes(pronouns.value)
    ? [...pronounChoices.value, pronouns.value]
    : pronounChoices.value,
)
/** The languages an administrator has put on offer for this install. */
const languageOptions = computed(() =>
  offered.languages.filter((one) => one.enabled),
)
/** The language they chose, or blank to follow their browser. Their own
 *  stays choosable after an administrator withdraws it, so the form can
 *  tell them plainly that it is no longer on offer. */
const languageChoice = ref(session.user?.language ?? '')
const languageOptionsWithOwn = computed(() =>
  languageChoice.value && !languageOptions.value.some((one) => one.code === languageChoice.value)
    ? [...languageOptions.value, { code: languageChoice.value, label: languageChoice.value }]
    : languageOptions.value,
)
const unchanged = computed(
  () =>
    name.value.trim() === session.user?.name &&
    pronouns.value === (session.user?.pronouns ?? '') &&
    pronunciation.value.trim() === (session.user?.namePronunciation ?? '') &&
    languageChoice.value === (session.user?.language ?? ''),
)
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
    nameError.value = t('account.tooShort')
    return
  }
  savingName.value = true
  try {
    const user = await api.patch<UserPublic>('/auth/me', {
      name: name.value,
      pronouns: pronouns.value,
      namePronunciation: pronunciation.value,
      language: languageChoice.value,
    })
    session.user = user
    name.value = user.name
    pronouns.value = user.pronouns ?? ''
    pronunciation.value = user.namePronunciation ?? ''
    languageChoice.value = user.language ?? ''
    // The words on this screen change with it, so the screen is redrawn.
    await setLanguage(user.language || null)
    // The objects and the menu are the server's words, so they are read again.
    await refreshObjects()
    nameSaved.value = true
  } catch (e) {
    nameError.value = (e as Error).message
  } finally {
    savingName.value = false
  }
}

/** The form for a new password is open. */
const changing = ref(false)
const currentPassword = ref('')
const newPassword = ref('')
const passwordError = ref('')
const savingPassword = ref(false)

function openPassword(open: boolean) {
  changing.value = open
  currentPassword.value = newPassword.value = passwordError.value = ''
  notice.value = ''
}

async function changePassword() {
  passwordError.value = ''
  savingPassword.value = true
  try {
    await api.post('/auth/password', { currentPassword: currentPassword.value, newPassword: newPassword.value })
    openPassword(false)
    notice.value = t('account.passwordChanged')
    // A temporary password's warning goes once it is replaced.
    await refreshMe()
  } catch (e) {
    passwordError.value = (e as Error).message
  } finally {
    savingPassword.value = false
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
  setup: 'common.setUpTwoStepSignIn',
  codes: 'common.newRecoveryCodes',
  disable: 'account.disableTitle',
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
      notice.value = t('account.offNotice')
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
  notice.value = t('account.onNotice')
  close()
  await refreshMe()
}
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('common.myAccount') }}</h1>
    </div>
  </div>

  <div v-if="notice" class="alert alert-primary" role="status">{{ notice }}</div>

  <div class="card"><div class="card-body">
    <div class="section-title">{{ t('account.details') }}</div>
    <form class="details" @submit.prevent="saveName">
      <div class="field" :class="{ invalid: nameError }">
        <label for="account-name">{{ t('common.personName') }}</label>
        <input
          id="account-name" v-model="name" class="form-control" autocomplete="name" maxlength="100" required
          @input="nameSaved = false"
        />
        <div v-if="nameError" class="error">{{ nameError }}</div>
      </div>
      <div class="field">
        <label for="account-pronouns">{{ t('account.pronouns') }}</label>
        <select id="account-pronouns" v-model="pronouns" class="form-select" @change="nameSaved = false">
          <option value="">{{ t('account.notSaying') }}</option>
          <option v-for="choice in pronounOptions" :key="choice" :value="choice">{{ choice }}</option>
        </select>
      </div>
      <div class="field">
        <label for="account-pronunciation">{{ t('account.pronunciation') }}</label>
        <input
          id="account-pronunciation" v-model="pronunciation" class="form-control" maxlength="200"
          :placeholder="t('account.pronunciationHint')" @input="nameSaved = false"
        />
        <div class="muted">{{ t('account.pronunciationWhy') }}</div>
      </div>
      <div class="field">
        <label for="account-language">{{ t('common.language') }}</label>
        <select id="account-language" v-model="languageChoice" class="form-select" @change="nameSaved = false">
          <option value="">{{ t('account.followBrowser') }}</option>
          <option v-for="one in languageOptionsWithOwn" :key="one.code" :value="one.code">{{ one.label }}</option>
        </select>
        <div class="muted">{{ t('account.languageHint') }}</div>
      </div>
      <div class="field">
        <label for="account-email">{{ t('fieldType.email') }}</label>
        <input id="account-email" class="form-control" :value="session.user?.email" readonly disabled />
        <div class="muted">{{ t('account.emailHint') }}</div>
      </div>
      <div>
        <button class="btn btn-primary" :disabled="savingName || unchanged">
          {{ savingName ? t('common.saving') : t('account.save') }}
        </button>
        <span v-if="nameSaved" class="muted"> {{ t('common.saved') }}</span>
      </div>
    </form>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">{{ t('common.password') }}</div>
    <template v-if="!changing">
      <p class="muted">{{ t('account.passwordHint') }}</p>
      <button class="btn btn-outline-secondary" @click="openPassword(true)">{{ t('account.changePassword') }}</button>
    </template>
    <form v-else class="password-step" @submit.prevent="changePassword">
      <div v-if="passwordError" class="alert alert-danger" role="alert">{{ passwordError }}</div>
      <input :value="session.user?.email" autocomplete="username" readonly hidden />
      <div class="field">
        <label for="account-current-password">{{ t('account.currentPassword') }}</label>
        <input
          id="account-current-password" v-model="currentPassword" class="form-control" type="password"
          autocomplete="current-password" required autofocus
        />
      </div>
      <NewPassword v-model="newPassword" />
      <div class="btn-row">
        <button class="btn btn-primary" :disabled="savingPassword">
          {{ savingPassword ? t('common.saving') : t('account.changePassword') }}
        </button>
        <button type="button" class="btn btn-outline-secondary" @click="openPassword(false)">{{ t('common.cancel') }}</button>
      </div>
    </form>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">{{ t('common.twoStepSignIn') }}</div>
    <p class="muted">
      {{ t('account.mfaIntro') }}
    </p>

    <div v-if="!session.mfa?.available && !session.mfa?.enabled" class="alert alert-secondary">
      {{ t('account.mfaUnavailable') }}
    </div>

    <template v-else-if="!action">
      <p>
        <span class="badge rounded-pill" :class="session.mfa?.enabled ? 'text-bg-success' : 'bg-body-secondary text-body-secondary'">
          {{ session.mfa?.enabled ? t('common.on') : t('common.off') }}
        </span>
        <span v-if="session.mfa?.required" class="muted"> · {{ t('account.required') }}</span>
        <span v-if="session.mfa?.enabled" class="muted">
          · {{ session.mfa.recoveryCodesLeft }} {{ session.mfa.recoveryCodesLeft === 1 ? t('account.codeLeft') : t('account.codesLeft') }}
        </span>
      </p>
      <div v-if="session.mfa?.enabled && session.mfa.recoveryCodesLeft <= 2" class="alert alert-warning">
        {{ t('account.runningOut') }}
      </div>
      <div class="btn-row">
        <button class="btn btn-primary" @click="begin('setup')">
          {{ session.mfa?.enabled ? t('account.moveToNewPhone') : t('account.setUp') }}
        </button>
        <template v-if="session.mfa?.enabled">
          <button class="btn btn-outline-secondary" @click="begin('codes')">{{ t('common.newRecoveryCodes') }}</button>
          <button
            class="btn btn-outline-danger" :disabled="session.mfa.required"
            :title="session.mfa.required ? t('account.turnOffBlocked') : ''"
            @click="begin('disable')"
          >{{ t('common.turnOff') }}</button>
        </template>
      </div>
    </template>

    <template v-else>
      <h2 class="h6">{{ t(titles[action]) }}</h2>
      <div v-if="error" class="alert alert-danger">{{ error }}</div>

      <form v-if="!started" class="password-step" @submit.prevent="go">
        <div class="field">
          <label for="account-password">{{ t('common.yourPassword') }}</label>
          <input
            id="account-password" v-model="password" class="form-control" type="password"
            autocomplete="current-password" required autofocus
          />
        </div>
        <p v-if="action === 'codes'" class="muted">{{ t('account.codesWarn') }}</p>
        <p v-if="action === 'setup' && session.mfa?.enabled" class="muted">{{ t('account.setupKeeps') }}</p>
        <div class="btn-row">
          <button class="btn" :class="action === 'disable' ? 'btn-danger' : 'btn-primary'" :disabled="busy">
            {{ action === 'disable' ? t('common.turnOff') : t('common.continue') }}
          </button>
          <button type="button" class="btn btn-outline-secondary" @click="close">{{ t('common.cancel') }}</button>
        </div>
      </form>

      <MfaSetup v-else-if="action === 'setup'" :password="password" @done="setupDone" @cancel="close" />
      <RecoveryCodes v-else-if="action === 'codes'" :codes="codes" @done="close" />
    </template>
  </div></div>

  <OtherSignIns />
</template>

<style scoped>
.password-step, .details { max-width: 360px; }
</style>

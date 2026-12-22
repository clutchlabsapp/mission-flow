<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'
import type { MfaConfirmed, MfaSetupInfo } from '../types'
import RecoveryCodes from './RecoveryCodes.vue'
import T from './T.vue'
import { t } from '../i18n'

/** Sets up two-step sign-in: shows a new secret as a QR code and as text,
 *  checks a code from the app, then shows the recovery codes once. A
 *  signed-in person sends their password; someone part-way through signing
 *  in sends their ticket instead. */
const props = defineProps<{ ticket?: string; password?: string }>()
const emit = defineEmits<{ done: [confirmed: MfaConfirmed]; cancel: [] }>()

const info = ref<MfaSetupInfo | null>(null)
const code = ref('')
const error = ref('')
const busy = ref(false)
const copied = ref(false)
const confirmed = ref<MfaConfirmed | null>(null)

onMounted(async () => {
  busy.value = true
  try {
    info.value = await api.post<MfaSetupInfo>('/auth/mfa/setup', { ticket: props.ticket, password: props.password })
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
})

async function copySecret() {
  try {
    await navigator.clipboard.writeText(info.value!.secret.replaceAll(' ', ''))
    copied.value = true
    setTimeout(() => (copied.value = false), 2000)
  } catch {
    // No clipboard: the key is on screen to copy by hand.
  }
}

async function confirm() {
  busy.value = true
  error.value = ''
  try {
    confirmed.value = await api.post<MfaConfirmed>('/auth/mfa/confirm', { ticket: props.ticket, code: code.value })
  } catch (e) {
    error.value = (e as Error).message
    code.value = ''
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="mfa-setup">
    <div v-if="error" class="alert alert-danger">{{ error }}</div>

    <template v-if="confirmed">
      <div class="alert alert-success">{{ t('mfaSetup.twoStepSignIn') }}</div>
      <RecoveryCodes :codes="confirmed.recoveryCodes" @done="emit('done', confirmed!)" />
    </template>

    <template v-else-if="info">
      <ol class="mfa-steps">
        <li>
          <T k="mfaSetup.withAnAuthenticatorApp"><template #bold><strong>{{ t('mfaSetup.scanThisQrCode') }}</strong></template></T>
          <img class="mfa-qr" :src="info.qr" width="200" height="200"
            :alt="t('mfaSetup.qrCodeFor', { issuer: info.issuer, account: info.account })" />
        </li>
        <li>
          <T k="mfaSetup.intoTheAppInstead"><template #bold><strong>{{ t('mfaSetup.orTypeThisKey') }}</strong></template></T>
          <div class="mfa-secret">
            <code :aria-label="t('mfaSetup.yourSetupKey')">{{ info.secret }}</code>
            <button type="button" class="btn btn-outline-secondary btn-sm" @click="copySecret">
              {{ copied ? t('mfaSetup.copied') : t('mfaSetup.copy') }}
            </button>
          </div>
          <div class="muted">{{ t('mfaSetup.account', { issuer: info.issuer, account: info.account }) }}</div>
        </li>
        <li>
          <form @submit.prevent="confirm">
            <label for="mfa-setup-code"><T k="mfaSetup.theAppNowShows"><template #bold><strong>{{ t('mfaSetup.typeThe6Digit') }}</strong></template></T></label>
            <div class="mfa-code-row">
              <input
                id="mfa-setup-code" v-model="code" class="form-control mfa-code" inputmode="numeric"
                autocomplete="one-time-code" pattern="[0-9 ]{6,7}" maxlength="7" placeholder="123456" required
              />
              <button class="btn btn-primary" :disabled="busy">{{ busy ? t('mfaSetup.checking') : t('mfaSetup.turnOn') }}</button>
            </div>
          </form>
        </li>
      </ol>
      <button type="button" class="btn btn-link" @click="emit('cancel')">{{ t('mfaSetup.cancel') }}</button>
    </template>

    <p v-else-if="busy" class="muted">{{ t('mfaSetup.makingYourKey') }}</p>
    <button v-else type="button" class="btn btn-outline-secondary" @click="emit('cancel')">{{ t('mfaSetup.back') }}</button>
  </div>
</template>

<style scoped>
.mfa-steps { padding-left: 20px; display: grid; gap: 16px; }
.mfa-qr {
  display: block; margin: 10px 0 0; background: #fff; padding: 8px;
  border: 1px solid var(--border); border-radius: 8px; image-rendering: pixelated;
}
.mfa-secret { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin: 8px 0 4px; }
.mfa-secret code {
  font-size: 15px; letter-spacing: 0.04em; padding: 6px 8px; border-radius: 6px;
  background: var(--bs-secondary-bg, rgba(127, 127, 127, 0.12)); color: var(--text); word-break: break-all;
}
.mfa-code-row { display: flex; gap: 8px; margin-top: 6px; }
.mfa-code { max-width: 140px; font-size: 18px; letter-spacing: 0.15em; }
</style>

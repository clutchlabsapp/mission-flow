<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { signInError, type SignInChoice } from '../signIns'
import { t } from '../i18n'

// The outside accounts someone can connect to sign in with, on My account.
// Hidden while no plugin offers any.
interface Mine extends SignInChoice { connected: boolean; account: string }

const list = ref<Mine[]>([])
const connecting = ref<Mine | null>(null)
const password = ref('')
const error = ref('')
const notice = ref('')
const busy = ref(false)
const route = useRoute()
const router = useRouter()

const load = async () => { list.value = await api.get<Mine[]>('/sign-in/mine') }

async function step(work: () => Promise<void>) {
  error.value = ''
  notice.value = ''
  busy.value = true
  try {
    await work()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

function begin(one: Mine | null) {
  connecting.value = one
  password.value = error.value = notice.value = ''
}

const connect = () => step(async () => {
  const { url } = await api.post<{ url: string }>(`/sign-in/${connecting.value!.plugin}/connect`, { password: password.value })
  window.location.assign(url)
})

function disconnect(one: Mine) {
  if (!confirm(t('account.disconnectConfirm', { label: one.label }))) return
  return step(async () => {
    await api.del(`/sign-in/${one.plugin}/connect`)
    await load()
  })
}

onMounted(async () => {
  await step(load)
  if (route.query.signInError) error.value = signInError(route.query.signInError)
  if (route.query.signInConnected) notice.value = t('account.connectedNotice')
  // Said once: loading the page again says nothing.
  if (error.value || notice.value) router.replace({ query: {} })
})
</script>

<template>
  <div v-if="list.length || error" class="card"><div class="card-body">
    <div class="section-title">{{ t('account.otherSignIns') }}</div>
    <p class="muted">{{ t('account.otherSignInsWhy') }}</p>
    <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
    <div v-if="notice" class="alert alert-success" role="status">{{ notice }}</div>
    <div v-for="one in list" :key="one.plugin" class="one">
      <div>
        <strong>{{ one.label }}</strong>
        <div class="muted small">{{ one.connected ? t('account.connectedAs', { account: one.account }) : t('account.notConnected') }}</div>
      </div>
      <button v-if="one.connected" class="btn btn-outline-secondary" :disabled="busy" :aria-label="`${t('account.disconnect')}: ${one.label}`" @click="disconnect(one)">{{ t('account.disconnect') }}</button>
      <button v-else-if="connecting?.plugin !== one.plugin" class="btn btn-primary" :disabled="busy" :aria-label="`${t('account.connect')}: ${one.label}`" @click="begin(one)">{{ t('account.connect') }}</button>
    </div>
    <form v-if="connecting" class="password-step" @submit.prevent="connect">
      <div class="field">
        <label for="connect-password">{{ t('account.connectPassword', { label: connecting.label }) }}</label>
        <input id="connect-password" v-model="password" class="form-control" type="password" autocomplete="current-password" required autofocus />
      </div>
      <div class="btn-row">
        <button class="btn btn-primary" :disabled="busy">{{ t('common.continue') }}</button>
        <button type="button" class="btn btn-outline-secondary" @click="begin(null)">{{ t('common.cancel') }}</button>
      </div>
    </form>
  </div></div>
</template>

<style scoped>
.one { display: flex; justify-content: space-between; align-items: center; gap: 16px; margin-bottom: 12px; max-width: 480px; }
.password-step { max-width: 380px; }
</style>

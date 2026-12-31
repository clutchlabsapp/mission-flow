<script setup lang="ts">
import { ref } from 'vue'
import { branding } from '../theme'
import T from './T.vue'
import { t } from '../i18n'
import { copyText } from '../copyText'

/** Recovery codes, shown once: each lets the person sign in once without
 *  their phone. They copy or download them, and say they have, before
 *  going on. */
const props = defineProps<{ codes: string[] }>()
const emit = defineEmits<{ done: [] }>()

const saved = ref(false)
const copied = ref(false)

function asText() {
  return t('recoveryCodes.recoveryCodesEachWorks', { appName: branding.appName, codes: props.codes.join('\n') })
}

async function copy() {
  // If they can't be copied, they are on screen, and can be downloaded.
  if (!(await copyText(asText()))) return
  copied.value = true
  setTimeout(() => (copied.value = false), 2000)
}

function download() {
  const url = URL.createObjectURL(new Blob([asText()], { type: 'text/plain' }))
  const link = document.createElement('a')
  link.href = url
  link.download = 'recovery-codes.txt'
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
</script>

<template>
  <div>
    <p>
      <T k="recoveryCodes.somewhereSafeSuchAs"><template #bold><strong>{{ t('recoveryCodes.saveTheseRecoveryCodes') }}</strong></template></T>
    </p>
    <ul class="recovery-codes" :aria-label="t('recoveryCodes.recoveryCodes')">
      <li v-for="code in codes" :key="code"><code>{{ code }}</code></li>
    </ul>
    <div class="btn-row">
      <button type="button" class="btn btn-outline-secondary" @click="copy">{{ copied ? t('common.copied') : t('common.copy') }}</button>
      <button type="button" class="btn btn-outline-secondary" @click="download">{{ t('common.download') }}</button>
    </div>
    <label class="saved">
      <input v-model="saved" class="form-check-input" type="checkbox" />
      {{ t('recoveryCodes.iHaveSavedMy') }}
    </label>
    <button type="button" class="btn btn-primary" :disabled="!saved" @click="emit('done')">{{ t('common.done') }}</button>
  </div>
</template>

<style scoped>
.recovery-codes {
  list-style: none; padding: 0; margin: 0 0 12px;
  display: grid; grid-template-columns: repeat(2, max-content); gap: 6px 24px;
}
.recovery-codes code { font-size: 15px; letter-spacing: 0.05em; color: var(--text); }
.saved { display: flex; gap: 8px; align-items: center; margin: 14px 0 10px; color: var(--text); }
</style>

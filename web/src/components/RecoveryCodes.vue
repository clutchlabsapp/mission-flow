<script setup lang="ts">
import { ref } from 'vue'
import { branding } from '../theme'

/** Recovery codes, shown once: each lets the person sign in once without
 *  their phone. They copy or download them, and say they have, before
 *  going on. */
const props = defineProps<{ codes: string[] }>()
const emit = defineEmits<{ done: [] }>()

const saved = ref(false)
const copied = ref(false)

function asText() {
  return `${branding.appName} recovery codes\nEach works once, in place of a code from your app.\n\n${props.codes.join('\n')}\n`
}

async function copy() {
  try {
    await navigator.clipboard.writeText(asText())
    copied.value = true
    setTimeout(() => (copied.value = false), 2000)
  } catch {
    // No clipboard: they are on screen, and can be downloaded.
  }
}

function download() {
  const url = URL.createObjectURL(new Blob([asText()], { type: 'text/plain' }))
  const link = document.createElement('a')
  link.href = url
  link.download = 'recovery-codes.txt'
  link.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <div>
    <p>
      <strong>Save these recovery codes</strong> somewhere safe, such as a password manager. If you lose your
      phone, each one signs you in once. They are not shown again.
    </p>
    <ul class="recovery-codes" aria-label="Recovery codes">
      <li v-for="code in codes" :key="code"><code>{{ code }}</code></li>
    </ul>
    <div class="btn-row">
      <button type="button" class="btn btn-outline-secondary" @click="copy">{{ copied ? 'Copied' : 'Copy' }}</button>
      <button type="button" class="btn btn-outline-secondary" @click="download">Download</button>
    </div>
    <label class="saved">
      <input v-model="saved" class="form-check-input" type="checkbox" />
      I have saved my recovery codes
    </label>
    <button type="button" class="btn btn-primary" :disabled="!saved" @click="emit('done')">Done</button>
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

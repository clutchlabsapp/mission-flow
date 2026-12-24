<script setup lang="ts">
import { ref, useId, watch } from 'vue'
import { t } from '../i18n'

/** A new password, typed twice. The browser won't submit the form until the
 *  two are the same. */
const password = defineModel<string>({ required: true })
const again = ref('')
const second = ref<HTMLInputElement | null>(null)
const id = useId()

watch([password, again], () => {
  second.value?.setCustomValidity(password.value === again.value ? '' : t('common.passwordMismatch'))
}, { flush: 'post' })
</script>

<template>
  <div class="field">
    <label :for="id">{{ t('common.newPassword') }}</label>
    <input
      :id="id" v-model="password" type="password" class="form-control" autocomplete="new-password" minlength="10" required
      :aria-describedby="`${id}-help`"
    />
    <div :id="`${id}-help`" class="muted">{{ t('common.passwordWhy') }}</div>
  </div>
  <div class="field">
    <label :for="`${id}-again`">{{ t('common.passwordAgain') }}</label>
    <input :id="`${id}-again`" ref="second" v-model="again" type="password" class="form-control" autocomplete="new-password" required />
  </div>
</template>

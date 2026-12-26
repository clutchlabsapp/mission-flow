<script setup lang="ts">
// The Save button again at the foot of a long editor, so nobody has to scroll
// back up to the header to save. It does what the header's button does:
// same words, same busy and disabled states, same action.
import { t } from '../i18n'

const props = withDefaults(defineProps<{
  label?: string
  disabled?: boolean
  busy?: boolean
  /** A word beside the button once saved, since the header's note is out of sight. */
  done?: string
}>(), { label: undefined, disabled: false, busy: false, done: '' })

defineEmits<{ save: [] }>()
</script>

<template>
  <div class="save-bar">
    <span v-if="props.done" class="save-bar-done" role="status">{{ props.done }}</span>
    <button class="btn btn-primary" type="button" :disabled="props.disabled || props.busy" @click="$emit('save')">
      {{ props.busy ? t('common.saving') : (props.label ?? t('common.save')) }}
    </button>
  </div>
</template>

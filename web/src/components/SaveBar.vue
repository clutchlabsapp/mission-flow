<script setup lang="ts">
// The Save button again at the foot of a long editor, so nobody has to scroll
// back up to the header to save. It does what the header's button does:
// same words, same busy and disabled states, same action.
import { t } from '../i18n'

const props = withDefaults(defineProps<{
  label?: string
  disabled?: boolean
  busy?: boolean
  /** The saved note again beside the button, since the header's is out of
   *  sight. Not a status: the header's alert already announces it. */
  done?: string
}>(), { label: undefined, disabled: false, busy: false, done: '' })

defineEmits<{ save: [] }>()
</script>

<template>
  <div class="save-bar">
    <span v-if="props.done" class="save-bar-done">{{ props.done }}</span>
    <!-- Buttons that belong beside Save, such as a grid's New. -->
    <slot />
    <button class="btn btn-primary" type="button" :disabled="props.disabled || props.busy" @click="$emit('save')">
      {{ props.busy ? t('common.saving') : (props.label ?? t('common.save')) }}
    </button>
  </div>
</template>

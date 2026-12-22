<script setup lang="ts">
import { computed } from 'vue'
import { t } from '../i18n'

/** A sentence with something in the middle of it, such as a link or a bold
 *  name. Each `{name}` in the words that has a slot is drawn by the slot, so
 *  another language can put it wherever its sentence needs it. */
const props = defineProps<{ k: string; args?: Record<string, string | number> }>()
defineSlots<Record<string, () => unknown>>()

const parts = computed(() => t(props.k, props.args).split(/(\{\w+\})/).filter(Boolean).map((text) => ({
  text, slot: /^\{(\w+)\}$/.exec(text)?.[1] ?? '',
})))
</script>

<template><template v-for="(part, i) in parts" :key="i"><slot v-if="part.slot" :name="part.slot">{{ part.text }}</slot><template v-else>{{ part.text }}</template></template></template>

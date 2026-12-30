<script setup lang="ts">
import { t } from '../i18n'

/** Previous and Next around "page X of Y"; it shows only when there is more than one page. */
defineProps<{ page: number; pages: number; label?: string; small?: boolean }>()
defineEmits<{ turn: [step: number] }>()
</script>

<template>
  <div v-if="pages > 1" class="btn-row">
    <button type="button" class="btn btn-outline-secondary" :class="{ 'btn-sm': small }" :disabled="page <= 1" @click="$emit('turn', -1)">{{ t('common.previous') }}</button>
    <span class="muted">{{ label ?? t('common.pageOf', { page, pages }) }}</span>
    <button type="button" class="btn btn-outline-secondary" :class="{ 'btn-sm': small }" :disabled="page >= pages" @click="$emit('turn', 1)">{{ t('common.next') }}</button>
  </div>
</template>

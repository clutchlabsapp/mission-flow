<script setup lang="ts">
import { t } from '../i18n'
/// Shown when a view works out calculated fields and more records matched
/// than the server reads to do it: the answer leaves some out.
defineProps<{ checked: number }>()
</script>

<template>
  <div class="alert alert-warning" role="status">
    {{ t('checkedOnlyNote.theseResultsAreIncomplete', { checked: checked.toLocaleString() }) }}
  </div>
</template>

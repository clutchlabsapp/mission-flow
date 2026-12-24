<script setup lang="ts">
import { t } from '../../i18n'
import type { DeletableObject } from './plugins'

// The warning that a plugin can delete records, with the objects an
// administrator lets it. Shown before installing one, and on its row after.
defineProps<{ objects: DeletableObject[]; disabled?: boolean }>()
const selected = defineModel<string[]>({ required: true })
</script>

<template>
  <div class="alert alert-danger" role="group" :aria-label="t('pluginDelete.thisPluginCanDelete')">
    <strong>{{ t('pluginDelete.thisPluginCanDelete') }}</strong>
    <p>{{ t('pluginDelete.selectTheObjects') }}</p>
    <div class="objects">
      <label v-for="o in objects" :key="o.apiName" class="form-check">
        <input class="form-check-input" type="checkbox" :value="o.apiName" v-model="selected" :disabled="disabled" />
        {{ o.label }} <code class="small">{{ o.apiName }}</code>
      </label>
    </div>
  </div>
</template>

<style scoped>
p { margin: 6px 0 10px; }
.objects { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 4px 16px; max-height: 320px; overflow: auto; }
</style>

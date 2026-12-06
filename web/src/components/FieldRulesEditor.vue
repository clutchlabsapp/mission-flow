<script setup lang="ts">
import HelpTip from './HelpTip.vue'
import type { FieldDef, FieldRules } from '../types'

// The form-builder controls for one field's rules: hidden and required, each
// a tick box with a formula that overrides it, and its width on the page.
// field is changed in place.
defineProps<{ field: FieldRules & Pick<FieldDef, 'required' | 'type'>; idPrefix: string; inRow?: boolean }>()

const widths = [
  { value: 0, label: 'Whole row' },
  { value: 9, label: 'Three quarters' },
  { value: 8, label: 'Two thirds' },
  { value: 6, label: 'Half' },
  { value: 4, label: 'A third' },
  { value: 3, label: 'A quarter' },
]
</script>

<template>
  <div class="rules">
    <div class="rule">
      <label class="check"><input class="form-check-input" type="checkbox" v-model="field.hidden" /> Hidden</label>
      <input
        :id="`${idPrefix}-hidden-when`" class="form-control mono" v-model="field.hiddenWhen" type="text"
        :placeholder="field.hidden ? 'Always hidden' : 'Never hidden'" :aria-label="`Hidden when`"
      />
      <HelpTip
        :text="inRow
          ? 'A formula that decides instead of the tick box, over this row\'s fields and the questions people answer, such as `NOT(child)`. A hidden field saves only its default or calculation.'
          : 'A formula that decides instead of the tick box, over the other answers by their names, such as `NOT(hasChildren)` or `total < 100`. A hidden field saves only its default or calculation.'"
        label="Help for hidden when"
      />
    </div>
    <div v-if="field.type !== 'formula'" class="rule">
      <label class="check"><input class="form-check-input" type="checkbox" v-model="field.required" /> Required</label>
      <input
        :id="`${idPrefix}-required-when`" class="form-control mono" v-model="field.requiredWhen" type="text"
        :placeholder="field.required ? 'Always required' : 'Never required'" :aria-label="`Required when`"
      />
      <HelpTip text="A formula that decides instead of the tick box, such as `wantsCall`. A blank formula leaves the tick box in charge." label="Help for required when" />
    </div>
    <div class="rule">
      <select class="form-select width" :value="field.width ?? 0" aria-label="Width" @change="field.width = Number(($event.target as HTMLSelectElement).value) || undefined">
        <option v-for="w in widths" :key="w.value" :value="w.value">{{ w.label }}</option>
      </select>
      <label class="check"><input class="form-check-input" type="checkbox" v-model="field.newRow" /> Start a new row</label>
    </div>
  </div>
</template>

<style scoped>
.rules { display: flex; flex-wrap: wrap; gap: 8px 20px; align-items: center; }
.rule { display: flex; gap: 8px; align-items: center; flex: 1 1 260px; }
.rule .form-control { min-width: 120px; }
.width { width: auto; }
.check { display: flex; gap: 6px; align-items: center; color: var(--text); margin: 0; white-space: nowrap; font-size: 14px; }
.mono { font-family: var(--bs-font-monospace); }
</style>

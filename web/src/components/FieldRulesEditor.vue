<script setup lang="ts">
import { reactive, ref, useId, watch } from 'vue'
import Lightbox from './Lightbox.vue'
import type { FieldDef, FieldRules } from '../types'

// The form-builder controls for one field's rules, a line each: hidden,
// required, and its place on the page. Hidden and required are each No,
// Yes, or a formula that decides as the form is filled in; the formula is
// written in a box over the page. field is changed in place.
const props = defineProps<{ field: FieldRules & Pick<FieldDef, 'required' | 'type'>; idPrefix: string; inRow?: boolean }>()

type Rule = 'hidden' | 'required'
type Mode = 'no' | 'yes' | 'formula'
const whenOf = { hidden: 'hiddenWhen', required: 'requiredWhen' } as const

const modeOf = (rule: Rule): Mode =>
  props.field[whenOf[rule]]?.trim() ? 'formula' : props.field[rule] ? 'yes' : 'no'
// A formula being written is kept apart until saved, so the choice says
// Formula even while it is still blank.
const modes = reactive<Record<Rule, Mode>>({ hidden: modeOf('hidden'), required: modeOf('required') })
watch(() => [props.field, modeOf('hidden'), modeOf('required')], () => {
  modes.hidden = modeOf('hidden')
  modes.required = modeOf('required')
})

const editing = ref<Rule | null>(null)
const draft = ref('')
const draftId = useId()

function choose(rule: Rule, mode: Mode) {
  modes[rule] = mode
  if (mode === 'formula') return edit(rule)
  props.field[rule] = mode === 'yes'
  delete props.field[whenOf[rule]]
}
function edit(rule: Rule) {
  draft.value = props.field[whenOf[rule]] ?? ''
  editing.value = rule
}
function save() {
  const rule = editing.value!
  const text = draft.value.trim()
  props.field[rule] = false
  if (text) props.field[whenOf[rule]] = text
  else delete props.field[whenOf[rule]]
  modes[rule] = modeOf(rule)
  editing.value = null
}
function cancel() {
  const rule = editing.value!
  modes[rule] = modeOf(rule)
  editing.value = null
}

const help = (rule: Rule | null) => {
  const reads = props.inRow
    ? "this row's fields and the questions people answer, by their names"
    : 'the other answers, by their names'
  return rule === 'hidden'
    ? `True hides the field. The formula reads ${reads}, such as \`NOT(hasChildren)\` or \`total < 100\`. A hidden field saves only its default or calculation.`
    : `True makes the field required. The formula reads ${reads}, such as \`wantsCall\` or \`AND(member, age >= 18)\`.`
}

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
    <template v-for="rule in (['hidden', 'required'] as Rule[])" :key="rule">
      <div v-if="rule === 'hidden' || field.type !== 'formula'" class="rule">
        <label :for="`${idPrefix}-${rule}`">{{ rule === 'hidden' ? 'Hidden' : 'Required' }}</label>
        <select :id="`${idPrefix}-${rule}`" class="form-select" :value="modes[rule]" @change="choose(rule, ($event.target as HTMLSelectElement).value as Mode)">
          <option value="no">No</option>
          <option value="yes">Yes</option>
          <option value="formula">Formula</option>
        </select>
        <button v-if="modes[rule] === 'formula'" type="button" class="btn btn-outline-secondary formula" @click="edit(rule)">
          <code v-if="field[whenOf[rule]]">{{ field[whenOf[rule]] }}</code>
          <span v-else class="muted">Write the formula</span>
        </button>
      </div>
    </template>
    <div class="rule">
      <label :for="`${idPrefix}-width`">Width</label>
      <select :id="`${idPrefix}-width`" class="form-select" :value="field.width ?? 0" @change="field.width = Number(($event.target as HTMLSelectElement).value) || undefined">
        <option v-for="w in widths" :key="w.value" :value="w.value">{{ w.label }}</option>
      </select>
      <label class="check"><input class="form-check-input" type="checkbox" v-model="field.newRow" /> Start a new row</label>
    </div>

    <Lightbox :open="editing !== null" :title="editing === 'hidden' ? 'Hidden when' : 'Required when'" @close="cancel">
    <label :for="draftId" class="muted">{{ help(editing) }}</label>
    <textarea :id="draftId" v-model="draft" class="form-control mono" rows="5" spellcheck="false"></textarea>
    <template #footer>
      <button type="button" class="btn btn-outline-secondary" @click="cancel">Cancel</button>
      <button type="button" class="btn btn-primary" @click="save">Save formula</button>
    </template>
  </Lightbox>
  </div>
</template>

<style scoped>
.rules { display: flex; flex-direction: column; gap: 6px; }
.rule { display: grid; grid-template-columns: 70px 150px minmax(0, 1fr); gap: 8px; align-items: center; max-width: 720px; }
.rule > label { font-size: 14px; color: var(--text); margin: 0; }
.formula { text-align: left; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.formula code { color: inherit; }
.check { display: flex; gap: 6px; align-items: center; color: var(--text); margin: 0; white-space: nowrap; font-size: 14px; }
.mono { font-family: var(--bs-font-monospace); margin-top: 8px; }
</style>

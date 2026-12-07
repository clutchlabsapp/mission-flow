<script setup lang="ts">
import { computed, reactive, ref, useId, watch } from 'vue'
import FieldInput from './FieldInput.vue'
import Lightbox from './Lightbox.vue'
import HelpTip from './HelpTip.vue'
import { ENCRYPTABLE, type EncryptionStatus, type FieldDef, type FieldRules } from '../types'

// The form-builder controls for one field's rules, a line each: hidden,
// required, its default, whether it is encrypted, and its place on the page. Hidden and required are
// each No, Yes, or a formula that decides as the form is filled in. The
// default is none, a fixed value, or a calculation that follows the other
// answers until the field is touched. Formulas are written in a box over
// the page. field is changed in place.
// encryption is the server's key status; without a key, encryption cannot
// be switched on.
const props = defineProps<{
  field: FieldRules & FieldDef; idPrefix: string; inRow?: boolean; encryption?: EncryptionStatus | null
}>()

type Rule = 'hidden' | 'required'
type Mode = 'no' | 'yes' | 'formula'
type Editing = Rule | 'default'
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

// A default is none, a value, or a calculation. Choosing Value shows the
// box for it even before anything is typed.
type DefaultMode = 'none' | 'value' | 'formula'
const defaultModeOf = (): DefaultMode =>
  props.field.defaultFormula?.trim() ? 'formula'
    : props.field.defaultValue !== undefined && props.field.defaultValue !== null && props.field.defaultValue !== '' ? 'value' : 'none'
const defaultMode = ref<DefaultMode>(defaultModeOf())
watch(() => [props.field, !!props.field.defaultFormula?.trim()], () => { defaultMode.value = defaultModeOf() })
/** Calculations and repeating questions have nothing to default. */
const canDefault = computed(() => props.field.type !== 'formula' && props.field.type !== 'repeat')
const valueField = computed(() => ({ ...props.field, label: 'Default value', required: false, helpText: undefined }))

function chooseDefault(mode: DefaultMode) {
  defaultMode.value = mode
  if (mode === 'formula') return edit('default')
  delete props.field.defaultFormula
  if (mode === 'none') delete props.field.defaultValue
}

const canEncrypt = computed(() => ENCRYPTABLE.includes(props.field.type) || !!props.field.encrypted)
const noKey = computed(() => !props.field.encrypted && props.encryption?.configured === false)

const editing = ref<Editing | null>(null)
const draft = ref('')
const draftId = useId()

function choose(rule: Rule, mode: Mode) {
  modes[rule] = mode
  if (mode === 'formula') return edit(rule)
  props.field[rule] = mode === 'yes'
  delete props.field[whenOf[rule]]
}
function edit(rule: Editing) {
  draft.value = (rule === 'default' ? props.field.defaultFormula : props.field[whenOf[rule]]) ?? ''
  editing.value = rule
}
function save() {
  const rule = editing.value!
  const text = draft.value.trim()
  if (rule === 'default') {
    delete props.field.defaultValue
    if (text) props.field.defaultFormula = text
    else delete props.field.defaultFormula
    defaultMode.value = defaultModeOf()
    editing.value = null
    return
  }
  props.field[rule] = false
  if (text) props.field[whenOf[rule]] = text
  else delete props.field[whenOf[rule]]
  modes[rule] = modeOf(rule)
  editing.value = null
}
function cancel() {
  const rule = editing.value!
  if (rule === 'default') defaultMode.value = defaultModeOf()
  else modes[rule] = modeOf(rule)
  editing.value = null
}

const titles: Record<Editing, string> = { hidden: 'Hidden when', required: 'Required when', default: 'Default value' }
const help = (rule: Editing | null) => {
  const reads = props.inRow
    ? "this row's fields and the questions people answer, by their names"
    : 'the other answers, by their names'
  if (rule === 'default') {
    return `The field starts with what this works out, and follows the answers it reads until someone changes the field. The formula reads ${reads}, such as \`billingAddress\` or \`quantity * 5\`.`
  }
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
    <div v-if="canDefault" class="rule">
      <label :for="`${idPrefix}-default`">Default</label>
      <select :id="`${idPrefix}-default`" class="form-select" :value="defaultMode" @change="chooseDefault(($event.target as HTMLSelectElement).value as DefaultMode)">
        <option value="none">None</option>
        <option value="value">Value</option>
        <option value="formula">Calculation</option>
      </select>
      <div v-if="defaultMode === 'value'" class="default-value">
        <FieldInput :field="valueField" v-model="field.defaultValue" />
      </div>
      <button v-else-if="defaultMode === 'formula'" type="button" class="btn btn-outline-secondary formula" @click="edit('default')">
        <code v-if="field.defaultFormula">{{ field.defaultFormula }}</code>
        <span v-else class="muted">Write the calculation</span>
      </button>
    </div>
    <div v-if="canEncrypt" class="rule">
      <span class="label">Encrypted</span>
      <span class="check">
        <label class="check">
          <input class="form-check-input" type="checkbox" v-model="field.encrypted" :disabled="noKey" aria-label="Encrypted" />
          Store encrypted
        </label>
        <HelpTip
          text="Stores the answer encrypted with the server's ENCRYPTION_KEY, in the entry and the event feed, so a copy of the database alone does not reveal it. Administrators read entries as usual. Switching it on or off rewrites the entries already in when the form is saved."
          label="Help for Encrypted"
        />
      </span>
      <span v-if="noKey" class="muted">Set ENCRYPTION_KEY on the server (at least {{ encryption!.minimumKeyLength }} characters) and restart to use this.</span>
    </div>
    <div class="rule">
      <label :for="`${idPrefix}-width`">Width</label>
      <select :id="`${idPrefix}-width`" class="form-select" :value="field.width ?? 0" @change="field.width = Number(($event.target as HTMLSelectElement).value) || undefined">
        <option v-for="w in widths" :key="w.value" :value="w.value">{{ w.label }}</option>
      </select>
      <label class="check new-row"><input class="form-check-input" type="checkbox" v-model="field.newRow" /> Start a new row</label>
    </div>

    <Lightbox :open="editing !== null" :title="editing ? titles[editing] : ''" @close="cancel">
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
.rule > label, .rule > .label { font-size: 14px; color: var(--text); margin: 0; }
.formula { text-align: left; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.formula code { color: inherit; }
.check { display: flex; gap: 6px; align-items: center; color: var(--text); margin: 0; white-space: nowrap; font-size: 14px; }
/* Where the rules are narrow, as on a phone, the tick box goes under the
   width rather than push the page wider; its words wrap if need be. */
.rules { container-type: inline-size; }
.new-row { white-space: normal; min-width: 0; }
@container (max-width: 400px) {
  .new-row { grid-column: 2 / -1; }
}
.mono { font-family: var(--bs-font-monospace); margin-top: 8px; }
/* The line's own label names the value, so the input's is for screen readers only. */
.default-value :deep(.field) { margin: 0; }
.default-value :deep(.field > label) { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
</style>

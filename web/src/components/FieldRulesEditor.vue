<script setup lang="ts">
import { computed, reactive, ref, useId, watch } from 'vue'
import FieldInput from './FieldInput.vue'
import Lightbox from './Lightbox.vue'
import HelpTip from './HelpTip.vue'
import { ENCRYPTABLE, type EncryptionStatus, type FieldDef, type FieldRules } from '../types'
import { t } from '../i18n'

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
const valueField = computed(() => ({ ...props.field, label: t('fieldRulesEditor.defaultValue'), required: false, helpText: undefined }))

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

const titles: Record<Editing, string> = { hidden: t('fieldRulesEditor.hiddenWhen'), required: t('fieldRulesEditor.requiredWhen'), default: t('fieldRulesEditor.defaultValue') }
const help = (rule: Editing | null) => {
  const reads = props.inRow
    ? t('fieldRulesEditor.thisRowsFieldsAnd')
    : t('fieldRulesEditor.theOtherAnswersBy')
  if (rule === 'default') {
    return t('fieldRulesEditor.theFieldStartsWith', { reads })
  }
  return rule === 'hidden'
    ? t('fieldRulesEditor.trueHidesTheField', { reads })
    : t('fieldRulesEditor.trueMakesTheField', { reads })
}

const widths = [
  { value: 0, label: t('fieldRulesEditor.wholeRow') },
  { value: 9, label: t('fieldRulesEditor.threeQuarters') },
  { value: 8, label: t('fieldRulesEditor.twoThirds') },
  { value: 6, label: t('fieldRulesEditor.half') },
  { value: 4, label: t('fieldRulesEditor.aThird') },
  { value: 3, label: t('fieldRulesEditor.aQuarter') },
]
</script>

<template>
  <div class="rules">
    <template v-for="rule in (['hidden', 'required'] as Rule[])" :key="rule">
      <div v-if="rule === 'hidden' || field.type !== 'formula'" class="rule">
        <label :for="`${idPrefix}-${rule}`">{{ rule === 'hidden' ? t('fieldRulesEditor.hidden') : t('fieldRulesEditor.required') }}</label>
        <select :id="`${idPrefix}-${rule}`" class="form-select" :value="modes[rule]" @change="choose(rule, ($event.target as HTMLSelectElement).value as Mode)">
          <option value="no">{{ t('fieldRulesEditor.no') }}</option>
          <option value="yes">{{ t('fieldRulesEditor.yes') }}</option>
          <option value="formula">{{ t('fieldRulesEditor.formula') }}</option>
        </select>
        <button v-if="modes[rule] === 'formula'" type="button" class="btn btn-outline-secondary formula" @click="edit(rule)">
          <code v-if="field[whenOf[rule]]">{{ field[whenOf[rule]] }}</code>
          <span v-else class="muted">{{ t('fieldRulesEditor.writeTheFormula') }}</span>
        </button>
      </div>
    </template>
    <div v-if="canDefault" class="rule">
      <label :for="`${idPrefix}-default`">{{ t('fieldRulesEditor.default') }}</label>
      <select :id="`${idPrefix}-default`" class="form-select" :value="defaultMode" @change="chooseDefault(($event.target as HTMLSelectElement).value as DefaultMode)">
        <option value="none">{{ t('fieldRulesEditor.none') }}</option>
        <option value="value">{{ t('fieldRulesEditor.value') }}</option>
        <option value="formula">{{ t('fieldRulesEditor.calculation') }}</option>
      </select>
      <div v-if="defaultMode === 'value'" class="default-value">
        <FieldInput :field="valueField" v-model="field.defaultValue" />
      </div>
      <button v-else-if="defaultMode === 'formula'" type="button" class="btn btn-outline-secondary formula" @click="edit('default')">
        <code v-if="field.defaultFormula">{{ field.defaultFormula }}</code>
        <span v-else class="muted">{{ t('fieldRulesEditor.writeTheCalculation') }}</span>
      </button>
    </div>
    <div v-if="canEncrypt" class="rule">
      <span class="label">{{ t('fieldRulesEditor.encrypted') }}</span>
      <span class="check">
        <label class="check">
          <input class="form-check-input" type="checkbox" v-model="field.encrypted" :disabled="noKey" :aria-label="t('fieldRulesEditor.encrypted')" />
          {{ t('fieldRulesEditor.storeEncrypted') }}
        </label>
        <HelpTip
          :text="t('fieldRulesEditor.storesTheAnswerEncrypted')"
          :label="t('fieldRulesEditor.helpForEncrypted')"
        />
      </span>
      <span v-if="noKey" class="muted">{{ t('fieldRulesEditor.setEncryptionKeyOn', { minimumKeyLength: encryption!.minimumKeyLength }) }}</span>
    </div>
    <div class="rule">
      <label :for="`${idPrefix}-width`">{{ t('fieldRulesEditor.width') }}</label>
      <select :id="`${idPrefix}-width`" class="form-select" :value="field.width ?? 0" @change="field.width = Number(($event.target as HTMLSelectElement).value) || undefined">
        <option v-for="w in widths" :key="w.value" :value="w.value">{{ w.label }}</option>
      </select>
      <label class="check new-row"><input class="form-check-input" type="checkbox" v-model="field.newRow" /> {{ t('fieldRulesEditor.startANewRow') }}</label>
    </div>

    <Lightbox :open="editing !== null" :title="editing ? titles[editing] : ''" @close="cancel">
    <label :for="draftId" class="muted">{{ help(editing) }}</label>
    <textarea :id="draftId" v-model="draft" class="form-control mono" rows="5" spellcheck="false"></textarea>
    <template #footer>
      <button type="button" class="btn btn-outline-secondary" @click="cancel">{{ t('fieldRulesEditor.cancel') }}</button>
      <button type="button" class="btn btn-primary" @click="save">{{ t('fieldRulesEditor.saveFormula') }}</button>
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

import type { FieldDef, FieldRules, FormColumn, FormQuestion } from './types'
import { evaluate, truthy } from './formula/formula.ts'
import { boolValue, displayString, doubleValue, isBlank, parseDate, roundHalfAway, trimSpace, type Value } from './formula/values.ts'
import { asMoment } from './zone.ts'

export type { FormQuestion }

export interface PublicForm {
  title: string
  description?: string
  submitLabel?: string
  sections: { label?: string; fields: FormQuestion[] }[]
  /** What the person will pay once the entry is saved. */
  payment?: { currency: string; amount?: string; amountQuestion?: string; minimum?: string; maximum?: string; description: string }
}

/** How a form's payment went, for the person who paid. */
export interface PaymentStatus {
  status: 'created' | 'pending' | 'completed' | 'failed' | 'cancelled' | 'expired' | 'mismatch' | 'refunded'
  amount: string
  currency: string
  description: string
  redirectUrl?: string
  message?: string
}

// This mirrors the server's internal/forms/entry.go and calculate.go, so
// what a person sees is what is saved. Each field is shown unless hidden, by
// its tick box or by its hidden-when formula, which overrides the tick box.
// A shown field holds what was entered, blank included, or its default
// until anything is; a hidden one holds only its default. A default can be
// a formula over the other answers, followed until the field is touched. Calculations are
// always worked out. Hiding and defaults can change what other formulas
// see, so it repeats until nothing changes; rows work the same way inside
// each row.
//
// A link can prefill the form (see Prefill). A prefilled value takes the
// place of its field's default, so a hidden field holds it too; prefilled
// rows are a repeating question's rows until others are entered.
//
// Formulas can read fields of the record picked in a lookup, as
// product.price, when the lookup lets them (see Related). Rows read their
// own lookups and the form's.

/** A question or column the form works out, such as a total. */
export const isCalculated = (field: FieldDef | FormQuestion) => field.type === 'formula'

/** An answer as the server reads it, or blank if it does not fit or is
 *  empty. */
function typed(value: unknown, field: FieldDef | FormQuestion): Value {
  const result = typedAs(value, field)
  return isBlank(result) ? null : result
}

function typedAs(value: unknown, field: FieldDef | FormQuestion): Value {
  if (value === null || value === undefined) return null
  switch (field.type) {
    case 'number':
    case 'currency':
    case 'percent': {
      const n = doubleValue(value)
      return n === null || !Number.isFinite(n) ? null : n
    }
    case 'checkbox':
      return boolValue(value) ?? false
    case 'email': {
      const text = trimSpace(String(value))
      return text === '' ? null : text.toLowerCase()
    }
    case 'picklist':
      return value === '' ? null : (value as Value)
    case 'datetime':
      return value === '' ? null : asMoment(String(value))
    case 'reference': {
      const id = trimSpace(String(value))
      return id === '' ? null : id.toUpperCase()
    }
    case 'repeat':
    case 'formula':
      return null
  }
  return value as Value
}

type Rules = FieldDef & FieldRules

/** A value as the field holds it, as the server's Coerce gives it. */
function fit(value: Value, field: FieldDef | FormQuestion): Value {
  if (value === null) return null
  switch (field.type) {
    case 'number': case 'currency': case 'percent': case 'checkbox':
      return typed(value, field)
    case 'date':
      return settle(value, { ...(field as FieldDef), formulaReturnType: 'date' })
  }
  return typed(displayString(value), field)
}

/** The field's default: fixed, or worked out from fields, the answers as
 *  they stand. One that fails or does not fit is blank. */
function defaultOf(field: Rules | FormQuestion, fields: Record<string, Value>): Value {
  if (!field.defaultFormula) return typed(field.defaultValue, field)
  try {
    return fit(evaluate(field.defaultFormula, { fields }), field)
  } catch {
    return null
  }
}

/** Whether anything was sent for the field, blank included; a field never
 *  touched has nothing. */
export const sent = (raw: Record<string, unknown>, name: string) =>
  Object.prototype.hasOwnProperty.call(raw, name) && raw[name] !== undefined

/** What was sent for a field, or its default when nothing was: a field
 *  cleared on purpose stays blank. */
const answerOf = (raw: Record<string, unknown>, given: Record<string, Value>, field: Rules | FormQuestion, fields: Record<string, Value>): Value =>
  sent(raw, field.apiName) ? given[field.apiName] : defaultOf(field, fields)

/** What a link fills a form in with: answers by question name, and for a
 *  repeating question a list of rows of answers by row field name. */
export type Prefill = Record<string, unknown>

const isRow = (item: unknown): item is Record<string, unknown> =>
  item !== null && typeof item === 'object' && !Array.isArray(item)

/** Each prefilled answer that fits its question. Calculations and repeating
 *  questions are left out, and so is anything blank or of the wrong kind,
 *  so the field keeps its own default. */
function prefilledOf(questions: FormQuestion[], prefill: Prefill): Record<string, Value> {
  const out: Record<string, Value> = {}
  for (const q of questions) {
    if (isCalculated(q) || q.type === 'repeat') continue
    const value = typed(prefill[q.apiName], q)
    if (value !== null) out[q.apiName] = value
  }
  return out
}

/** A repeating question's prefilled rows, or null when there are none or
 *  they are not a list of sets of answers. */
export function prefilledRows(prefill: Prefill, question: string): Record<string, unknown>[] | null {
  const list = prefill[question]
  return Array.isArray(list) && list.every(isRow) ? (list as Record<string, unknown>[]) : null
}

/** Reads the prefill a form's link carries, as JSON under entry; anything
 *  that is not a JSON object is no prefill. */
export function readPrefill(entry: unknown): Prefill {
  if (typeof entry !== 'string' || !entry) return {}
  try {
    const parsed: unknown = JSON.parse(entry)
    return isRow(parsed) ? parsed : {}
  } catch {
    return {}
  }
}

/** What lookups let formulas read of the records picked, by record id, as
 *  the lookup's choices sent it. */
export type Related = Record<string, Record<string, unknown>>

interface Reaching { name: string; fields: string[] }

const reachingOf = (field: FormQuestion | FormColumn): Reaching[] =>
  field.type === 'reference' && field.lookup?.expose?.length ? [{ name: field.apiName, fields: field.lookup.expose }] : []
const topReaching = (questions: FormQuestion[]) => questions.flatMap(reachingOf)
const rowReaching = (q: FormQuestion) => (q.fields ?? []).flatMap(reachingOf)

/** Adds to fields what each lookup lets formulas read of the record picked
 *  in it, as lookup.field; blank when none is picked or it is not known. */
function reach(fields: Record<string, Value>, lookups: Reaching[], related: Related) {
  for (const l of lookups) {
    const id = fields[l.name]
    const record = typeof id === 'string' && id ? related[id] : undefined
    for (const name of l.fields) fields[`${l.name}.${name}`] = (record?.[name] ?? null) as Value
  }
}

/** Drops what a form's lookup lets formulas read where a row field of the
 *  same name hides it. */
function unshadow(fields: Record<string, Value>, name: string) {
  for (const key of Object.keys(fields)) if (key.startsWith(`${name}.`)) delete fields[key]
}

/** The lookups whose picked records a form's formulas read, by question, or
 *  rows.field for a row field; for fetching what they let formulas read. */
export function reachingLookups(questions: FormQuestion[]): { question: string; row?: string; field: string; reads: string[] }[] {
  const out: { question: string; row?: string; field: string; reads: string[] }[] = []
  for (const q of questions) {
    for (const l of reachingOf(q)) out.push({ question: q.apiName, field: q.apiName, reads: l.fields })
    for (const c of q.fields ?? []) {
      for (const l of reachingOf(c)) out.push({ question: `${q.apiName}.${c.apiName}`, row: q.apiName, field: c.apiName, reads: l.fields })
    }
  }
  return out
}

/** Hiding fields and working out defaults can each change what the next
 *  round sees. */
const rounds = (fields: number) => 2 * fields + 2
const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b)

const notBlank = (value: Value) => value !== false && !isBlank(value)

/** A tick box a formula can override: with no formula, or one that fails,
 *  the tick box stands. */
function decide(ticked: boolean | undefined, when: string | undefined, fields: Record<string, Value>): boolean {
  if (!when || !when.trim()) return !!ticked
  try {
    return truthy(evaluate(when, { fields }))
  } catch {
    return !!ticked
  }
}

/** A calculation's result in its kind of answer, as the server keeps it;
 *  one that does not fit is blank. */
function settle(value: Value, field: FieldDef): Value {
  if (value === null) return null
  switch (field.formulaReturnType ?? 'number') {
    case 'number': case 'currency': case 'percent': {
      let n = doubleValue(value)
      if (n === null || !Number.isFinite(n)) return null
      if (field.scale != null) {
        const factor = 10 ** field.scale
        n = roundHalfAway(n * factor) / factor
      }
      return n
    }
    case 'checkbox':
      return boolValue(value) ?? false
    case 'date': {
      const day = [...displayString(value)].slice(0, 10).join('')
      return /^\d{4}-\d{2}-\d{2}$/.test(day) && parseDate(day) !== null ? day : null
    }
  }
  return displayString(value)
}

function work1(field: FieldDef, fields: Record<string, Value>): Value {
  if (!field.formula) return null
  try {
    return settle(evaluate(field.formula, { fields }), field)
  } catch {
    return null
  }
}

/** The answers to the questions people answer, leaving out calculations. */
function answeredOnly(questions: FormQuestion[], answers: Record<string, Value>): Record<string, Value> {
  const answered: Record<string, Value> = {}
  for (const q of questions) if (!isCalculated(q)) answered[q.apiName] = answers[q.apiName] ?? null
  return answered
}

/** answeredOnly with what the lookup questions let formulas read. */
function answeredWith(questions: FormQuestion[], answers: Record<string, Value>, related: Related): Record<string, Value> {
  const answered = answeredOnly(questions, answers)
  reach(answered, topReaching(questions), related)
  return answered
}

/** What a row's formulas read: the questions people answer, apart from the
 *  repeating question itself, with what their lookups let formulas read;
 *  and the row's own columns, with what its lookups do. A row field hides a
 *  question of the same name. */
function rowFields(q: FormQuestion, row: Record<string, Value>, answered: Record<string, Value>, related: Related): Record<string, Value> {
  const fields: Record<string, Value> = { ...answered }
  delete fields[q.apiName]
  unshadow(fields, q.apiName)
  for (const column of q.fields ?? []) {
    unshadow(fields, column.apiName)
    fields[column.apiName] = row[column.apiName] ?? null
  }
  reach(fields, rowReaching(q), related)
  return fields
}

/** One row with its calculated columns worked out in order. */
function calculateRow(q: FormQuestion, row: Record<string, Value>, answered: Record<string, Value>, related: Related): Record<string, Value> {
  const fields = rowFields(q, row, answered, related)
  const out: Record<string, Value> = {}
  for (const column of q.fields ?? []) {
    const v = row[column.apiName]
    if (!isCalculated(column) && v !== null && v !== undefined) out[column.apiName] = v
  }
  for (const column of q.fields ?? []) {
    if (!isCalculated(column)) continue
    const v = work1(column, fields)
    fields[column.apiName] = v
    if (v !== null) out[column.apiName] = v
  }
  return out
}

/**
 * calculate is the answers with every calculation worked out, as the
 * server's Calculate does: each row's calculated columns, then the
 * calculated questions in order.
 */
export function calculate(questions: FormQuestion[], answers: Record<string, Value>, related: Related = {}): Record<string, Value> {
  const result: Record<string, Value> = {}
  const answered = answeredWith(questions, answers, related)
  for (const q of questions) result[q.apiName] = answers[q.apiName] ?? null
  reach(result, topReaching(questions), related)
  for (const q of questions) {
    const list = answers[q.apiName]
    if (q.type === 'repeat' && Array.isArray(list) && (q.fields ?? []).some(isCalculated)) {
      result[q.apiName] = list.map((row) =>
        calculateRow(q, row !== null && typeof row === 'object' && !Array.isArray(row) ? row : {}, answered, related))
    }
  }
  for (const q of questions) if (isCalculated(q)) result[q.apiName] = work1(q as FieldDef, result)
  return result
}

export interface WorkedRow {
  visible: Set<string>
  required: Set<string>
  values: Record<string, Value>
  /** Nothing typed into it; it is not kept. */
  blank: boolean
}

export interface Worked {
  visible: Set<string>
  required: Set<string>
  /** Each question's value as it would be saved. */
  values: Record<string, Value>
  /** Every row of each repeating question, in order, blank ones included. */
  rows: Record<string, WorkedRow[]>
}

function workRow(q: FormQuestion, raw: Record<string, unknown>, answered: Record<string, Value>, related: Related): WorkedRow {
  const columns = q.fields ?? []
  const given: Record<string, Value> = {}
  const visible = new Set(columns.filter((c) => !c.hidden).map((c) => c.apiName))
  let blank = true
  for (const column of columns) {
    if (isCalculated(column)) continue
    given[column.apiName] = typed(raw[column.apiName], column)
    if (notBlank(given[column.apiName])) blank = false
  }
  let values: Record<string, Value> = {}
  for (let round = 0; round < rounds(columns.length); round++) {
    const before = values
    const seen = rowFields(q, before, answered, related)
    const row: Record<string, Value> = {}
    for (const column of columns) {
      if (isCalculated(column)) continue
      row[column.apiName] = visible.has(column.apiName) ? answerOf(raw, given, column, seen) : defaultOf(column, seen)
    }
    values = calculateRow(q, row, answered, related)
    const fields = rowFields(q, values, answered, related)
    let changed = !same(before, values)
    for (const column of columns) {
      const shown = !decide(column.hidden, column.hiddenWhen, fields)
      if (shown !== visible.has(column.apiName)) {
        shown ? visible.add(column.apiName) : visible.delete(column.apiName)
        changed = true
      }
    }
    if (!changed) break
  }
  const fields = rowFields(q, values, answered, related)
  const required = new Set(columns
    .filter((c) => visible.has(c.apiName) && !isCalculated(c) && decide(c.required, c.requiredWhen, fields))
    .map((c) => c.apiName))
  return { visible, required, values, blank }
}

/** workForm works the answers so far through, as the server will, reading
 *  what lookups let formulas read from related. */
export function workForm(questions: FormQuestion[], input: Record<string, unknown>, prefill: Prefill = {}, related: Related = {}): Worked {
  const prefilled = prefilledOf(questions, prefill)
  const start = (q: FormQuestion, fields: Record<string, Value>): Value =>
    Object.prototype.hasOwnProperty.call(prefilled, q.apiName) ? prefilled[q.apiName] : defaultOf(q, fields)
  const given: Record<string, Value> = {}
  for (const q of questions) given[q.apiName] = typed(input[q.apiName], q)
  const visible = new Set(questions.filter((q) => !q.hidden).map((q) => q.apiName))
  const rows: Record<string, WorkedRow[]> = {}
  let values: Record<string, Value> = {}
  for (let round = 0; round < rounds(questions.length); round++) {
    const before = values
    const answers: Record<string, Value> = {}
    for (const q of questions) {
      if (isCalculated(q) || q.type === 'repeat') continue
      answers[q.apiName] = visible.has(q.apiName) && sent(input, q.apiName) ? given[q.apiName] : start(q, before)
    }
    for (const q of questions) {
      if (q.type !== 'repeat') continue
      const raw = sent(input, q.apiName) ? input[q.apiName] : prefilledRows(prefill, q.apiName)
      const list = Array.isArray(raw) ? (raw as unknown[]) : []
      const answered = answeredWith(questions, answers, related)
      rows[q.apiName] = list.map((item) =>
        workRow(q, item !== null && typeof item === 'object' ? (item as Record<string, unknown>) : {}, answered, related))
      const kept = rows[q.apiName].filter((r) => !r.blank).map((r) => r.values)
      answers[q.apiName] = visible.has(q.apiName) && kept.length ? kept : null
    }
    values = calculate(questions, answers, related)
    let changed = !same(before, values)
    for (const q of questions) {
      const shown = !decide(q.hidden, q.hiddenWhen, values)
      if (shown !== visible.has(q.apiName)) {
        shown ? visible.add(q.apiName) : visible.delete(q.apiName)
        changed = true
      }
    }
    if (!changed) break
  }
  const required = new Set(questions
    .filter((q) => visible.has(q.apiName) && !isCalculated(q) && decide(q.required, q.requiredWhen, values))
    .map((q) => q.apiName))
  return { visible, required, values, rows }
}

/** visibleQuestions is which questions are shown, given the answers so far. */
export function visibleQuestions(questions: FormQuestion[], input: Record<string, unknown>): Set<string> {
  return workForm(questions, input).visible
}

/**
 * shownValues is what the form shows: the person's own answers, with the
 * calculations filled in, and each field left blank showing its default.
 * Rows keep their places, blank ones too, so each row shows its own.
 */
export function shownValues(questions: FormQuestion[], input: Record<string, unknown>, worked: Worked): Record<string, unknown> {
  const shown: Record<string, unknown> = { ...input }
  for (const q of questions) {
    if (isCalculated(q)) shown[q.apiName] = worked.values[q.apiName]
    else if (q.type !== 'repeat') {
      if (!sent(input, q.apiName) && worked.values[q.apiName] != null) shown[q.apiName] = worked.values[q.apiName]
    } else if (q.type === 'repeat' && Array.isArray(input[q.apiName])) {
      const raw = input[q.apiName] as Record<string, unknown>[]
      shown[q.apiName] = raw.map((row, i) => {
        const out: Record<string, unknown> = { ...row }
        for (const column of q.fields ?? []) {
          const value = worked.rows[q.apiName]?.[i]?.values[column.apiName] ?? null
          if (isCalculated(column) || (!sent(row ?? {}, column.apiName) && value !== null)) out[column.apiName] = value
        }
        return out
      })
    }
  }
  return shown
}

/** The grid columns a field spans, of twelve. */
export const span = (rules: FieldRules) => (rules.width && rules.width > 0 && rules.width < 12 ? rules.width : 12)

export type { FormColumn }

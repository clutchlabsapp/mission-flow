import type { FieldDef, FieldRules, FormColumn, FormQuestion } from './types'
import { evaluate, truthy } from './formula/formula.ts'
import { boolValue, displayString, doubleValue, isBlank, parseDate, roundHalfAway, trimSpace, type Value } from './formula/values.ts'

export type { FormQuestion }

export interface PublicForm {
  title: string
  description?: string
  submitLabel?: string
  sections: { label?: string; fields: FormQuestion[] }[]
}

// This mirrors the server's internal/forms/entry.go and calculate.go, so
// what a person sees is what is saved. Each field is shown unless hidden, by
// its tick box or by its hidden-when formula, which overrides the tick box.
// A shown field holds what was typed, or its default when left blank; a
// hidden one holds only its default. Calculations are always worked out.
// Hiding can change what other formulas see, so it repeats until nothing
// changes; rows work the same way inside each row.

/** A question or column the form works out, such as a total. */
export const isCalculated = (field: FieldDef | FormQuestion) => field.type === 'formula'

/** An answer as the server reads it, or blank if it does not fit. */
function typed(value: unknown, field: FieldDef | FormQuestion): Value {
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

const orDefault = (value: Value, field: FieldDef | FormQuestion): Value =>
  isBlank(value) ? typed(field.defaultValue, field) : value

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

/** What a row's formulas read: the questions people answer, apart from the
 *  repeating question itself, and the row's own columns. */
function rowFields(q: FormQuestion, row: Record<string, Value>, answered: Record<string, Value>): Record<string, Value> {
  const fields: Record<string, Value> = { ...answered }
  delete fields[q.apiName]
  for (const column of q.fields ?? []) fields[column.apiName] = row[column.apiName] ?? null
  return fields
}

/** One row with its calculated columns worked out in order. */
function calculateRow(q: FormQuestion, row: Record<string, Value>, answered: Record<string, Value>): Record<string, Value> {
  const fields = rowFields(q, row, answered)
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
export function calculate(questions: FormQuestion[], answers: Record<string, Value>): Record<string, Value> {
  const result: Record<string, Value> = {}
  const answered = answeredOnly(questions, answers)
  for (const q of questions) result[q.apiName] = answers[q.apiName] ?? null
  for (const q of questions) {
    const list = answers[q.apiName]
    if (q.type === 'repeat' && Array.isArray(list) && (q.fields ?? []).some(isCalculated)) {
      result[q.apiName] = list.map((row) =>
        calculateRow(q, row !== null && typeof row === 'object' && !Array.isArray(row) ? row : {}, answered))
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

function workRow(q: FormQuestion, raw: Record<string, unknown>, answered: Record<string, Value>): WorkedRow {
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
  for (let round = 0; round <= columns.length; round++) {
    const row: Record<string, Value> = {}
    for (const column of columns) {
      if (isCalculated(column)) continue
      row[column.apiName] = visible.has(column.apiName) ? orDefault(given[column.apiName], column) : typed(column.defaultValue, column)
    }
    values = calculateRow(q, row, answered)
    const fields = rowFields(q, values, answered)
    let changed = false
    for (const column of columns) {
      const shown = !decide(column.hidden, column.hiddenWhen, fields)
      if (shown !== visible.has(column.apiName)) {
        shown ? visible.add(column.apiName) : visible.delete(column.apiName)
        changed = true
      }
    }
    if (!changed) break
  }
  const fields = rowFields(q, values, answered)
  const required = new Set(columns
    .filter((c) => visible.has(c.apiName) && !isCalculated(c) && decide(c.required, c.requiredWhen, fields))
    .map((c) => c.apiName))
  return { visible, required, values, blank }
}

/** workForm works the answers so far through, as the server will. */
export function workForm(questions: FormQuestion[], input: Record<string, unknown>): Worked {
  const given: Record<string, Value> = {}
  for (const q of questions) given[q.apiName] = typed(input[q.apiName], q)
  const visible = new Set(questions.filter((q) => !q.hidden).map((q) => q.apiName))
  const rows: Record<string, WorkedRow[]> = {}
  let values: Record<string, Value> = {}
  for (let round = 0; round <= questions.length; round++) {
    const answers: Record<string, Value> = {}
    for (const q of questions) {
      if (isCalculated(q) || q.type === 'repeat') continue
      answers[q.apiName] = visible.has(q.apiName) ? orDefault(given[q.apiName], q) : typed(q.defaultValue, q)
    }
    for (const q of questions) {
      if (q.type !== 'repeat') continue
      const list = Array.isArray(input[q.apiName]) ? (input[q.apiName] as unknown[]) : []
      const answered = answeredOnly(questions, answers)
      rows[q.apiName] = list.map((item) =>
        workRow(q, item !== null && typeof item === 'object' ? (item as Record<string, unknown>) : {}, answered))
      const kept = rows[q.apiName].filter((r) => !r.blank).map((r) => r.values)
      answers[q.apiName] = visible.has(q.apiName) && kept.length ? kept : null
    }
    values = calculate(questions, answers)
    let changed = false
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
 * calculations filled in. Rows keep their places, blank ones too, so each
 * row shows its own calculated columns.
 */
export function shownValues(questions: FormQuestion[], input: Record<string, unknown>, worked: Worked): Record<string, unknown> {
  const shown: Record<string, unknown> = { ...input }
  for (const q of questions) {
    if (isCalculated(q)) shown[q.apiName] = worked.values[q.apiName]
    else if (q.type === 'repeat' && Array.isArray(input[q.apiName]) && (q.fields ?? []).some(isCalculated)) {
      const raw = input[q.apiName] as Record<string, unknown>[]
      shown[q.apiName] = raw.map((row, i) => {
        const out: Record<string, unknown> = { ...row }
        for (const column of q.fields ?? []) {
          if (isCalculated(column)) out[column.apiName] = worked.rows[q.apiName]?.[i]?.values[column.apiName] ?? null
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

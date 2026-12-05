import type { FieldDef, FormQuestion } from './types'
import { evaluate, truthy } from './formula/formula.ts'
import { boolValue, displayString, doubleValue, isBlank, parseDate, roundHalfAway, trimSpace, type Value } from './formula/values.ts'

export type { FormQuestion }

export interface PublicForm {
  title: string
  description?: string
  submitLabel?: string
  sections: { label?: string; fields: FormQuestion[] }[]
}

/** A question or column the form works out, such as a total. */
export const isCalculated = (field: FieldDef) => field.type === 'formula'

/** A repeating answer's rows as the server keeps them: each column read as
 *  its field, calculations left to be worked out, blank rows dropped. */
function rows(value: unknown, field: FieldDef, dropBlank: boolean): Value {
  if (!Array.isArray(value)) return null
  const out: Value[] = []
  for (const item of value) {
    const row: Record<string, Value> = {}
    const source = item !== null && typeof item === 'object' ? (item as Record<string, unknown>) : {}
    for (const column of field.fields ?? []) {
      if (isCalculated(column)) continue
      const v = answer(source[column.apiName], column)
      if (v !== null) row[column.apiName] = v
    }
    if (dropBlank && Object.values(row).every((v) => v === false || isBlank(v))) continue
    out.push(row)
  }
  return dropBlank && out.length === 0 ? null : out
}

/** An answer as the server reads it before testing a condition. */
function answer(value: unknown, field: FieldDef): Value {
  if (value === null || value === undefined) return null
  switch (field.type) {
    case 'repeat':
      return rows(value, field, true)
    case 'formula':
      return null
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
  }
  return value as Value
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

function work(field: FieldDef, fields: Record<string, Value>): Value {
  if (!field.formula) return null
  try {
    return settle(evaluate(field.formula, { fields }), field)
  } catch {
    return null
  }
}

/** One row with its calculated columns worked out from the row and the
 *  answers people gave. */
function calculateRow(field: FieldDef, row: Value, answered: Record<string, Value>): Record<string, Value> {
  const source = row !== null && typeof row === 'object' && !Array.isArray(row) ? row : {}
  const fields: Record<string, Value> = { ...answered }
  delete fields[field.apiName]
  const out: Record<string, Value> = {}
  for (const column of field.fields ?? []) {
    fields[column.apiName] = source[column.apiName] ?? null
    if (!isCalculated(column) && Object.hasOwn(source, column.apiName)) out[column.apiName] = source[column.apiName]
  }
  for (const column of field.fields ?? []) {
    if (!isCalculated(column)) continue
    const v = work(column, fields)
    fields[column.apiName] = v
    if (v !== null) out[column.apiName] = v
  }
  return out
}

/**
 * calculate is the answers with every calculation worked out, as the
 * server's Calculate does: each row's calculated columns, then the
 * calculated questions in order. answers holds each question's answer as
 * the server reads it, blank when not asked.
 */
export function calculate(questions: FormQuestion[], answers: Record<string, Value>): Record<string, Value> {
  const result: Record<string, Value> = {}
  const answered: Record<string, Value> = {}
  for (const q of questions) {
    result[q.apiName] = answers[q.apiName] ?? null
    if (!isCalculated(q)) answered[q.apiName] = answers[q.apiName] ?? null
  }
  for (const q of questions) {
    const list = answers[q.apiName]
    if (q.type === 'repeat' && Array.isArray(list) && (q.fields ?? []).some(isCalculated)) {
      result[q.apiName] = list.map((row) => calculateRow(q, row, answered))
    }
  }
  for (const q of questions) if (isCalculated(q)) result[q.apiName] = work(q, result)
  return result
}

/**
 * shownValues is what the form shows: the person's own answers, with the
 * calculations filled in. Rows keep their places, blank ones too, so each
 * row shows its own calculated columns.
 */
export function shownValues(questions: FormQuestion[], values: Record<string, unknown>, visible: Set<string>): Record<string, unknown> {
  const answers: Record<string, Value> = {}
  for (const q of questions) answers[q.apiName] = visible.has(q.apiName) ? answer(values[q.apiName], q) : null
  const worked = calculate(questions, answers)
  const answered: Record<string, Value> = {}
  for (const q of questions) if (!isCalculated(q)) answered[q.apiName] = answers[q.apiName]
  const shown: Record<string, unknown> = { ...values }
  for (const q of questions) {
    if (isCalculated(q)) shown[q.apiName] = worked[q.apiName]
    else if (q.type === 'repeat' && Array.isArray(values[q.apiName]) && (q.fields ?? []).some(isCalculated)) {
      const raw = values[q.apiName] as Record<string, unknown>[]
      const read = rows(raw, q, false) as Value[]
      shown[q.apiName] = raw.map((row, i) => {
        const worked = calculateRow(q, read[i], answered)
        const out: Record<string, unknown> = { ...row }
        for (const column of q.fields ?? []) if (isCalculated(column)) out[column.apiName] = worked[column.apiName] ?? null
        return out
      })
    }
  }
  return shown
}

/**
 * visibleQuestions is which questions are asked, given the answers so far,
 * worked out as the server does: a hidden question's answer counts as
 * blank, which can hide more, so it repeats until nothing changes.
 * Conditions see the calculations. A condition that fails hides its
 * question.
 */
export function visibleQuestions(questions: FormQuestion[], values: Record<string, unknown>): Set<string> {
  const answers: Record<string, Value> = {}
  for (const q of questions) answers[q.apiName] = answer(values[q.apiName], q)
  const visible = new Set(questions.map((q) => q.apiName))
  for (let round = 0; round <= questions.length; round++) {
    const shown: Record<string, Value> = {}
    for (const q of questions) shown[q.apiName] = visible.has(q.apiName) ? answers[q.apiName] : null
    const fields = calculate(questions, shown)
    let changed = false
    for (const q of questions) {
      let shown = true
      if (q.showWhen) {
        try {
          shown = truthy(evaluate(q.showWhen, { fields }))
        } catch {
          shown = false
        }
      }
      if (shown !== visible.has(q.apiName)) {
        shown ? visible.add(q.apiName) : visible.delete(q.apiName)
        changed = true
      }
    }
    if (!changed) break
  }
  return visible
}

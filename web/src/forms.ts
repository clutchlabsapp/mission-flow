import type { FieldDef } from './types'
import { evaluate, truthy } from './formula/formula.ts'
import { boolValue, doubleValue, trimSpace, type Value } from './formula/values.ts'

/** A question on a public form: its field, worded as the form words it. */
export interface FormQuestion extends FieldDef {
  showWhen?: string
}

export interface PublicForm {
  title: string
  description?: string
  submitLabel?: string
  sections: { label?: string; fields: FormQuestion[] }[]
}

/** An answer as the server reads it before testing a condition. */
function answer(value: unknown, field: FieldDef): Value {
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
  }
  return value as Value
}

/**
 * visibleQuestions is which questions are asked, given the answers so far,
 * worked out as the server does: a hidden question's answer counts as
 * blank, which can hide more, so it repeats until nothing changes. A
 * condition that fails hides its question.
 */
export function visibleQuestions(questions: FormQuestion[], values: Record<string, unknown>): Set<string> {
  const answers: Record<string, Value> = {}
  for (const q of questions) answers[q.apiName] = answer(values[q.apiName], q)
  const visible = new Set(questions.map((q) => q.apiName))
  for (let round = 0; round <= questions.length; round++) {
    const fields: Record<string, Value> = {}
    for (const q of questions) fields[q.apiName] = visible.has(q.apiName) ? answers[q.apiName] : null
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

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { visibleQuestions, type FormQuestion } from './forms.ts'

const questions: FormQuestion[] = [
  { apiName: 'email', label: 'Email', type: 'email', showWhen: 'hasKids' },
  { apiName: 'hasKids', label: 'Has children', type: 'checkbox' },
  { apiName: 'source', label: 'Source', type: 'text', showWhen: 'NOT(ISBLANK(email))' },
  { apiName: 'count', label: 'How many', type: 'number', showWhen: 'count > 2 OR hasKids' },
]

// The same cases as the server's TestVisibleFollowsChainsOfConditions.
test('a hidden answer hides what depends on it', () => {
  const shown = visibleQuestions(questions, { email: 'a@b.co', hasKids: false })
  assert.deepEqual([...shown].sort(), ['hasKids'])
})

test('answers are read as the server reads them', () => {
  const shown = visibleQuestions(questions, { email: 'a@b.co', hasKids: 'yes', count: '1' })
  assert.deepEqual([...shown].sort(), ['count', 'email', 'hasKids', 'source'])
})

test('a broken condition hides its question', () => {
  const shown = visibleQuestions([{ apiName: 'a', label: 'A', type: 'text', showWhen: 'nope = 1' }], {})
  assert.equal(shown.size, 0)
})

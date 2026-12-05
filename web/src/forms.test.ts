import { test } from 'node:test'
import assert from 'node:assert/strict'
import { calculate, shownValues, visibleQuestions, type FormQuestion } from './forms.ts'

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

// The order form from the server's calculate_test.go.
const order: FormQuestion[] = [
  { apiName: 'discount', label: 'Discount', type: 'percent' },
  {
    apiName: 'items', label: 'Items', type: 'repeat', fields: [
      { apiName: 'qty', label: 'Qty', type: 'number' },
      { apiName: 'price', label: 'Price', type: 'currency' },
      { apiName: 'amount', label: 'Amount', type: 'formula', formula: 'qty * price', formulaReturnType: 'currency', scale: 2 },
    ],
  },
  { apiName: 'count', label: 'Lines', type: 'formula', formula: 'COUNT(items)', formulaReturnType: 'number' },
  { apiName: 'total', label: 'Total', type: 'formula', formula: 'SUM(items.amount) * (1 - discount / 100)', formulaReturnType: 'currency', scale: 2 },
  { apiName: 'bulk', label: 'Bulk', type: 'formula', formula: 'total >= 100', formulaReturnType: 'checkbox' },
  { apiName: 'delivery', label: 'Delivery date', type: 'date', showWhen: 'bulk' },
]

test('calculations work out as the server works them out', () => {
  const worked = calculate(order, {
    discount: 10,
    items: [{ qty: 3, price: 40 }, { qty: 1, price: 0.333 }],
  })
  assert.deepEqual(worked.items, [{ qty: 3, price: 40, amount: 120 }, { qty: 1, price: 0.333, amount: 0.33 }])
  assert.equal(worked.count, 2)
  assert.equal(worked.total, 108.3)
  assert.equal(worked.bulk, true)
})

test('conditions read calculations', () => {
  const values = { discount: '10', items: [{ qty: '3', price: 40 }, {}], delivery: '2027-01-02' }
  assert.ok(visibleQuestions(order, values).has('delivery'))
  assert.ok(!visibleQuestions(order, { items: [{ qty: 1, price: 5 }] }).has('delivery'))
})

test('the form shows each row its own calculation, blank rows too', () => {
  const values = { discount: 10, items: [{ qty: 3, price: 40, amount: 1 }, {}], total: 1 }
  const shown = shownValues(order, values, visibleQuestions(order, values))
  assert.deepEqual(shown.items, [{ qty: 3, price: 40, amount: 120 }, { amount: 0 }])
  // The blank row is not counted, as the server drops it.
  assert.equal(shown.count, 1)
  assert.equal(shown.total, 108)
})

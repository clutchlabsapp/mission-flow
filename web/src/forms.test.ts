import { test } from 'node:test'
import assert from 'node:assert/strict'
import { calculate, readPrefill, shownValues, visibleQuestions, workForm, type FormQuestion } from './forms.ts'

const questions: FormQuestion[] = [
  { apiName: 'email', label: 'Email', type: 'email', hiddenWhen: 'NOT(hasKids)' },
  { apiName: 'hasKids', label: 'Has children', type: 'checkbox' },
  { apiName: 'source', label: 'Source', type: 'text', hiddenWhen: 'ISBLANK(email)' },
  { apiName: 'count', label: 'How many', type: 'number', hiddenWhen: 'NOT(count > 2 OR hasKids)' },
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

test('a broken formula leaves the tick box standing', () => {
  const shown = visibleQuestions([{ apiName: 'a', label: 'A', type: 'text', hiddenWhen: 'nope = 1', hidden: true }], {})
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
  { apiName: 'delivery', label: 'Delivery date', type: 'date', hiddenWhen: 'NOT(bulk)' },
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
  const shown = shownValues(order, values, workForm(order, values))
  assert.deepEqual(shown.items, [{ qty: 3, price: 40, amount: 120 }, { amount: 0 }])
  // The blank row is not counted, as the server drops it.
  assert.equal(shown.count, 1)
  assert.equal(shown.total, 108)
})

// The sign-up form from the server's rules_test.go.
const signup: FormQuestion[] = [
  { apiName: 'source', label: 'Source', type: 'text', hidden: true, defaultValue: 'web' },
  { apiName: 'call', label: 'Call me', type: 'checkbox', width: 6 },
  { apiName: 'phone', label: 'Phone', type: 'phone', width: 6, requiredWhen: 'call' },
  { apiName: 'why', label: 'Why', type: 'text', hidden: true, hiddenWhen: 'NOT(call)', required: true, requiredWhen: 'nope +' },
  {
    apiName: 'guests', label: 'Guests', type: 'repeat', fields: [
      { apiName: 'name', label: 'Name', type: 'text', required: true },
      { apiName: 'child', label: 'Child', type: 'checkbox' },
      { apiName: 'age', label: 'Age', type: 'number', hiddenWhen: 'NOT(child)', requiredWhen: 'child' },
      { apiName: 'meal', label: 'Meal', type: 'text', hidden: true, defaultValue: 'standard' },
    ],
  },
]

test('hidden fields keep only their defaults', () => {
  const worked = workForm(signup, {
    source: 'typed', call: false, why: 'typed too',
    guests: [{ name: 'Ann', age: 40, meal: 'fish' }, { name: ' ' }],
  })
  assert.deepEqual(worked.values, {
    source: 'web', call: false, phone: null, why: null,
    guests: [{ name: 'Ann', meal: 'standard' }],
  })
  assert.deepEqual([...worked.visible].sort(), ['call', 'guests', 'phone'])
})

test('formulas override the tick boxes', () => {
  const worked = workForm(signup, { call: true, guests: [{ name: 'Bo', child: true }, { child: true }] })
  assert.deepEqual([...worked.visible].sort(), ['call', 'guests', 'phone', 'why'])
  // Phone by its formula; why by its tick box, as its formula fails.
  assert.deepEqual([...worked.required].sort(), ['phone', 'why'])
  assert.deepEqual([...worked.rows.guests[0].visible].sort(), ['age', 'child', 'name'])
  assert.deepEqual([...worked.rows.guests[1].required].sort(), ['age', 'name'])
})

// The same form as the server's TestCalculatedDefaultsFollowTheAnswersUntilTyped.
const shipment: FormQuestion[] = [
  { apiName: 'billing', label: 'Billing', type: 'text' },
  { apiName: 'shipping', label: 'Shipping', type: 'text', defaultFormula: 'billing' },
  { apiName: 'label', label: 'Label', type: 'text', hidden: true, defaultFormula: "'To: ' & shipping" },
  {
    apiName: 'lines', label: 'Lines', type: 'repeat', fields: [
      { apiName: 'product', label: 'Product', type: 'text' },
      { apiName: 'price', label: 'Price', type: 'currency', defaultFormula: "IF(product = 'pen', 2, 5)" },
      { apiName: 'total', label: 'Total', type: 'formula', formula: 'price * 2', formulaReturnType: 'currency' },
    ],
  },
]

test('calculated defaults follow the answers until typed', () => {
  const input = { billing: '1 Main St', lines: [{ product: 'pen' }, { product: 'book', price: 7 }] }
  const worked = workForm(shipment, input)
  assert.deepEqual(worked.values, {
    billing: '1 Main St', shipping: '1 Main St', label: 'To: 1 Main St',
    lines: [{ product: 'pen', price: 2, total: 4 }, { product: 'book', price: 7, total: 14 }],
  })
  // The form shows the defaults in the blank fields, and what was typed.
  const shown = shownValues(shipment, input, worked)
  assert.equal(shown.shipping, '1 Main St')
  assert.deepEqual(shown.lines, [{ product: 'pen', price: 2, total: 4 }, { product: 'book', price: 7, total: 14 }])

  // Cleared, shipping stays blank and shows blank.
  const cleared = workForm(shipment, { billing: '1 Main St', shipping: '' })
  assert.equal(cleared.values.shipping, null)
  assert.equal(shownValues(shipment, { billing: '1 Main St', shipping: '' }, cleared).shipping, '')

  const typedIn = workForm(shipment, { billing: '1 Main St', shipping: '2 Side Rd' })
  assert.equal(typedIn.values.shipping, '2 Side Rd')
  assert.equal(typedIn.values.label, 'To: 2 Side Rd')
})

// The same form and cases as the server's TestAPrefillTakesTheDefaultsPlace.
const bakery: FormQuestion[] = [
  { apiName: 'customer', label: 'Customer', type: 'text', hidden: true },
  { apiName: 'note', label: 'Note', type: 'text', defaultValue: 'None' },
  {
    apiName: 'lines', label: 'Lines', type: 'repeat', fields: [
      { apiName: 'product', label: 'Product', type: 'text' },
      { apiName: 'mon', label: 'Monday', type: 'number', defaultValue: 1 },
      { apiName: 'tue', label: 'Tuesday', type: 'number' },
    ],
  },
  { apiName: 'loaves', label: 'Loaves', type: 'formula', formula: 'SUM(lines.mon)', formulaReturnType: 'number' },
]

test('a prefill takes the defaults place', () => {
  const prefill = readPrefill(JSON.stringify({
    customer: 'C-17', note: 'Back door', loaves: 99,
    lines: [{ product: 'Rye', mon: 4, tue: 2 }, { product: 'Bagel' }],
  }))
  assert.deepEqual(workForm(bakery, {}, prefill).values, {
    customer: 'C-17', note: 'Back door', loaves: 5,
    lines: [{ product: 'Rye', mon: 4, tue: 2 }, { product: 'Bagel', mon: 1 }],
  })
  const sent = workForm(bakery, { customer: 'C-99', note: '', lines: [] }, prefill).values
  assert.equal(sent.customer, 'C-17')
  assert.equal(sent.note, null)
  assert.equal(sent.loaves, 0)
  assert.equal(workForm(bakery, {}).values.note, 'None')
  assert.equal(workForm(bakery, {}, readPrefill('{"note":"","lines":"Rye"}')).values.note, 'None')
  // A link that is not a JSON object prefills nothing.
  assert.deepEqual(readPrefill('[1]'), {})
  assert.deepEqual(readPrefill('{oops'), {})
  assert.deepEqual(readPrefill(undefined), {})
})

// The same form and answers as the server's TestFormulasReadTheRecordsPicked.
const priced: FormQuestion[] = [
  { apiName: 'customer', label: 'Customer', type: 'reference', referenceTo: 'person', hidden: true, lookup: { expose: ['discount'] } },
  {
    apiName: 'lines', label: 'Lines', type: 'repeat', fields: [
      { apiName: 'product', label: 'Product', type: 'reference', referenceTo: 'product', lookup: { expose: ['price'] } },
      { apiName: 'mon', label: 'Monday', type: 'number' },
      { apiName: 'amount', label: 'Amount', type: 'formula', formulaReturnType: 'currency', scale: 2, formula: 'mon * product.price * (1 - customer.discount / 100)' },
    ],
  },
  { apiName: 'total', label: 'Total', type: 'formula', formulaReturnType: 'currency', formula: 'SUM(lines.amount)' },
  { apiName: 'rate', label: 'Rate', type: 'formula', formulaReturnType: 'percent', formula: 'customer.discount' },
]

test('formulas read the records picked', () => {
  const C = '11111111-1111-1111-1111-111111111111', R = '22222222-2222-2222-2222-22222222222A', B = '33333333-3333-3333-3333-33333333333B'
  const related = { [C]: { discount: 10 }, [R]: { price: 4 }, [B]: { price: 1.5 } }
  const input = { lines: [{ product: R.toLowerCase(), mon: 3 }, { product: B, mon: 2 }, { mon: 1 }] }
  const worked = workForm(priced, input, { customer: C }, related)
  assert.deepEqual(worked.values.lines, [
    { product: R, mon: 3, amount: 10.8 }, { product: B, mon: 2, amount: 2.7 }, { mon: 1, amount: 0 },
  ])
  assert.equal(worked.values.total, 13.5)
  assert.equal(worked.values.rate, 10)
  // Not known yet reads as blank.
  const blank = workForm(priced, input)
  assert.equal(blank.values.total, 0)
  assert.equal(blank.values.rate, null)
})

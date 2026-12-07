// Runs the formula cases the server passes too: npm test.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { evaluate } from './formula.ts'
import { formatNumber, parseDate } from './values.ts'

const file = JSON.parse(readFileSync(new URL('../../../server/internal/formula/testdata/cases.json', import.meta.url), 'utf8'))

// Numbers compare by value, so -0 equals 0 as it does in Go.
function same(a: unknown, b: unknown): boolean {
  if (Array.isArray(a) && Array.isArray(b)) return a.length === b.length && a.every((x, i) => same(x, b[i]))
  return a === b
}

test('shared formula cases', () => {
  const failures: string[] = []
  for (const c of file.cases) {
    const context = { fields: c.fields ?? {}, variables: file.variables, now: Date.parse(file.now) }
    try {
      const got = evaluate(c.formula, context)
      if (c.error !== undefined) failures.push(`${c.formula}: want error ${c.error}, got ${JSON.stringify(got)}`)
      else if (!same(got, c.result)) failures.push(`${c.formula}: want ${JSON.stringify(c.result)}, got ${JSON.stringify(got)}`)
    } catch (e) {
      if (c.error === undefined || !(e as Error).message.startsWith(c.error)) {
        failures.push(`${c.formula}: ${c.error === undefined ? 'unexpected error' : `want error ${c.error}, got`} ${(e as Error).message}`)
      }
    }
  }
  assert.deepEqual(failures, [])
})

test('numbers are written as the server writes them', () => {
  for (const [n, want] of [[2 ** 60, '1152921504606846976'], [0.1, '0.1'], [1e-5, '1e-05'], [1.5e300, '1.5e+300'],
    [-0, '0'], [2 ** 53 + 0.5, '9007199254740992'], [1e21, '1e+21'], [NaN, 'NaN'], [-Infinity, '-Inf']] as const) {
    assert.equal(formatNumber(n), want, String(n))
  }
})

test('dates are read as the server reads them', () => {
  const day = Date.UTC(2026, 2, 4)
  for (const [text, want] of [['2026-03-04', day], ['2026-03-04T05:06', day + 18360000], ['2026-03-04T05:06:07Z', day + 18367000],
    ['2026-03-04 05:06:07', day + 18367000], ['2026-03-04T05:06:07+01:00', day + 14767000], ['2026-03-04T05:06:07.5', day + 18367500],
    ['2026-02-30', null], ['2026-03-04 05:06', null], ['2026-03-04T05:06Z', null], ['26-03-04', null], [' 2026-03-04 ', day],
    ['0001-01-01', -62135596800000]] as const) {
    assert.equal(parseDate(text), want, text)
  }
})

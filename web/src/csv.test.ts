import { test } from 'node:test'
import assert from 'node:assert/strict'
import { forSpreadsheet, fromCsv, toCsv } from './csv.ts'

test('what is written is read back', () => {
  const rows = [['Key', 'English'], ['a', 'Say "hi", then\nleave'], ['b', '']]
  assert.deepEqual(fromCsv(toCsv(rows)), rows)
})

test('other programs\' files are read', () => {
  assert.deepEqual(fromCsv('Key;Translation\r\na;Uno, dos\r\n\r\n'), [['Key', 'Translation'], ['a', 'Uno, dos']])
  assert.deepEqual(fromCsv('Key\tTranslation\na\t5" x 7"'), [['Key', 'Translation'], ['a', '5" x 7"']])
})

test('text that would run as a formula stays text', () => {
  for (const formula of ['=HYPERLINK("https://evil.example","Prize")', '+1+cmd|\'/c calc\'!A1', '-2+3+A1', '@SUM(A1)', '\t=1+1', '\r=1+1']) {
    assert.equal(forSpreadsheet(formula), `'${formula}`)
  }
})

test('numbers, phone numbers and other text are left alone', () => {
  for (const [value, cell] of [[-45.5, '-45.5'], ['-45.5', '-45.5'], ['+1 (312) 555-0100', '+1 (312) 555-0100'], ['a=b', 'a=b'], [0, '0'], [null, ''], [undefined, ''], [true, 'true']] as const) {
    assert.equal(forSpreadsheet(value), cell)
  }
})

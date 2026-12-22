import { test } from 'node:test'
import assert from 'node:assert/strict'
import { fromCsv, toCsv } from './csv.ts'

test('what is written is read back', () => {
  const rows = [['Key', 'English'], ['a', 'Say "hi", then\nleave'], ['b', '']]
  assert.deepEqual(fromCsv(toCsv(rows)), rows)
})

test('other programs\' files are read', () => {
  assert.deepEqual(fromCsv('Key;Translation\r\na;Uno, dos\r\n\r\n'), [['Key', 'Translation'], ['a', 'Uno, dos']])
  assert.deepEqual(fromCsv('Key\tTranslation\na\t5" x 7"'), [['Key', 'Translation'], ['a', '5" x 7"']])
})

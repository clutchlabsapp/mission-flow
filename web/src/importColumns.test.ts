import { test } from 'node:test'
import assert from 'node:assert/strict'
import { recordIdColumn } from './importColumns.ts'

test("an export's ID heading is found in the language it was made in", () => {
  assert.equal(recordIdColumn(['ID del registro', 'Household name'], 'ID del registro'), 0)
  assert.equal(recordIdColumn(['Nom', "ID de l'enregistrement"], "ID de l'enregistrement"), 1)
  assert.equal(recordIdColumn(['记录 ID'], '记录 ID'), 0)
})

test('case, accents and spacing are not counted', () => {
  assert.equal(recordIdColumn(['  id DEL registro '], 'ID del registro'), 0)
  assert.equal(recordIdColumn(['Numéro'], 'Numero'), 0)
})

test('no such heading is -1', () => {
  assert.equal(recordIdColumn(['Name', 'Email'], 'Record ID'), -1)
  assert.equal(recordIdColumn(['Name'], ''), -1)
})

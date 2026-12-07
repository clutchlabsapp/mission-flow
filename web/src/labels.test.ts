import { test } from 'node:test'
import assert from 'node:assert/strict'
import { apiNameFromLabel } from './labels.ts'

test('a label becomes a name the server accepts', () => {
  assert.equal(apiNameFromLabel('How many children?'), 'howManyChildren')
  assert.equal(apiNameFromLabel('E-mail address'), 'eMailAddress')
  assert.equal(apiNameFromLabel('Café opening'), 'cafeOpening')
  assert.equal(apiNameFromLabel('2nd choice'), 'q2ndChoice')
  assert.equal(apiNameFromLabel('???'), 'question')
  assert.match(apiNameFromLabel('x'.repeat(80)), /^x{56}$/)
})

test('a taken name gets a number', () => {
  assert.equal(apiNameFromLabel('Name', ['name', 'name2']), 'name3')
})

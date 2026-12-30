import { test } from 'node:test'
import assert from 'node:assert/strict'
import { ref } from 'vue'
import { attempt } from './attempt.ts'

test('attempt clears the error, then shows what went wrong', async () => {
  const error = ref('old')
  await attempt(error, async () => {})
  assert.equal(error.value, '')
  await attempt(error, async () => { throw new Error('No such group') })
  assert.equal(error.value, 'No such group')
})

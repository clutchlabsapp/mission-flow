import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { actionLabel } from './audit.ts'

test('every action the server records has words on the audit log', () => {
  const source = readFileSync(new URL('../../server/internal/store/audit.go', import.meta.url), 'utf8')
  const actions = [...source.matchAll(/^\s*Audit\w+\s*= "([^"]+)"/gm)].map((match) => match[1])
  assert.ok(actions.length > 50, 'the actions were not found in audit.go')
  assert.deepEqual(actions.filter((action) => actionLabel(action) === action), [])
})

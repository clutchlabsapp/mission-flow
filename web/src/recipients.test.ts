import { test } from 'node:test'
import assert from 'node:assert/strict'
import { isAddress, readAddresses, withRecipients } from './recipients.ts'

test('an address is one plain address', () => {
  assert.ok(isAddress('ada@example.org'))
  assert.ok(isAddress(' grace.hopper+news@mail.example.co.uk '))
  for (const not of ['ada', 'ada@example', 'Ada <ada@example.org>', 'a b@example.org', 'a@b@example.org', '']) {
    assert.ok(!isAddress(not), not)
  }
})

test('pasted addresses are read however a mail app wrote them', () => {
  const { found, left } = readAddresses('ada@example.org, "Grace Hopper" <grace@example.org>; Bo Diddley <bo@example.org>\ncy@example.org nope')
  assert.deepEqual(found, [
    { address: 'grace@example.org', name: 'Grace Hopper' },
    { address: 'bo@example.org', name: 'Bo Diddley' },
    { address: 'ada@example.org' },
    { address: 'cy@example.org' },
  ])
  assert.equal(left, 'nope')
  assert.deepEqual(readAddresses('half typed'), { found: [], left: 'half typed' })
})

test('an address is listed once, whatever its case', () => {
  const list = withRecipients([{ address: 'ada@example.org' }], [{ address: 'ADA@example.org' }, { address: 'bo@example.org', name: 'Bo' }])
  assert.deepEqual(list, [{ address: 'ada@example.org' }, { address: 'bo@example.org', name: 'Bo' }])
})

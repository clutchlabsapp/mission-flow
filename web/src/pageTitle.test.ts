import { test } from 'node:test'
import assert from 'node:assert/strict'
import { composeTitle, nameForPath } from './pageTitle.ts'

test('a named page leads the tab, then the app', () => {
  assert.equal(composeTitle('Jo Smith', 'MissionFlow'), 'Jo Smith · MissionFlow')
})

test('an unnamed page shows the app alone', () => {
  assert.equal(composeTitle('', 'MissionFlow'), 'MissionFlow')
  assert.equal(composeTitle('   ', 'MissionFlow'), 'MissionFlow')
  assert.equal(composeTitle('MissionFlow', 'MissionFlow'), 'MissionFlow')
})

test('Setup pages are named after themselves', () => {
  assert.equal(nameForPath('/admin/users'), 'Users')
  assert.equal(nameForPath('/admin/forms/new'), 'Forms')
  assert.equal(nameForPath('/o/person/123'), '')
  assert.equal(nameForPath('/'), '')
})

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { ADMIN_TYPES } from '../adminTypes.ts'
import { score } from './match.ts'
import { COVERED_ROUTES, NOT_DESTINATIONS, contextActions, destinations, rank } from './destinations.ts'
import type { Inputs, NavigationData } from './destinations.ts'
import { Recents, forgetRecents, recentsKey } from './recent.ts'

const full = { read: true, create: true, edit: true }
const navigation: NavigationData = {
  views: [{ id: 'v1', name: 'Big gifts', objectApiName: 'transaction', canEdit: true }],
  dashboards: [{ id: 'd1', name: 'Board report' }],
  help: [{ id: 'guide/money', name: 'Money' }],
  forms: [{ id: 'f1', name: 'Volunteer sign up', canEdit: true }],
  users: [{ id: 'u1', name: 'Maya Shah', detail: 'maya@example.org' }],
  profiles: [{ id: 'p1', name: 'Standard User' }],
  fields: [{ id: 'email', name: 'Email', objectApiName: 'person', detail: 'email' }],
}
const admin: Inputs = {
  isAdmin: true,
  adminTypes: ADMIN_TYPES.map((t) => t.id),
  objects: [
    { apiName: 'person', label: 'Person', labelPlural: 'People', permission: full },
    { apiName: 'transaction', label: 'Transaction', labelPlural: 'Transactions', permission: full },
    { apiName: 'secret', label: 'Secret', labelPlural: 'Secrets', permission: { read: false, create: false, edit: false } },
  ],
  screens: [{ plugin: 'grants', pluginName: 'Grants', screen: 'inbox', title: 'Grant inbox' }],
  navigation,
  here: null,
}
const user: Inputs = { ...admin, isAdmin: false, adminTypes: [], navigation: { ...navigation, forms: [], users: [], profiles: [], fields: [] } }

const top = (query: string, inputs = admin) => rank(query, inputs)[0]?.destination.label

test('typing is forgiven', () => {
  assert.ok(score('pfld', 'Person fields') > 0)
  assert.ok(score('obj mgr', 'Object Manager') > 0)
  assert.ok(score('fields person', 'Person fields') > score('pfld', 'Person fields'))
  assert.ok(score('cafe', 'Café list') > 0)
  assert.equal(score('xyz', 'Person fields'), 0)
  assert.equal(score('sam', 'Transaction › Method'), 0)
  assert.ok(score('people', 'People') > score('people', 'Peoples’ notes'))
})

test('the obvious result comes first', () => {
  assert.equal(top('people'), 'People')
  assert.equal(top('pfld'), 'Person fields')
  assert.equal(top('trash'), 'Recycle Bin')
  assert.equal(top('obj mgr'), 'Object Manager')
  assert.equal(top('maya'), 'Maya Shah')
  assert.equal(top('new person'), 'New Person')
  assert.equal(top('big gifts'), 'Big gifts')
  assert.equal(top('person email'), 'Person › Email')
})

test('an admin permission type opens only its own part of Setup', () => {
  const builder: Inputs = { ...user, adminTypes: ['forms'], navigation: { ...navigation, users: [], profiles: [], fields: [], forms: [{ id: 'f1', name: 'Volunteer sign up', canEdit: true, noEntries: true }] } }
  const labels = destinations(builder).map((d) => d.label)
  for (const shown of ['Forms', 'New form', 'Volunteer sign up']) assert.ok(labels.includes(shown), shown)
  for (const hidden of ['Object Manager', 'Setup overview', 'Users', 'Person fields', 'Volunteer sign up entries', 'Form entries']) {
    assert.ok(!labels.includes(hidden), hidden)
  }
  const onRecord = { name: 'record-detail', params: { object: 'person', id: 'r1' } }
  assert.ok(!contextActions({ ...builder, here: onRecord }).some((d) => d.label.includes('Object Manager')))
  assert.ok(contextActions({ ...builder, adminTypes: ['data'], here: onRecord }).some((d) => d.label.includes('Object Manager')))
})

test('people see only what they may open', () => {
  const labels = destinations(user).map((d) => d.label)
  for (const hidden of ['Object Manager', 'Users', 'Person fields', 'Maya Shah', 'Secrets', 'Volunteer sign up']) {
    assert.ok(!labels.includes(hidden), hidden)
  }
  for (const shown of ['People', 'New Person', 'Big gifts', 'Board report', 'Money', 'Grant inbox']) {
    assert.ok(labels.includes(shown), shown)
  }
  const readOnly: Inputs = { ...user, objects: [{ apiName: 'person', label: 'Person', labelPlural: 'People', permission: { read: true, create: false, edit: false } }] }
  assert.ok(!destinations(readOnly).some((d) => d.label === 'New Person'))
})

test('same-named things carry different tags', () => {
  const users = rank('users', admin).map((r) => r.destination.tag)
  assert.ok(users.includes('Setup'))
})

test('the page you are on offers its actions', () => {
  const onRecord: Inputs = { ...admin, here: { name: 'record-detail', params: { object: 'person', id: 'r1' } } }
  const labels = contextActions(onRecord).map((d) => d.label)
  assert.deepEqual(labels.slice(0, 3), ['Edit this record', 'View history', 'New Person'])
  assert.ok(labels.includes('Open People in Object Manager'))
  assert.ok(!contextActions({ ...onRecord, isAdmin: false, adminTypes: [] }).some((d) => d.label.includes('Object Manager')))
  assert.equal(top('edit', onRecord), 'Edit this record')
  const onView: Inputs = { ...admin, here: { name: 'view-run', params: { id: 'v1' } } }
  assert.equal(contextActions(onView)[0]?.to, '/views/v1/edit')
})

test('">" lists only actions', () => {
  const ranked = rank('>', admin)
  assert.ok(ranked.length > 0 && ranked.every((r) => r.destination.action))
  assert.equal(rank('> new person', admin)[0]?.destination.label, 'New Person')
})

test('what you open often ranks higher', () => {
  let now = 1_000_000
  const storage = memoryStorage()
  const recents = new Recents(storage, 'k', () => now)
  const before = rank('pe', admin, (key) => recents.boost(key)).map((r) => r.destination.label)
  for (let i = 0; i < 5; i++) recents.opened({ key: 'setup:person', to: '/admin/objects/person', tag: 'Setup' })
  const after = rank('pe', admin, (key) => recents.boost(key)).map((r) => r.destination.label)
  assert.ok(after.indexOf('Person fields') < before.indexOf('Person fields'))
  assert.equal(new Recents(storage, 'k', () => now).list()[0]?.key, 'setup:person')
  // However often something else was opened, an exact name comes first.
  // This page's actions get no extra lift from being opened before.
  for (let i = 0; i < 20; i++) recents.opened({ key: 'here:add-field', to: '/admin/objects/person?new=field', tag: 'Action' })
  const onObject: Inputs = { ...admin, here: { name: 'admin-object', params: { object: 'person' } } }
  assert.equal(rank('people', onObject, (key) => recents.boost(key))[0]?.destination.label, 'People')
  now += 30 * 24 * 60 * 60 * 1000
  assert.ok(recents.boost('setup:person') < 12.1)
})

test('every page in the router is a destination or left out on purpose', () => {
  const router = readFileSync(new URL('../router.ts', import.meta.url), 'utf8')
  const names = [...router.matchAll(/name: '([^']+)'/g)].map((m) => m[1])
  const known = new Set([...COVERED_ROUTES, ...NOT_DESTINATIONS])
  assert.deepEqual(names.filter((n) => !known.has(n)), [])
  assert.deepEqual([...known].filter((n) => !names.includes(n)), [])
})

function memoryStorage() {
  const stored = new Map<string, string>()
  return {
    getItem: (k: string) => stored.get(k) ?? null,
    setItem: (k: string, v: string) => void stored.set(k, v),
    removeItem: (k: string) => void stored.delete(k),
    key: (i: number) => [...stored.keys()][i] ?? null,
    get length() { return stored.size },
    raw: stored,
  }
}

test('the recent list keeps no names, and signing out clears it', () => {
  const storage = memoryStorage()
  // A list saved before names were left out.
  storage.setItem(recentsKey('u1'), JSON.stringify([{ key: 'record:person/1', label: 'Maya Harbor', detail: 'Person', to: '/o/person/1', tag: 'Record', count: 2, last: 5 }]))
  storage.setItem('mission-flow-theme', 'dark')
  const recents = new Recents(storage, recentsKey('u1'))
  recents.opened({ key: 'user:u2', to: '/admin/users#user-u2', tag: 'User' })
  const kept = storage.getItem(recentsKey('u1'))!
  assert.ok(!kept.includes('Maya') && !kept.includes('label'), kept)
  assert.deepEqual(recents.list().map((r) => r.key), ['user:u2', 'record:person/1'])
  recents.forget('record:person/1')
  assert.deepEqual(recents.list().map((r) => r.key), ['user:u2'])

  storage.setItem(recentsKey('u2'), '[]')
  forgetRecents(storage)
  assert.equal(storage.getItem(recentsKey('u1')), null)
  assert.equal(storage.getItem(recentsKey('u2')), null)
  assert.equal(storage.getItem('mission-flow-theme'), 'dark')
})

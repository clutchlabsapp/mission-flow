import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { ADMIN_TYPES, SETUP_PAGES, opensSetup, setupPage, setupPagesFor } from './adminTypes.ts'

const all = ADMIN_TYPES.map((t) => t.id)

test('the types match the server’s', () => {
  const go = readFileSync(new URL('../../server/internal/meta/admin_types.go', import.meta.url), 'utf8')
  const server = [...go.matchAll(/AdminType = "(\w+)"/g)].map((m) => m[1])
  assert.deepEqual(all, server)
  for (const t of ADMIN_TYPES) assert.ok(go.includes(`"${t.label}"`), t.label)
})

test('every Setup route belongs to a page', () => {
  const router = readFileSync(new URL('./router.ts', import.meta.url), 'utf8')
  const paths = [...router.matchAll(/path: '(\/admin[^']*)'/g)].map((m) => m[1])
  assert.ok(paths.length > 15)
  for (const path of paths) assert.ok(setupPage(path), path)
})

test('each type opens its own pages and no others', () => {
  assert.deepEqual(setupPagesFor(['look']).map((p) => p.label), ['Overview', 'Home pages', 'Sidebars', 'Branding', 'Languages', 'Translations'])
  assert.deepEqual(setupPagesFor(['profiles']).map((p) => p.label), ['Overview', 'Users', 'Profiles'])
  assert.deepEqual(setupPagesFor(['oversight']).map((p) => p.label), ['Overview', 'Single sign-on', 'Email', 'Plugins', 'Audit Log'])
  assert.deepEqual(setupPagesFor([]), [])
  assert.equal(setupPagesFor(all, true).length, SETUP_PAGES.length)
  assert.ok(!setupPagesFor(all).some((p) => p.desktop))
})

test('addresses under a page follow it', () => {
  assert.ok(opensSetup(['forms'], '/admin/forms/new'))
  assert.ok(opensSetup(['data'], '/admin/objects/person/layout?x=1'))
  assert.ok(!opensSetup(['forms'], '/admin/objects/person'))
  assert.ok(opensSetup(['forms'], '/admin'))
  // Neither a page that doesn't exist nor one that only starts the same.
  assert.ok(!opensSetup(all, '/admin/nothing'))
  assert.ok(!opensSetup(all, '/admin/formsx'))
})

// The parts of `npm run only` that decide what runs. Run with
// `npm run test:scripts`.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { mkdtempSync, mkdirSync, rmSync, utimesSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { pick, plan } from './only.mjs'

const all = [
  { model: 'food-bank', name: 'setup' },
  { model: 'food-bank', name: 'import-households' },
  { model: 'food-bank', name: 'recycle-bin' },
  { model: 'food-bank', name: 'generate' },
  { model: 'arts-center', name: 'refund-a-payment' },
  { model: 'youth-mentoring', name: 'recycle-bin' },
]

test('a file name picks its feature, with or without .feature or a model', () => {
  assert.deepEqual(pick('import-households', all), [all[1]])
  assert.deepEqual(pick('import-households.feature', all), [all[1]])
  assert.deepEqual(pick('tests/food-bank/import-households.feature', all), [all[1]])
  assert.deepEqual(pick('food-bank/recycle-bin', all), [all[2]])
})

test('a name two models share picks both, unless a model is given', () => {
  assert.deepEqual(pick('recycle-bin', all), [all[2], all[5]])
})

test('a model alone is its processes, not its setup or generator', () => {
  assert.deepEqual(pick('food-bank', all), [all[1], all[2]])
})

test('a name that matches nothing says what is close', () => {
  assert.throws(() => pick('import', all), /Did you mean food-bank\/import-households/)
  assert.throws(() => pick('nothing-like-it', all), /--list/)
})

test('desktop only by default, reusing setup', () => {
  const what = plan(['import-households'], all)
  assert.deepEqual(what.args, ['playwright', 'test', 'food-bank/import-households.feature', '--project', 'food-bank'])
  assert.equal(what.env.REUSE_SETUP, '1')
})

test('phone, language, grep and Playwright options', () => {
  const what = plan(['refund-a-payment', 'recycle-bin', '--phone', '--language', '-g', 'refund', '--', '--headed'], all)
  assert.deepEqual(what.args, [
    'playwright', 'test',
    'arts-center/refund-a-payment.feature', 'food-bank/recycle-bin.feature', 'youth-mentoring/recycle-bin.feature',
    '--project', 'arts-center', '--project', 'arts-center:phone', '--project', 'arts-center:language',
    '--project', 'food-bank', '--project', 'food-bank:phone', '--project', 'food-bank:language',
    '--project', 'youth-mentoring', '--project', 'youth-mentoring:phone', '--project', 'youth-mentoring:language',
    '--grep', 'refund', '--headed',
  ])
})

test('--fresh builds the setup again', () => {
  assert.deepEqual(plan(['import-households', '--fresh'], all).env, {})
})

test('setup, generators, unknown options and nothing at all are refused', () => {
  assert.throws(() => plan(['food-bank/setup'], all), /runs on its own/)
  assert.throws(() => plan(['food-bank/generate'], all), /runs on its own/)
  assert.throws(() => plan(['import-households', '--headed'], all), /after --/)
  assert.throws(() => plan([], all), /at least one/)
})

test('a snapshot is reused only while nothing it is made from is newer', async () => {
  const { staleBecause } = await import('../lib/reuse.ts')
  const dir = mkdtempSync(join(tmpdir(), 'reuse-'))
  try {
    const source = join(dir, 'model')
    mkdirSync(source)
    writeFileSync(join(source, 'people.ts'), '')
    const snapshot = join(dir, 'setup.sqlite')
    assert.match(staleBecause('x', [source], snapshot), /no setup/)
    writeFileSync(snapshot, '')
    const now = Date.now() / 1000
    utimesSync(join(source, 'people.ts'), now - 60, now - 60)
    utimesSync(snapshot, now, now)
    assert.equal(staleBecause('x', [source], snapshot), '')
    utimesSync(join(source, 'people.ts'), now + 60, now + 60)
    assert.match(staleBecause('x', [source], snapshot), /people\.ts changed/)
  } finally {
    rmSync(dir, { recursive: true, force: true })
  }
})

test('a step written for another feature leaves the setup current', async () => {
  const { madeFrom } = await import('../lib/reuse.ts')
  const from = madeFrom('food-bank')
  assert.ok(from.some((path) => path.endsWith('tests/steps/setup.ts')))
  assert.ok(from.some((path) => path.endsWith('tests/steps/food-bank.ts')))
  assert.ok(from.some((path) => path.endsWith('models/food-bank')))
  assert.ok(!from.some((path) => path.endsWith('tests/steps')), 'not every step file')
  assert.ok(!from.some((path) => path.endsWith('tests/steps/arts-center.ts')), "not another model's steps")
})

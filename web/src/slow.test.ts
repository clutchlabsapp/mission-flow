import assert from 'node:assert/strict'
import { test } from 'node:test'
import { slowness, type Timers } from './slow.ts'

/** Timers that run only when the test says time has passed. */
function clock() {
  let now = 0
  let due: { at: number; run: () => void; id: number }[] = []
  let next = 1
  const timers: Timers = {
    later: (run, ms) => { const id = next++; due.push({ at: now + ms, run, id }); return id },
    cancel: (id) => { due = due.filter((d) => d.id !== id) },
  }
  const pass = (ms: number) => {
    now += ms
    for (const d of due.filter((d) => d.at <= now)) { due = due.filter((x) => x !== d); d.run() }
  }
  return { timers, pass }
}

function settle<T>() {
  let done!: (value: T) => void
  const promise = new Promise<T>((resolve) => (done = resolve))
  return { promise, done }
}

const tick = () => new Promise((resolve) => setImmediate(resolve))

test('a quick load never shows Loading', async () => {
  const { timers, pass } = clock()
  const seen: boolean[] = []
  const track = slowness((on) => seen.push(on), 300, timers)
  const load = settle<string>()
  const result = track(load.promise)
  pass(100)
  load.done('rows')
  assert.equal(await result, 'rows')
  pass(500)
  assert.deepEqual(seen, [])
})

test('a slow load shows Loading after the delay, and hides it when done', async () => {
  const { timers, pass } = clock()
  const seen: boolean[] = []
  const track = slowness((on) => seen.push(on), 300, timers)
  const load = settle<void>()
  const result = track(load.promise)
  pass(299)
  assert.deepEqual(seen, [])
  pass(1)
  assert.deepEqual(seen, [true])
  load.done()
  await result
  assert.deepEqual(seen, [true, false])
})

test('stays shown until the last of overlapping loads ends', async () => {
  const { timers, pass } = clock()
  const seen: boolean[] = []
  const track = slowness((on) => seen.push(on), 300, timers)
  const first = settle<void>()
  const second = settle<void>()
  const a = track(first.promise)
  pass(400)
  const b = track(second.promise)
  first.done()
  await a
  await tick()
  assert.deepEqual(seen, [true])
  second.done()
  await b
  assert.deepEqual(seen, [true, false])
})

test('a failed load hides Loading and passes the error on', async () => {
  const { timers, pass } = clock()
  const seen: boolean[] = []
  const track = slowness((on) => seen.push(on), 300, timers)
  const result = track(async () => { pass(500); throw new Error('offline') })
  await assert.rejects(result, /offline/)
  assert.deepEqual(seen, [true, false])
})

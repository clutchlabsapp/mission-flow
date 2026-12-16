import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { TYPING_PAUSE, afterTyping } from './typing.ts'

test('a burst of typing runs the search once, with the last text', () => {
  mock.timers.enable({ apis: ['setTimeout'] })
  try {
    const seen: string[] = []
    const search = afterTyping((term: string) => seen.push(term))
    for (const term of ['h', 'hi', 'hip']) {
      search(term)
      mock.timers.tick(TYPING_PAUSE - 1)
    }
    assert.deepEqual(seen, [])
    mock.timers.tick(1)
    assert.deepEqual(seen, ['hip'])
  } finally {
    mock.timers.reset()
  }
})

test('a cancelled search never runs', () => {
  mock.timers.enable({ apis: ['setTimeout'] })
  try {
    let runs = 0
    const search = afterTyping(() => runs++)
    search()
    search.cancel()
    mock.timers.tick(TYPING_PAUSE * 2)
    assert.equal(runs, 0)
  } finally {
    mock.timers.reset()
  }
})

import assert from 'node:assert/strict'
import { test } from 'node:test'
import { copyText, type CopyWays } from './copyText.ts'

function ways(clipboard: 'works' | 'refuses' | 'missing', selecting: boolean) {
  const used: string[] = []
  const w: CopyWays = {
    clipboard: clipboard === 'missing' ? undefined : {
      writeText: async (text) => {
        used.push(`clipboard:${text}`)
        if (clipboard === 'refuses') throw new Error('NotAllowedError')
      },
    },
    bySelecting: (text) => {
      used.push(`select:${text}`)
      return selecting
    },
  }
  return { w, used }
}

test('uses the clipboard when the browser allows it', async () => {
  const { w, used } = ways('works', true)
  assert.equal(await copyText('abc', w), true)
  assert.deepEqual(used, ['clipboard:abc'])
})

test('copies by selecting when there is no clipboard, as on plain http', async () => {
  const { w, used } = ways('missing', true)
  assert.equal(await copyText('https://x/redirect', w), true)
  assert.deepEqual(used, ['select:https://x/redirect'])
})

test('copies by selecting when the clipboard refuses', async () => {
  const { w, used } = ways('refuses', true)
  assert.equal(await copyText('abc', w), true)
  assert.deepEqual(used, ['clipboard:abc', 'select:abc'])
})

test('says it failed when neither way copies', async () => {
  const { w } = ways('refuses', false)
  assert.equal(await copyText('abc', w), false)
})

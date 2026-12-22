import assert from 'node:assert/strict'
import { test } from 'node:test'
import { contrast, derive } from './colours.ts'

test('button text reads on any accent, at rest and under the pointer', () => {
  const steps = ['00', '33', '66', '99', 'cc', 'ff']
  for (const r of steps) for (const g of steps) for (const b of steps) {
    for (const mode of ['light', 'dark'] as const) {
      const accent = `#${r}${g}${b}`
      const theme = derive({ accent, sidebar: '#08312a' }, mode)
      for (const [ink, on] of [['--on-brand', '--brand'], ['--on-brand-strong', '--brand-strong']] as const) {
        const ratio = contrast(theme[ink], theme[on])
        assert.ok(ratio >= 4.5, `${theme[ink]} on ${theme[on]} (${mode}) is ${ratio.toFixed(2)}`)
      }
    }
  }
})

test('the standard colours: white on the light theme’s green, dark on the dark theme’s', () => {
  assert.equal(derive({ accent: '#1b7f6b', sidebar: '#08312a' }, 'light')['--on-brand'], '#ffffff')
  assert.equal(derive({ accent: '#3dbb9e', sidebar: '#101c1a' }, 'dark')['--on-brand'], '#10201c')
})

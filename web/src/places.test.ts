import { test } from 'node:test'
import assert from 'node:assert/strict'
import { choicesFor, countryName, subdivisionsOf } from './places.ts'
import type { FieldDef } from './types'

const country: FieldDef = {
  apiName: 'country', label: 'Country', type: 'picklist', valueList: 'countries',
  picklistValues: [
    { value: 'US', label: 'United States', active: true },
    { value: 'DE', label: 'Germany', active: true },
    { value: 'CA', label: 'Canada', active: true },
  ],
} as FieldDef

test('countries are named by the browser and sorted by name', () => {
  assert.equal(countryName('DE'), 'Germany')
  assert.deepEqual(choicesFor(country).map((c) => c.value), ['CA', 'DE', 'US'])
})

test('a country the list lacks is kept on offer', () => {
  const choices = choicesFor(country, 'USA')
  assert.deepEqual(choices[0], { value: 'USA', label: 'USA' })
  assert.equal(countryName('USA', 'USA'), 'USA')
})

test('states come with the countries the app knows', () => {
  assert.equal(subdivisionsOf('US')?.length, 51)
  assert.ok(subdivisionsOf('US')?.includes('New York'))
  assert.equal(subdivisionsOf('CA')?.length, 13)
  assert.equal(subdivisionsOf('FR'), undefined)
  assert.equal(subdivisionsOf(null), undefined)
})

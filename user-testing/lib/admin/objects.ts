// Setup › Object Manager, as an admin uses it: new objects, their fields,
// picklist values, lookups and formulas, then each page's layout.
import { type Locator, type Page, expect } from '@playwright/test'
import { apiNameFrom, box, card, escapeRegex, landed, open, tick } from '../ui/basics.ts'
import type { AccessRuleSpec, FieldSpec, ObjectSpec, RelatedListSpec, RollupSpec, RuleSpec } from '../spec.ts'
import { worded } from '../language.ts'

export async function createObject(page: Page, object: ObjectSpec) {
  if (!object.existing) {
    await open(page, '/admin/objects')
    await page.getByRole('button', { name: 'New Object' }).click()
    const draft = card(page, 'New object')
    await box(draft, 'API name').fill(object.apiName)
    await box(draft, 'Label').fill(object.label)
    await box(draft, 'Plural label').fill(object.plural)
    await draft.getByRole('button', { name: 'Create' }).click()
    await page.waitForURL(`**/admin/objects/${object.apiName}`)
  } else {
    await open(page, `/admin/objects/${object.apiName}`)
  }
  await expect(page.getByRole('heading', { level: 1, name: object.plural })).toBeVisible()

  if (object.name?.label) await relabel(page, 'name', object.name.label)
  for (const field of object.fields) await addField(page, field)
  if (object.name?.field) await box(card(page, 'Properties'), 'Name field').selectOption(object.name.field)
  if (object.sharing) await box(page, 'Sharing model').selectOption(object.sharing)
  await saveObject(page)
  // Check syntax only knows saved fields, so rules come after a save.
  if (object.rules?.length) {
    for (const rule of object.rules) await addRule(page, rule)
    await saveObject(page)
  }
}

export async function saveObject(page: Page) {
  await page.locator('.page-header').getByRole('button', { name: 'Save object' }).click()
  await landed(page, () => expect(page.locator('.alert-primary', { hasText: 'Saved' })).toBeVisible())
}

async function relabel(page: Page, apiName: string, label: string) {
  const row = page.locator('tr', { has: page.locator('td.muted', { hasText: new RegExp(`^${apiName}$`) }) })
  await row.getByRole('button', { name: 'Edit' }).click()
  const editor = page.locator('#field-editor')
  await box(editor, 'Label').fill(label)
  await editor.getByRole('button', { name: 'Apply' }).click()
}

/** Adds a validation rule, checking its syntax before applying it. */
export async function addRule(page: Page, rule: RuleSpec) {
  await page.getByRole('button', { name: 'Add rule' }).click()
  const editor = card(page, 'New rule')
  await box(editor, 'API name').fill(rule.apiName)
  await box(editor, 'Label').fill(rule.label)
  await box(editor, 'Condition').fill(rule.condition)
  await box(editor, 'Error message').fill(rule.message)
  if (rule.field) await box(editor, 'Show error on field').selectOption({ label: rule.field })
  await editor.getByRole('button', { name: 'Check syntax' }).click()
  await expect(editor.getByText('Expression is valid')).toBeVisible()
  await editor.getByRole('button', { name: 'Apply' }).click()
  await expect(editor).toHaveCount(0)
}

export async function addField(page: Page, field: FieldSpec) {
  await page.getByRole('button', { name: 'Add field' }).click()
  const editor = page.locator('#field-editor')
  await box(editor, 'API name').fill(field.apiName)
  await box(editor, 'Label').fill(field.label)
  await box(editor, 'Type').selectOption(field.type)
  if (field.required) await tick(editor, 'Required').check()
  if (field.helpText) await box(editor, 'Help text').fill(field.helpText)
  if (field.type === 'reference') await box(editor, 'References').selectOption(field.referenceTo!)
  if (field.type === 'formula') await box(editor, 'Formula').fill(field.formula!)
  if (field.rollup) await fillRollup(page, editor, field.rollup)
  if (field.options) {
    for (const option of field.options) {
      await editor.getByRole('button', { name: 'Add value' }).click()
      const row = editor.locator('.toolbar').filter({ has: page.locator(`input${worded('placeholder', 'value')}`) }).last()
      await row.locator(`input${worded('placeholder', 'value')}`).fill(apiNameFrom(option))
      await row.locator(`input${worded('placeholder', 'Label')}`).fill(option)
    }
  }
  await editor.getByRole('button', { name: 'Apply' }).click()
  await expect(editor).toHaveCount(0)
}

/** Adds an access rule to a private object: which user groups get to see
 *  its records, and whether they may edit them too. The groups must already
 *  exist, and the rule only does anything while the object is private. */
export async function addAccessRule(page: Page, rule: AccessRuleSpec) {
  await page.getByRole('button', { name: 'Add access rule' }).click()
  const editor = card(page, 'New access rule')
  await box(editor, 'Label').fill(rule.label)
  for (const name of rule.groups) {
    const pick = editor.locator('.group-picks label.pick').filter({ hasText: name })
    await expect(pick, `${name} offered to the rule`).toHaveCount(1)
    await pick.locator('input[type=checkbox]').check()
  }
  await box(editor, 'They can').selectOption({ label: rule.access })
  for (const [i, filter] of (rule.filters ?? []).entries()) {
    await editor.getByRole('button', { name: 'Add filter' }).click()
    const row = editor.locator('.toolbar', { has: page.getByLabel('Operator') }).nth(i)
    await row.getByLabel('Field').selectOption({ label: filter.field })
    await row.getByLabel('Operator').selectOption({ label: filter.op })
    if (filter.value !== undefined) await filterValue(row, filter.value)
  }
  if (rule.inactive) await tick(editor, 'Active').uncheck()
  await editor.getByRole('button', { name: 'Apply' }).click()
  await expect(editor).toHaveCount(0)
}

/** Puts access rules on an object, once the user groups they name exist. */
export async function addAccessRules(page: Page, apiName: string, rules: AccessRuleSpec[]) {
  await open(page, `/admin/objects/${apiName}`)
  await expect(page.locator('.page-header').getByRole('button', { name: 'Save object' })).toBeVisible()
  for (const rule of rules) await addAccessRule(page, rule)
  await saveObject(page)
}

/** Gives a filter its value: picked from the list for a field with
 *  choices, such as a picklist, and typed for any other. */
async function filterValue(row: Locator, value: string) {
  const box = row.getByLabel('Value')
  if (await box.evaluate((el) => el.tagName === 'SELECT')) await box.selectOption(value)
  else await box.fill(value)
}

/** The roll-up part of the field editor: what it counts, how, and which
 *  related records. */
export async function fillRollup(page: Page, editor: Locator, rollup: RollupSpec) {
  await editor.locator('#rollup-object').selectOption({ label: rollup.of })
  if (rollup.via) await editor.locator('#rollup-via').selectOption({ label: rollup.via })
  await editor.locator('#rollup-function').selectOption({ label: rollup.fn })
  if (rollup.field) await editor.locator('#rollup-field').selectOption({ label: rollup.field })
  if (rollup.by) await editor.locator('#rollup-order').selectOption({ label: rollup.by })
  for (const [i, filter] of (rollup.filters ?? []).entries()) {
    await editor.getByRole('button', { name: 'Add filter' }).click()
    const row = editor.locator('.toolbar', { has: page.getByLabel('Operator') }).nth(i)
    await row.getByLabel('Field').selectOption({ label: filter.field })
    await row.getByLabel('Operator').selectOption({ label: filter.op })
    if (filter.value !== undefined) await filterValue(row, filter.value)
  }
}

/** Adds roll-up fields to an object whose related objects now exist. */
export async function addRollups(page: Page, apiName: string, fields: FieldSpec[]) {
  await open(page, `/admin/objects/${apiName}`)
  await expect(page.locator('.page-header').getByRole('button', { name: 'Save object' })).toBeVisible()
  for (const field of fields) await addField(page, field)
  await saveObject(page)
}

/** Puts fields on an object's page, in a section of its own or the first. */
export async function addToLayout(page: Page, apiName: string, fields: string[], section?: string) {
  await open(page, `/admin/objects/${apiName}/layout`)
  await expect(page.locator('.page-header').getByRole('button', { name: 'Save layout' })).toBeVisible()
  if (section) {
    await page.getByRole('button', { name: 'Add section' }).click()
    await page.locator('.card input.form-control').filter({ hasNot: page.locator('[placeholder]') }).last().fill(section)
  }
  const target = section
    ? page.locator('.card').filter({ has: page.locator('option', { hasText: 'Add field…' }) }).last()
    : page.locator('.card').filter({ has: page.locator('option', { hasText: 'Add field…' }) }).first()
  for (const field of fields) {
    await target.locator('select').filter({ has: page.locator('option', { hasText: 'Add field…' }) }).selectOption(field)
  }
  await page.locator('.page-header').getByRole('button', { name: 'Save layout' }).click()
  await landed(page, () => expect(page.locator('.alert-primary', { hasText: /saved/i })).toBeVisible())
}

/** Adds lists of child records to the bottom of an object's page, such as
 *  a shift's signups. New objects' pages have none until an admin adds
 *  them. */
export async function addRelatedLists(page: Page, apiName: string, lists: RelatedListSpec[]) {
  await open(page, `/admin/objects/${apiName}/layout`)
  await expect(page.locator('.page-header').getByRole('button', { name: 'Save layout' })).toBeVisible()
  for (const list of lists) {
    // Adding a lookup already gave the parent a list of its children, so
    // the admin changes that one's columns instead of adding a second.
    const editors = page.locator('.related-list-editor')
    let editor = editors.last()
    let found = false
    for (let i = 0; i < await editors.count(); i++) {
      const it = editors.nth(i)
      const selects = it.locator('select')
      const child = await selects.first().locator('option:checked').innerText()
      const via = await selects.nth(1).locator('option:checked').innerText()
      if (child.trim() === list.child && (!list.via || via.trim() === list.via)) {
        editor = it
        found = true
        break
      }
    }
    if (found) {
      const extra = editor.locator('.field-token').nth(1).getByRole('button', { name: '×' })
      while (await editor.locator('.field-token').count() > 1) await extra.click()
    } else {
      await page.getByRole('button', { name: 'Add related list' }).click()
      editor = editors.last()
      await editor.locator('select').first().selectOption({ label: list.child })
      if (list.via) await editor.locator('select').nth(1).selectOption({ label: list.via })
    }
    const kept = (await editor.locator('.field-token').allInnerTexts()).map((t) => t.replace(/^\s*\d+\s*/, '').replace(/[‹›×]/g, '').trim())
    for (const column of (list.columns ?? []).filter((c) => !kept.includes(c))) {
      await editor.locator('input[type=search]').fill(column)
      await editor.locator('.lookup-results > div', { hasText: new RegExp(`^\\s*${escapeRegex(column)}\\s*$`) }).first().click()
    }
    await editor.locator('input[type=search]').blur()
  }
  await page.locator('.page-header').getByRole('button', { name: 'Save layout' }).click()
  await landed(page, () => expect(page.locator('.alert-primary', { hasText: /saved/i })).toBeVisible())
}

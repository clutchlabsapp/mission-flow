// Setup › Forms: a public form's questions, record lookups, calculations
// and rules, its statuses, and the access rules that let user groups work
// its entries.
import { type Locator, type Page, expect } from '@playwright/test'
import { addAccessRule } from './objects.ts'
import { card, escapeRegex, landed, open } from '../ui/basics.ts'
import type { FormSpec, QuestionSpec } from '../spec.ts'

/** The form builder's words for each kind of answer. */
const KINDS: Record<QuestionSpec['type'], string> = {
  text: 'Short answer', textarea: 'Paragraph', email: 'Email', phone: 'Phone', url: 'Web address',
  number: 'Number', currency: 'Amount of money', percent: 'Percent', checkbox: 'Tick box',
  date: 'Date', datetime: 'Date and time', picklist: 'Pick one', multipicklist: 'Pick several',
  repeat: 'Repeating rows', formula: 'Calculated', reference: 'Record lookup', autoNumber: 'Short answer',
}

/** Writes a formula into the box a rule opens. */
async function writeFormula(page: Page, rule: Locator, formula: string) {
  await rule.locator('select').selectOption('formula')
  const dialog = page.getByRole('dialog')
  await dialog.locator('textarea').fill(formula)
  await dialog.getByRole('button', { name: 'Save formula' }).click()
  await expect(dialog).toHaveCount(0)
}

async function fillQuestion(page: Page, block: Locator, q: QuestionSpec) {
  await block.locator('input[id$="-label"]').first().fill(q.label)
  await block.locator('select[id$="-type"]').first().selectOption({ label: KINDS[q.type] })
  if (q.name) await block.locator('input[id$="-name"]').first().fill(q.name)
  if (q.options) {
    const choices = block.locator('input[id$="-choices"]').first()
    await choices.fill(q.options.join(', '))
    await choices.blur()
  }
  if (q.formula) await block.locator('input[id$="-formula"]').first().fill(q.formula)
  if (q.shownAs) await block.locator('select[id$="-result"]').first().selectOption({ label: q.shownAs })
  if (q.lookupOf) await block.locator('select[id$="-object"]').first().selectOption(q.lookupOf)
  for (const [heading, labels] of [['Show each choice as', q.lookupShows], ['Formulas can read', q.lookupReads]] as const) {
    const list = block.locator('.field', { has: page.locator('.label', { hasText: heading }) }).first()
    // Each choice reads "<label> <apiName>", so match the label's own text.
    for (const label of labels ?? []) {
      await list.locator('label.check', { has: page.locator('span', { hasText: new RegExp(`^${escapeRegex(label)}$`) }) }).locator('input').check()
    }
  }
  const rules = block.locator('.question-rules').first()
  if (q.required) await rules.locator('.rule', { hasText: 'Required' }).locator('select').selectOption('yes')
  if (q.shownWhen) await writeFormula(page, rules.locator('.rule', { hasText: 'Hidden' }), `NOT(${q.shownWhen})`)
  if (q.hidden) await rules.locator('.rule', { hasText: 'Hidden' }).locator('select').selectOption('yes')
  if (q.defaultFormula) await writeFormula(page, rules.locator('.rule', { hasText: 'Default' }), q.defaultFormula)
  if (q.type === 'repeat') {
    for (const [ci, row] of (q.rows ?? []).entries()) {
      if ((await block.locator('.column').count()) <= ci) await block.getByRole('button', { name: 'Add to each row' }).click()
      const column = block.locator('.column').nth(ci)
      await column.getByLabel('Row field label').fill(row.label)
      if (row.name) await column.getByLabel('Row field name').fill(row.name)
      await column.getByLabel('Row field kind').selectOption({ label: KINDS[row.type] })
      if (row.options) {
        await column.getByLabel('Choices').fill(row.options.join(', '))
        await column.getByLabel('Choices').blur()
      }
      if (row.formula) await column.getByLabel('Work it out as').fill(row.formula)
      if (row.lookupOf) await column.locator('select[id$="-object"]').selectOption(row.lookupOf)
      if (row.required) await column.locator('.rule', { hasText: 'Required' }).locator('select').selectOption('yes')
    }
  }
}

export async function createForm(page: Page, form: FormSpec): Promise<string> {
  await open(page, '/admin/forms/new')
  await page.locator('#form-name').fill(form.name)
  await page.locator('#form-slug').fill(form.slug)
  await page.locator('#form-title').fill(form.title)
  for (const q of form.questions) {
    await page.getByRole('button', { name: 'Add a question' }).first().click()
    await fillQuestion(page, page.locator('.question').last(), q)
  }
  if (form.statuses) {
    const statuses = card(page, 'Statuses')
    const rows = statuses.locator('.status-row')
    while ((await rows.count()) < form.statuses.length) await statuses.getByRole('button', { name: 'Add a status' }).click()
    while ((await rows.count()) > form.statuses.length) await rows.last().getByRole('button', { name: 'Remove' }).click()
    for (const [i, status] of form.statuses.entries()) await rows.nth(i).locator('input').fill(status)
  }
  // Entries belong to the person who filled the form in, so a group has to
  // be told it may work them, exactly as a private object's records do.
  for (const rule of form.entryRules ?? []) await addAccessRule(page, rule)
  if (form.confirmation) {
    const c = form.confirmation
    const email = card(page, 'Confirmation email')
    await email.getByLabel('Email a confirmation to the person who fills it in').check()
    const from = email.locator('#confirm-from')
    const account = (await from.locator('option').allInnerTexts()).find((t) => t.trim().startsWith(`${c.account} (`))
    await from.selectOption({ label: account!.trim() })
    await email.locator('#confirm-to').selectOption({ label: c.to })
    await email.locator('#confirm-subject').fill(c.subject)
    await email.locator('#confirm-body').fill(c.message)
    if (c.attachPdf) await email.getByLabel('Attach a PDF of their answers').check()
  }
  if (form.payment) {
    const p = form.payment
    const payment = card(page, 'Payment')
    await payment.getByLabel('Ask each person to pay once their entry is saved').check()
    const plugin = payment.locator('#pay-plugin')
    const choice = (await plugin.locator('option').allInnerTexts()).find((t) => t.trim().replace(/ \(off\)$/, '') === p.plugin)
    await plugin.selectOption({ label: choice!.trim() })
    await payment.locator('#pay-currency').selectOption(p.currency)
    await payment.locator('#pay-description').fill(p.description)
    if (p.amountQuestion) {
      await payment.getByLabel('The amount they enter in a question').check()
      await payment.locator('#pay-question').selectOption({ label: p.amountQuestion })
    } else {
      await payment.getByLabel('A fixed amount').check()
      await payment.locator('#pay-amount').fill(p.amount!)
    }
  }
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await landed(page, () => page.waitForURL(/\/admin\/forms\/[0-9A-Fa-f-]{36}$/))
  return page.url().split('/').pop()!
}

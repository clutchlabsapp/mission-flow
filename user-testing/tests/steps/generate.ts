// The generators: weeks of work played out side by side (each model's
// play.ts), then checked against what was entered.
import { createBdd } from 'playwright-bdd'
import * as artsCenter from '../../models/arts-center/play.ts'
import * as foodBank from '../../models/food-bank/play.ts'
import * as youthMentoring from '../../models/youth-mentoring/play.ts'
import { expect, test } from '../../lib/fixtures.ts'
import { Ledger, type Play } from '../../lib/generate.ts'
import { openView, viewTotal } from '../../lib/ui/views.ts'
import type { Page } from '@playwright/test'

const PLAYS: Record<string, { play(on: Play): Promise<void>; totals(page: Page, ledger: Ledger): Promise<void> }> = {
  'arts-center': artsCenter,
  'food-bank': foodBank,
  'youth-mentoring': youthMentoring,
}

/** With the scenario's ledger of what was entered. */
export const ledgerTest = test.extend<{ ledger: Ledger }>({
  ledger: async ({}, use, info) => {
    const ledger = new Ledger()
    await use(ledger)
    await info.attach('ledger', { body: String(ledger) })
  },
})
const { When, Then } = createBdd(ledgerTest)

When(/^I play out every week at the .+$/, async ({ browser, baseURL, rand, ledger, model }) => {
  await PLAYS[model.folder].play({ browser, url: baseURL!, rand, ledger })
})

Then('every view in the model has records', async ({ page, model }) => {
  for (const { name } of model.spec.views) {
    await openView(page, name)
    expect.soft(await viewTotal(page), `${name} has rows`).toBeGreaterThan(0)
  }
})

Then('every total matches what was entered', ({ page, model, ledger }) => PLAYS[model.folder].totals(page, ledger))

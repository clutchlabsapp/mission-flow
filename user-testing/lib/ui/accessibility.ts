// Checks a screen against the WCAG rules a machine can check, using axe:
// whether controls have names, whether text stands far enough apart from
// its background, whether the page has landmarks, whether hidden things
// can still be reached by keyboard, and so on. A clean run is a floor,
// not a pass: whether a name is the useful one, or whether a screen reads
// well aloud, still takes a person to judge.
//
// Each screen is read in the light theme, then its text contrast again in
// the dark one: the colours are all that differs between the two.
//
// A screen that breaks a rule is a soft failure: the test carries on to
// its end, so the steps after it still get tested and every screen's
// problems are reported, and then fails. `A11Y=survey npm test` writes
// what every screen gets wrong to .runs/a11y.tsv and fails nothing. That
// is how the list of what to fix gets made; the default, failing, is what
// keeps it fixed. It goes in .runs, not
// test-results, because Playwright empties the latter before each run.
import { appendFileSync, mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { AxeBuilder } from '@axe-core/playwright'
import { type Page, expect } from '@playwright/test'
import { HERE } from '../server.ts'

/** The axe rules that found something, with the elements each one hit. */
type Findings = Awaited<ReturnType<AxeBuilder['analyze']>>['violations']

/** Set to `survey` to collect every screen's problems and keep going. */
const SURVEY = process.env.A11Y === 'survey'
const REPORT = join(HERE, '.runs/a11y.tsv')
const HEADER = '# rule\timpact\tscreen\twhat axe pointed at\twhy axe said it\tthe element itself\n'

/** The screens this worker has looked at. A survey run writes them as
 *  comment lines, so a report with no findings says the screens were read
 *  rather than that axe never ran. */
const seen = new Set<string>()

/** axe reads colours as the browser holds them at that one instant, and
 *  Bootstrap fades a button's colours over 150ms: the status filter buttons
 *  on an entries screen swap between primary and outline when the filter
 *  changes, so axe can sample one mid-fade and report a ratio no one ever
 *  reads. This freezes the screen so the colours axe measures are the ones
 *  the screen settles on. */
const FROZEN = '*, *::before, *::after { transition: none !important; animation: none !important; }'

/** A screen's address, without its port, and with record ids folded
 *  together, so the same screen from different workers counts once. */
function screen(url: string): string {
  const { pathname } = new URL(url)
  return pathname.replace(/[0-9A-Fa-f-]{20,}/g, '*id*').replace(/\/+$/, '') || '/'
}

/** What axe found, as lines a person can act on. */
function describe(where: string, found: Findings): string {
  const lines = [`\n${where} breaks ${found.length} WCAG rule(s):`]
  for (const rule of found) {
    lines.push(`  ${rule.id} (${rule.impact}, ${rule.nodes.length}×): ${rule.help}`)
    for (const node of rule.nodes.slice(0, 2)) {
      lines.push(`    at ${node.target.join(' ')}`)
      if (node.failureSummary) lines.push(`    ${node.failureSummary.replace(/\s+/g, ' ')}`)
    }
    if (rule.nodes.length > 2) lines.push(`    … and ${rule.nodes.length - 2} more`)
  }
  return lines.join('\n')
}

/** Shows the screen in the light or dark theme, the way a person's device
 *  asks for it, and waits for the app to follow. */
async function showIn(page: Page, theme: 'light' | 'dark') {
  await page.emulateMedia({ colorScheme: theme })
  await page.waitForFunction((t) => document.documentElement.dataset.theme === t, theme, { timeout: 5_000 })
}

/** Runs axe over the screen as it has settled, in the light theme and then,
 *  for contrast, in the dark one. What it finds fails the test once the test
 *  has run to its end. In a survey run, writes the screen and its findings to
 *  REPORT instead. `ours` is false for another website that shows one of our
 *  forms: it has no dark theme to follow. */
export async function checkA11y(page: Page, ours = true) {
  // Frozen only while axe reads, then thawed, so the rest of the test runs
  // on the screen as a person has it.
  const freeze = await page.addStyleTag({ content: FROZEN })
  let light: Findings
  let dark: Findings = []
  try {
    light = (await new AxeBuilder({ page }).analyze()).violations
    if (ours) {
      try {
        await showIn(page, 'dark')
        dark = (await new AxeBuilder({ page }).withRules(['color-contrast']).analyze()).violations
      } finally {
        await showIn(page, 'light')
      }
    }
  } finally {
    await freeze.evaluate((tag) => (tag as Element).remove()).catch(() => {})
  }
  report(page.url(), light)
  if (ours) report(page.url(), dark, ' (dark theme)')
}

/** Fails the test for what axe found, or notes it in a survey run. */
function report(url: string, found: Findings, theme = '') {
  if (!SURVEY) {
    expect.soft(found.length, describe(url + theme, found)).toBe(0)
    return
  }
  mkdirSync(join(HERE, '.runs'), { recursive: true })
  // `wx` so two workers starting at once can't truncate each other's lines.
  try {
    writeFileSync(REPORT, HEADER, { flag: 'wx' })
  } catch {}
  const where = screen(url) + theme
  if (!seen.has(where)) {
    seen.add(where)
    appendFileSync(REPORT, `# checked\t${where}\n`)
  }
  for (const rule of found) {
    for (const node of rule.nodes) {
      // The last two columns make a line actionable rather than a pointer:
      // axe's own reason (the colours and ratio behind a contrast complaint,
      // the name a control is missing) and the element as the browser sent
      // it, so the classes and attributes that axe saw are there to read.
      const why = (node.failureSummary ?? '').replace(/\s+/g, ' ')
      const html = (node.html ?? '').replace(/\s+/g, ' ').slice(0, 160)
      appendFileSync(REPORT, `${rule.id}\t${rule.impact ?? ''}\t${where}\t${node.target.join(' ')}\t${why}\t${html}\n`)
    }
  }
}

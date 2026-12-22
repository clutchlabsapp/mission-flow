// Arts center process 8: the exhibition team reads the season records. Exhibitions
// are private, so at first the education director who logged one is the only person
// who can open it. An access rule set up with the model shares the records of at
// least 100 visitors with the leadership group, and the development director sits
// in the group inside that one: they read the bigger record and not the smaller,
// while the front desk, who may open Exhibitions but is only in the desk group
// that no record rule shares with, reads neither.
// A second rule, added at the object while this test runs, shares every season record
// with the inner group alone: the development director now reads both, and the
// front desk still reads none.
//
// Varies each run: the two titles, the attendance figures either side of the 100
// line, the opening date, and which record each reader tries first.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { card, isoDate, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { newRecord, shown } from '../../../lib/ui/records.ts'
import { search } from '../../../lib/ui/search.ts'
import { figure } from '../../../lib/ui/views.ts'
import { addAccessRule, saveObject } from '../../../lib/admin/objects.ts'
import { ATTENDANCE_BAR, SEASON_RULE, TEAM_GROUP, PASSWORD } from '../spec.ts'

const EDUCATION = 'priya@arts.example.org'
const DEVELOPMENT = 'tomas@arts.example.org'
const FRONT_DESK = 'rosa@arts.example.org'
const TEAM_RULE = 'The team reads every season record'

test('the exhibition team reads the season records', async ({ page, rand }) => {
  test.setTimeout(8 * 60_000)
  const titles = rand.pick([
    ['Kiln-fired vessels', 'Watercolours of the bay'],
    ['Woven reed baskets', 'Steel and driftwood'],
    ['Prints from the co-op', 'Clay and copper'],
  ])
  const big = ATTENDANCE_BAR + rand.int(15, 140)
  const small = rand.int(5, ATTENDANCE_BAR - 10)
  const opens = isoDate(new Date(Date.now() + rand.int(3, 25) * 86_400_000))
  // Which of the two records a reader tries first, so a rule that let both
  // through cannot be mistaken for one that lets only the first through.
  const order = rand.pick([[0, 1], [1, 0]])
  test.info().annotations.push({
    type: 'varies',
    description: `${titles.join(' and ')} at ${big} and ${small} visitors, opening ${opens}; `
      + `${titles[order[0]]} read first`,
  })

  const ids: string[] = []

  /** A record the reader may open: its own page shows the attendance on it. */
  async function showsRecord(title: string, id: string, attendance: number) {
    await open(page, `/o/exhibition/${id}`)
    expect(await shown(page, 'Title'), 'the title on screen').toBe(title)
    expect(figure(await shown(page, 'Attendance')), `visitors of ${title}`).toBe(attendance)
  }

  /** A record the reader may not: no search row, and its address refuses. */
  async function hidesRecord(title: string, id: string) {
    const rows = await search(page, title, 'Exhibitions')
    expect(await rows.count(), `search finds no ${title}`).toBe(0)
    await open(page, `/o/exhibition/${id}`)
    const alert = page.locator('.alert.alert-danger')
    await expect(alert, `${title} refuses to open`).toBeVisible()
    expect(await alert.innerText(), 'the reason on screen').toContain('You do not have access')
  }

  /** Signs in as `email` and checks which of the two records they may read. */
  async function reads(email: string, visible: boolean[]) {
    await signIn(page, email, PASSWORD)
    for (const i of order) {
      if (visible[i]) await showsRecord(titles[i], ids[i], [big, small][i])
      else await hidesRecord(titles[i], ids[i])
    }
    await signOut(page)
  }

  await test.step('the education director logs two exhibitions, one under the line', async () => {
    await signIn(page, EDUCATION, PASSWORD)
    for (const [i, title] of titles.entries()) {
      ids.push(await newRecord(page, 'exhibition', {
        Title: title,
        Opens: opens,
        Attendance: [big, small][i],
      }))
    }
    await signOut(page)
  })

  await test.step('the development director reads the big one through the group inside', async () => {
    // Tomás Ruiz is in the exhibition team only; the rule shares with the
    // leadership group, so it reaches him through the group inside.
    await reads(DEVELOPMENT, [true, false])
  })

  await test.step('the front desk, in the desk group only, reads neither', async () => {
    await reads(FRONT_DESK, [false, false])
  })

  await test.step('a rule for the team alone brings the smaller one', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/objects/exhibition')
    const rules = card(page, 'Access rules')
    await expect(rules.locator('table tbody tr').first(), 'the rule set up with the model')
      .toContainText(SEASON_RULE)
    await addAccessRule(page, { label: TEAM_RULE, groups: [TEAM_GROUP], access: 'Read only' })
    await saveObject(page)
    await signOut(page)
    await reads(DEVELOPMENT, [true, true])
    await reads(FRONT_DESK, [false, false])
  })
})

// Arts center process 11: the education director reworks a view and a
// dashboard. They make a view of every course and a dashboard that counts
// them, then find they only care about the larger classes: they add a
// filter to the view, and rename the tile and add a second one to match.
// The tile must follow the changed view.
//
// Both stay private to them, so no one else's lists change.
//
// Varies each run: how many places make a class a large one.
import { expect, test } from '../../../lib/fixtures.ts'
import { createDashboard, createView } from '../../../lib/admin/reports.ts'
import { box, card, landed, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { openDashboard, tile, tileFigure, tileTitles } from '../../../lib/ui/dashboards.ts'
import { cell, openView, viewTotal } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'
import { COURSES } from '../starter.ts'

const EDUCATION = 'priya@arts.example.org'

test('the education director reworks a view and a dashboard', async ({ page, rand }) => {
  const places = rand.pick([8, 10, 12, 15])
  const id = rand.int(1000, 9999)
  const VIEW = `Courses by size ${id}`
  const DASHBOARD = `Class sizes ${id}`
  const large = COURSES.filter((c) => c.capacity >= places)
  const small = COURSES.filter((c) => c.capacity < places)
  test.info().annotations.push({ type: 'varies', description: `a large class has ${places} places or more` })

  let all = 0
  await test.step('they make a view of every course, and a dashboard that counts them', async () => {
    await signIn(page, EDUCATION, PASSWORD)
    await createView(page, { name: VIEW, object: 'course', columns: ['Course title', 'Capacity', 'Room'] })
    await createDashboard(page, { name: DASHBOARD, tiles: [{ view: VIEW, drawAs: 'Big number', title: 'Courses' }] })
    await openView(page, VIEW)
    all = await viewTotal(page)
    expect(all).toBeGreaterThanOrEqual(COURSES.length)
    await openDashboard(page, DASHBOARD)
    expect(await tileFigure(page, 'Courses')).toBe(all)
  })

  let kept = 0
  await test.step(`they edit the view to show only classes of ${places} or more`, async () => {
    await openView(page, VIEW)
    // Read from the view itself: other tests may have added courses.
    const sizes = await page.locator('tbody tr').evaluateAll((rows) => rows.map((r) => Number(r.querySelectorAll('td')[1].textContent)))
    expect(sizes).toHaveLength(all)
    kept = sizes.filter((n) => n >= places).length
    await page.getByRole('main').getByRole('link', { name: 'Edit', exact: true }).click()
    await expect(page.getByRole('heading', { level: 1, name: 'Edit View' })).toBeVisible()
    await expect(box(page, 'View name')).toHaveValue(VIEW)
    await settled(page)
    const filters = card(page, 'Filters')
    await filters.getByRole('button', { name: 'Add filter' }).click()
    const row = filters.locator('.toolbar').first()
    await row.locator('select').nth(0).selectOption({ label: 'Capacity' })
    await row.locator('select').nth(1).selectOption({ label: 'at least' })
    await row.locator('input').fill(String(places))
    await box(page, 'Description').fill(`Classes with ${places} places or more`)
    await settled(page)
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await landed(page, () => page.waitForURL(/\/views\/[0-9A-Fa-f-]{36}$/))
    await openView(page, VIEW)
    expect(await viewTotal(page), 'courses left in the view').toBe(kept)
    for (const course of large) expect(Number(await cell(page, course.title, 'Capacity'))).toBe(course.capacity)
    for (const course of small) await expect(page.locator('tbody tr', { hasText: course.title })).toHaveCount(0)
  })

  await test.step('they edit the dashboard to match', async () => {
    await openDashboard(page, DASHBOARD)
    expect(await tileFigure(page, 'Courses'), 'the tile follows the changed view').toBe(kept)
    await page.getByRole('main').getByRole('link', { name: 'Edit', exact: true }).click()
    await expect(page.getByRole('heading', { level: 1, name: 'Edit Dashboard' })).toBeVisible()
    await expect(page.locator('.tile-editor')).toHaveCount(1)
    await box(page.locator('.tile-editor').first(), 'Title').fill('Large classes')
    await page.getByRole('button', { name: 'Add tile' }).click()
    const added = page.locator('.tile-editor').nth(1)
    await box(added, 'View').selectOption({ label: VIEW })
    await box(added, 'Draw it as').selectOption({ label: 'The view’s own table' })
    await box(added, 'Title').fill('Which ones')
    await settled(page)
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await landed(page, () => page.waitForURL(/\/dashboards\/[0-9A-Fa-f-]{36}$/))
    await openDashboard(page, DASHBOARD)
    expect(await tileTitles(page)).toEqual(['Large classes', 'Which ones'])
    expect(await tileFigure(page, 'Large classes')).toBe(kept)
    for (const course of large) await expect(tile(page, 'Which ones').getByText(course.title, { exact: true })).toBeVisible()
    await signOut(page)
  })
})

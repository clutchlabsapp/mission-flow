// Arts center process 14: a form goes on a partner's website. The admin
// makes a short form and copies the code for each of its two looks from
// the form's Setup page. The partner pastes it into a page on their own
// site, which this test serves from another address. A visitor to each page
// is told what they missed, fills it in and sends it, and the front desk
// finds both entries.
//
// Varies each run: the visitors, and what they ask about.
import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { createForm } from '../../../lib/admin/forms.ts'
import { expect, test } from '../../../lib/fixtures.ts'
import { someone } from '../../../lib/people.ts'
import { ADMIN } from '../../../lib/server.ts'
import { worksEntries } from '../../../lib/spec.ts'
import { checkA11y } from '../../../lib/ui/accessibility.ts'
import { fitsTheScreen, signIn, signOut } from '../../../lib/ui/basics.ts'
import { entry, openEntries } from '../../../lib/ui/entries.ts'
import { fill } from '../../../lib/ui/records.ts'
import { FRONT_DESK_GROUP, PASSWORD } from '../spec.ts'

const LOOKS = [
  { path: '/ours', label: /MissionFlow's look/, sealed: true },
  { path: '/theirs', label: /The site's own look/, sealed: false },
]
/** The partner's own button colour, which only their look should take. */
const PARTNER_BUTTON = 'rgb(120, 20, 60)'

const page_ = (code: string) => `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Harbor Hall</title><style>body { font-family: Georgia, serif; margin: 16px } button { background: ${PARTNER_BUTTON}; color: white }</style></head>
<body><main><p>Harbor Hall is home to the arts center’s open studios.</p>${code}</main></body></html>`

test('a form on a partner’s website', async ({ page, browser, rand }) => {
  const n = rand.int(1000, 9999)
  const form = { name: `Studio visits ${n}`, slug: `visit-${n}` }
  const visits = LOOKS.map((look) => {
    const who = someone(rand)
    return { ...look, name: `${who.full} ${rand.int(100, 999)}`, about: rand.pick(['Ceramics', 'Printing', 'Dance']), people: rand.int(1, 6) }
  })
  test.info().annotations.push({ type: 'varies', description: visits.map((v) => `${v.path}: ${v.about} for ${v.people}`).join('; ') })

  const pages = new Map<string, string>()
  const site = createServer((req, res) => {
    const html = pages.get(req.url!.split('?')[0])
    res.writeHead(html ? 200 : 404, { 'Content-Type': 'text/html; charset=utf-8' }).end(html ?? '')
  })
  await new Promise<void>((done) => site.listen(0, '127.0.0.1', done))
  // By name, not number, so it is another site to the browser as well.
  const partner = `http://localhost:${(site.address() as AddressInfo).port}`

  try {
    await test.step('the admin makes the form and copies its code', async () => {
      await signIn(page, ADMIN.email, ADMIN.password)
      await createForm(page, {
        name: form.name, slug: form.slug, title: 'Visit a studio',
        questions: [
          { label: 'Your name', name: 'visitor', type: 'text', required: true },
          { label: 'Which studio?', name: 'studio', type: 'picklist', options: ['Ceramics', 'Printing', 'Dance'], required: true },
          { label: 'How many of you?', name: 'people', type: 'number' },
        ],
        statuses: ['New', 'Done'],
        entryAccess: [worksEntries(FRONT_DESK_GROUP)],
      })
      const code = page.getByLabel('Code to put the form on another site')
      for (const look of LOOKS) {
        await page.locator('.embed-looks label', { hasText: look.label }).locator('input').check()
        const text = await code.inputValue()
        expect(text).toContain(form.slug)
        expect(text.includes('data-style="page"')).toBe(!look.sealed)
        pages.set(look.path, page_(text))
      }
      await signOut(page)
    })

    for (const visit of visits) {
      await test.step(`a visitor to the partner’s site sends it, in ${visit.sealed ? 'our' : 'the site’s own'} look`, async () => {
        // Not lib/ui/visitor.ts: the address header it sends is one a real
        // browser never adds, so the browser would refuse it across sites.
        const device = await browser.newContext({ baseURL: partner, viewport: page.viewportSize() })
        const tab = await device.newPage()
        const errors: string[] = []
        tab.on('pageerror', (e) => errors.push(e.message))
        await tab.goto(visit.path)
        const drawn = tab.locator('.mf-embed form')
        await expect(tab.getByRole('heading', { name: 'Visit a studio' })).toBeVisible()
        const send = drawn.locator('button[type=submit]')
        const colour = await send.evaluate((b) => getComputedStyle(b).backgroundColor)
        if (visit.sealed) expect(colour, 'the site’s styles stay out').not.toBe(PARTNER_BUTTON)
        else expect(colour, 'the site’s styles apply').toBe(PARTNER_BUTTON)
        await fitsTheScreen(tab)
        await checkA11y(tab, false)

        // Missing answers are pointed out, and nothing is sent.
        await send.click()
        await expect(tab.locator('.mf-embed .thanks')).toHaveCount(0)
        await expect(drawn.locator('[aria-invalid=true], .is-invalid, .field-error, .alert-danger').first()).toBeVisible()

        await fill(tab, drawn, { 'Your name': visit.name, 'Which studio?': visit.about, 'How many of you?': visit.people })
        await send.click()
        await expect(tab.locator('.mf-embed .thanks')).toBeVisible()
        expect(new URL(tab.url()).origin, 'they never leave the site').toBe(partner)
        await checkA11y(tab, false)
        expect(errors).toEqual([])
        await device.close()
      })
    }

    await test.step('the front desk has both entries', async () => {
      await signIn(page, 'rosa@arts.example.org', PASSWORD)
      await openEntries(page, form.name)
      await expect(page.locator('tbody tr')).toHaveCount(visits.length)
      for (const visit of visits) await expect(entry(page, visit.name, visit.about)).toHaveCount(1)
      await signOut(page)
    })
  } finally {
    site.closeAllConnections()
    await new Promise((done) => site.close(done))
  }
})

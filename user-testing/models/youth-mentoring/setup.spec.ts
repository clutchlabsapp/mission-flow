// "Setting up each model": an admin builds the mentoring program through Setup on
// an empty database, then the result is saved for the process tests.
import { createEmailAccount } from '../../lib/admin/email.ts'
import { createForm } from '../../lib/admin/forms.ts'
import { addAccessRules, addRelatedLists, addRollups, addToLayout, createObject } from '../../lib/admin/objects.ts'
import { createGroup } from '../../lib/admin/groups.ts'
import { createHomePage, createSidebar } from '../../lib/admin/pages.ts'
import { createProfile, createUser } from '../../lib/admin/people.ts'
import { createDashboard, createView } from '../../lib/admin/reports.ts'
import { expect, snapshotOf, test } from '../../lib/fixtures.ts'
import { ADMIN } from '../../lib/server.ts'
import { signIn, signOut } from '../../lib/ui/basics.ts'
import { PASSWORD, youthMentoring as model } from './spec.ts'
import { addMentors, addSchools, addYouthAndMatches, handOverMatches } from './starter.ts'
import { MANAGER, RECRUITER } from './work.ts'

test('an admin sets up the mentoring program', async ({ page, org }) => {
  test.setTimeout(15 * 60_000)
  await signIn(page, ADMIN.email, ADMIN.password)
  await test.step('objects, fields and layouts', async () => {
    for (const object of model.objects) await createObject(page, object)
    for (const r of model.rollups ?? []) await addRollups(page, r.object, r.fields)
    for (const layout of model.layouts) await addToLayout(page, layout.object, layout.fields)
    for (const [object, lists] of Object.entries(model.relatedLists ?? {})) await addRelatedLists(page, object, lists)
  })
  await test.step('profiles and users', async () => {
    for (const profile of model.profiles) await createProfile(page, profile)
    for (const user of model.users) await createUser(page, user, PASSWORD)
  })
  // Groups need their people to exist, and access rules need their groups, so
  // both come after the users.
  await test.step('user groups', async () => {
    for (const group of model.userGroups ?? []) await createGroup(page, group)
  })
  await test.step('access rules on private objects', async () => {
    for (const object of model.objects) {
      if (object.accessRules?.length) await addAccessRules(page, object.apiName, object.accessRules)
    }
  })
  await test.step('email accounts', async () => {
    for (const account of model.emailAccounts) await createEmailAccount(page, account)
  })
  await test.step('views and dashboards', async () => {
    for (const view of model.views) await test.step(view.name, () => createView(page, view))
    for (const dashboard of model.dashboards) await test.step(dashboard.name, () => createDashboard(page, dashboard))
  })
  await test.step('public forms', async () => {
    for (const form of model.forms) await test.step(form.name, () => createForm(page, form))
  })
  await test.step('home pages and sidebars', async () => {
    for (const home of model.homePages) await test.step(home.name, () => createHomePage(page, home))
    for (const sidebar of model.sidebars) await test.step(sidebar.name, () => createSidebar(page, sidebar))
  })
  await test.step('first day: schools, cleared mentors, waiting youth and running matches', async () => {
    await addSchools(page)
    await signOut(page)
    await signIn(page, RECRUITER, PASSWORD)
    await addMentors(page)
    await signOut(page)
    await signIn(page, MANAGER, PASSWORD)
    const matches = await addYouthAndMatches(page)
    await signOut(page)
    await signIn(page, ADMIN.email, ADMIN.password)
    await handOverMatches(page, matches)
    await signOut(page)
  })
  await test.step('each person signs in to their own home page and sidebar', async () => {
    for (const user of model.users) {
      const sidebar = model.sidebars.find((s) => s.profiles.includes(user.profile))!
      await signIn(page, user.email, PASSWORD)
      await expect(page.locator('nav.sidebar').getByText(sidebar.groups[0].title, { exact: true }).first()).toBeVisible()
      await expect(page.locator('.alert-danger')).toHaveCount(0)
      await signOut(page)
    }
  })
  await org.snapshot(snapshotOf('youth-mentoring'))
})

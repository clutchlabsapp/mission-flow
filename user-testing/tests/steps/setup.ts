// Building a model through Setup, as an administrator does, from its
// folder's spec.ts, and saving the result for the other tests.
import { join } from 'node:path'
import { createEmailAccount } from '../../lib/admin/email.ts'
import { createForm } from '../../lib/admin/forms.ts'
import { createGroup } from '../../lib/admin/groups.ts'
import { addAccessRules, addRelatedLists, addRollups, addToLayout, createObject } from '../../lib/admin/objects.ts'
import { createHomePage, createSidebar } from '../../lib/admin/pages.ts'
import { createProfile, createUser } from '../../lib/admin/people.ts'
import { createDashboard, createView } from '../../lib/admin/reports.ts'
import { Then, When } from '../../lib/bdd.ts'
import { expect, snapshotOf } from '../../lib/fixtures.ts'
import { SIZE } from '../../lib/generate.ts'
import { SNAPSHOTS } from '../../lib/server.ts'
import { logOut } from '../../lib/session.ts'
import { signIn, signOut } from '../../lib/ui/basics.ts'

/** With their fields and pages. Roll-ups and lists of related records come
 *  after, once the objects they count exist. */
When('I create a new object for every object in the model', async ({ page, model: { spec } }) => {
  for (const object of spec.objects) await createObject(page, object)
  for (const r of spec.rollups ?? []) await addRollups(page, r.object, r.fields)
  for (const layout of spec.layouts) await addToLayout(page, layout.object, layout.fields)
  for (const [object, lists] of Object.entries(spec.relatedLists ?? {})) await addRelatedLists(page, object, lists)
})

When('I create a new profile for every profile in the model', async ({ page, model: { spec } }) => {
  for (const profile of spec.profiles) await createProfile(page, profile)
})

When('I create a new user for every person on staff', async ({ page, model: { spec, password } }) => {
  for (const user of spec.users) await createUser(page, user, password)
})

When('I create a new user group for every group in the model', async ({ page, model: { spec } }) => {
  for (const group of spec.userGroups ?? []) await createGroup(page, group)
})

When('I add an access rule for every rule in the model', async ({ page, model: { spec } }) => {
  for (const { apiName, accessRules } of spec.objects) if (accessRules?.length) await addAccessRules(page, apiName, accessRules)
})

When('I create a new email account for every account in the model', async ({ page, model: { spec } }) => {
  for (const account of spec.emailAccounts) await createEmailAccount(page, account)
})

When('I create a new view for every view in the model', async ({ page, model: { spec } }) => {
  for (const view of spec.views) await createView(page, view)
})

When('I create a new dashboard for every dashboard in the model', async ({ page, model: { spec } }) => {
  for (const dashboard of spec.dashboards) await createDashboard(page, dashboard)
})

When('I create a new form for every public form in the model', async ({ page, model: { spec } }) => {
  for (const form of spec.forms) await createForm(page, form)
})

When('I create a new home page for every home page in the model', async ({ page, model: { spec } }) => {
  for (const home of spec.homePages) await createHomePage(page, home)
})

When('I create a new sidebar for every sidebar in the model', async ({ page, model: { spec } }) => {
  for (const sidebar of spec.sidebars) await createSidebar(page, sidebar)
})

Then('every person on staff signs in to their own home page and sidebar', async ({ page, notes, model: { spec, password } }) => {
  await logOut(page, notes)
  for (const user of spec.users) {
    const sidebar = spec.sidebars.find((s) => s.profiles.includes(user.profile))!
    await signIn(page, user.email, password)
    await expect(page.locator('nav.sidebar').getByText(sidebar.groups[0].title, { exact: true }).first()).toBeVisible()
    await expect(page.locator('.alert-danger')).toHaveCount(0)
    await signOut(page)
  }
})

When('I save this as the starting point for the other tests', ({ org, model }) => org.snapshot(snapshotOf(model.folder)))

When('I save this as a demo', ({ org, model }) => org.snapshot(join(SNAPSHOTS, `${model.folder}-${SIZE}.sqlite`)))

// "Setting up each model": an admin builds the arts center through Setup on
// an empty database, then the result is saved for the process tests.
import { createEmailAccount } from '../../lib/admin/email.ts'
import { createForm } from '../../lib/admin/forms.ts'
import { addToLayout, createObject } from '../../lib/admin/objects.ts'
import { createHomePage, createSidebar } from '../../lib/admin/pages.ts'
import { createProfile, createUser } from '../../lib/admin/people.ts'
import { createDashboard, createView } from '../../lib/admin/reports.ts'
import { snapshotOf, test } from '../../lib/fixtures.ts'
import { ADMIN } from '../../lib/server.ts'
import { signIn } from '../../lib/ui/basics.ts'
import { PASSWORD, artsCenter as model } from './spec.ts'

test('an admin sets up the arts center', async ({ page, org }) => {
  await signIn(page, ADMIN.email, ADMIN.password)
  await test.step('objects, fields and layouts', async () => {
    for (const object of model.objects) await createObject(page, object)
    for (const layout of model.layouts) await addToLayout(page, layout.object, layout.fields)
  })
  await test.step('profiles and users', async () => {
    for (const profile of model.profiles) await createProfile(page, profile)
    for (const user of model.users) await createUser(page, user, PASSWORD)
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
  await org.snapshot(snapshotOf('arts-center'))
})

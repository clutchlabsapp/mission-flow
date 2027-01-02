// Where a scenario runs when it isn't the server its model's tests share.
// Each of these picks the server before the scenario starts (see
// lib/fixtures.ts), so there is little left to do when its turn comes.
import { createBdd } from 'playwright-bdd'
import { TOKEN } from '../../lib/square-stand-in.ts'
import { aloneTest, desktopTest, mailTest, onlineTest, pluginTest, releasesTest, squareTest, ssoTest } from '../../lib/fixtures.ts'

createBdd(aloneTest).Given('a new copy of MissionFlow just for this test', async ({ own: _ }) => {})
createBdd(onlineTest).Given('a new copy of MissionFlow that can reach the plugin catalog', async ({ own: _ }) => {})
createBdd(pluginTest).Given('a new copy of MissionFlow with the Grant Tracking plugin turned off', async ({ own: _ }) => {})
createBdd(releasesTest).Given('a new copy of MissionFlow whose plugins are released on this machine', async ({ own: _ }) => {})
createBdd(squareTest).Given('a new copy of MissionFlow with a pretend Square', async ({ own: _, notes }) => {
  notes.keep('squareToken', TOKEN)
})
createBdd(ssoTest).Given('a new copy of MissionFlow with a pretend identity provider', async ({ own: _ }) => {})
createBdd(mailTest).Given('a new copy of MissionFlow that keeps the email it sends', async ({ own: _ }) => {})
createBdd(desktopTest).Given('a new install of the desktop app', async ({ desktop: _ }) => {})

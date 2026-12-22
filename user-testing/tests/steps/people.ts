// The made-up people in a scenario. Making one up adds nothing to
// MissionFlow: that takes "I create a new Supporter, {member}".
import { Given, When } from '../../lib/bdd.ts'
import { contact } from '../../lib/people.ts'
import { newRecord } from '../../lib/ui/records.ts'

Given('a new person, {someone}', ({ notes }, name: string) => { notes.newPerson(name) })

Given('a new person with no email or phone, {someone}', ({ notes }, name: string) => { notes.newPerson(name, { reachable: false }) })

/** So a search of any list finds only them. */
Given('a new person with a surname no one else has, {someone}', ({ notes }, name: string) => {
  const p = notes.newPerson(name)
  const last = `${p.last}-${notes.text('{n}')}`
  notes.meet(name, { ...p, last, full: `${p.first} ${last}` })
})

Given("a new relative of {someone}'s, {someone}", ({ notes }, of: string, name: string) => {
  notes.newPerson(name, { last: notes.person(of).last })
})

const TYPES = '(Supporter|Program Participant|Volunteer)'

When(new RegExp(`^I create a new ${TYPES}, \\{(\\w+)\\}$`), async ({ page, notes }, type: string, name: string) => {
  const p = notes.person(name)
  notes.remember('Person', p.full, await newRecord(page, 'person', { ...contact(p), Type: type }))
})

When(new RegExp(`^I create a new ${TYPES}, \\{(\\w+)\\}, in the group "([^"]+)"$`), async ({ page, notes }, type: string, name: string, group: string) => {
  const p = notes.person(name)
  notes.remember('Person', p.full, await newRecord(page, 'person', { ...contact(p), Type: type, 'Primary Group': { find: notes.text(group) } }))
})

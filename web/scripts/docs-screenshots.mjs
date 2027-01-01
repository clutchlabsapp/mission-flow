#!/usr/bin/env node
// Retakes the screenshots in docs/images.
//
//   make docs-screenshots              # builds the web app and server, then runs this
//   node web/scripts/docs-screenshots.mjs [name ...]   # only these images, e.g. home view-builder
//
// It starts its own server on a throwaway SQLite database, fills it with the
// sample organisation the docs talk about (the Chen family, Bright Futures
// Foundation, the Spring Gala…) through the API, and photographs each screen.
// Nothing touches your own database.
//
// Needs a built web app (web/dist) and server (bin/mission-flow, or set
// APP_BIN), and Playwright's Chromium (`npx playwright install chromium`, once)
// — or set CHROMIUM_PATH to use a Chromium you already have.

import { execFileSync, spawn } from 'node:child_process'
import { createHmac } from 'node:crypto'
import { mkdtempSync, readFileSync, rmSync, existsSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright'
import { createServer } from 'node:http'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '../..')
const OUT = join(ROOT, 'docs/images')
const FIXTURES = join(ROOT, 'web/scripts/docs-fixtures')
const APP = process.env.APP_BIN ?? join(ROOT, 'bin/mission-flow')
const WEB_ROOT = join(ROOT, 'web/dist')
const PORT = Number(process.env.DOCS_PORT ?? 8189)
const BASE = `http://127.0.0.1:${PORT}`
const ADMIN = { email: 'admin@missionflow.local', password: 'docs-screenshots-only' }
const only = new Set(process.argv.slice(2))

for (const [path, hint] of [[APP, 'cd server && go build -o ../bin/mission-flow .'], [join(WEB_ROOT, 'index.html'), 'cd web && npm run build']]) {
  if (!existsSync(path)) {
    console.error(`Missing ${path} — run \`${hint}\` first (or \`make docs-screenshots\`).`)
    process.exit(1)
  }
}

// --- the server ---------------------------------------------------------------

const work = mkdtempSync(join(tmpdir(), 'mission-flow-docs-'))
const env = {
  ...process.env,
  DATABASE_URL: `sqlite://${join(work, 'docs.sqlite')}`,
  WEB_ROOT,
  PORT: String(PORT),
  ADMIN_EMAIL: ADMIN.email,
  ADMIN_PASSWORD: ADMIN.password,
  EVENT_LAG_SECONDS: '0',
  // Email is logged and marked sent, so the send log fills without sending.
  EMAIL_DELIVERY: 'log',
  // So the field editor offers encryption, as it does on a server with a key.
  ENCRYPTION_KEY: 'docs-screenshots-key-not-for-real-use',
}
execFileSync(APP, ['migrate'], { env, cwd: work, stdio: 'ignore' })
execFileSync(APP, ['seed'], { env, cwd: work, stdio: 'ignore' })
const server = spawn(APP, ['serve', '--hostname', '127.0.0.1'], { env, cwd: work, stdio: 'ignore' })

function stop() {
  server.kill()
  rmSync(work, { recursive: true, force: true })
}
process.on('exit', stop)
process.on('SIGINT', () => process.exit(130))

for (let i = 0; ; i++) {
  try {
    if ((await fetch(`${BASE}/health`)).ok) break
  } catch { /* not up yet */ }
  if (i > 100) throw new Error('The server did not start')
  await new Promise((r) => setTimeout(r, 200))
}

// --- the API, as the administrator ----------------------------------------------

let cookie = ''
async function call(method, path, body, { form } = {}) {
  const res = await fetch(`${BASE}/api${path}`, {
    method,
    headers: { cookie, ...(body && !form ? { 'content-type': 'application/json' } : {}) },
    body: form ?? (body ? JSON.stringify(body) : undefined),
  })
  const set = res.headers.getSetCookie?.() ?? []
  if (set.length) cookie = set.map((c) => c.split(';')[0]).join('; ')
  const text = await res.text()
  if (!res.ok) throw new Error(`${method} ${path}: ${res.status} ${text}`)
  return text ? JSON.parse(text) : null
}
const get = (path) => call('GET', path)
const post = (path, body) => call('POST', path, body)
const patch = (path, body) => call('PATCH', path, body)
const put = (path, body) => call('PUT', path, body)
const create = async (object, data) => (await post(`/records/${object}`, { data })).id

function upload(path, file, type) {
  const form = new FormData()
  form.append('file', new Blob([readFileSync(join(FIXTURES, file))], { type }), file)
  return call('POST', path, null, { form })
}

/** The 6-digit code an authenticator app would show for a base32 secret, for
 *  the 30-second step `step` ahead of now. */
function totp(secret, step = 0) {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'
  let bits = ''
  for (const ch of secret.replace(/[\s=]/g, '').toUpperCase()) bits += alphabet.indexOf(ch).toString(2).padStart(5, '0')
  const key = Buffer.from(bits.match(/.{8}/g).map((b) => parseInt(b, 2)))
  const counter = Buffer.alloc(8)
  counter.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30000) + step))
  const hash = createHmac('sha1', key).update(counter).digest()
  const at = hash[hash.length - 1] & 0xf
  return String((hash.readUInt32BE(at) & 0x7fffffff) % 1e6).padStart(6, '0')
}

// The Admin profile requires two-step sign-in, so the first sign-in sets it
// up, as a new administrator would, with the secret the app hands out.
const signIn = await post('/auth/login', ADMIN)
if (signIn?.mfa === 'enroll') {
  const setup = await post('/auth/mfa/setup', { ticket: signIn.ticket })
  ADMIN.secret = setup.secret
  await post('/auth/mfa/confirm', { ticket: signIn.ticket, code: totp(setup.secret) })
}

// --- the sample organisation --------------------------------------------------

const ids = {}

// Two formula fields on Transaction, placed in its Attribution section.
const transactionSchema = await get('/admin/objects/transaction')
transactionSchema.fields.push(
  { apiName: 'donorGroup', label: 'Donor Group', type: 'formula', formula: 'group.name', formulaReturnType: 'text' },
  { apiName: 'donorCity', label: 'Donor City', type: 'formula', formula: 'person.primaryGroup.city', formulaReturnType: 'text' },
)
await put('/admin/objects/transaction', transactionSchema)
const transactionLayout = await get('/admin/layouts/transaction')
transactionLayout.sections.find((s) => s.label === 'Attribution').fields.push(
  { fieldApiName: 'donorGroup', readOnly: true, required: false },
  { fieldApiName: 'donorCity', readOnly: true, required: false },
)
await put('/admin/layouts/transaction', transactionLayout)

for (const [key, data] of [
  ['chens', { name: 'The Chen Family', type: 'family', city: 'Austin', state: 'TX' }],
  ['okafors', { name: 'The Okafor Family', type: 'family', city: 'Austin', state: 'TX' }],
  ['riverside', { name: 'Riverside Community School', type: 'school', city: 'Austin', state: 'TX' }],
  ['brightFutures', { name: 'Bright Futures Foundation', type: 'foundation', city: 'Austin', state: 'TX', website: 'https://brightfutures.example.org' }],
  ['northside', { name: 'Northside Mutual', type: 'company', city: 'Round Rock', state: 'TX' }],
]) ids[key] = await create('group', data)

// Mei starts out a little different, so her History has changes to show.
ids.mei = await create('person', { firstName: 'Mei', lastName: 'Chen', pronouns: 'she/her', namePronunciation: 'MAY chen', email: 'mei@chenfamily.example.org', phone: '512-555-0100', primaryGroup: ids.chens, personType: 'volunteer' })
for (const [key, first, last, phone, group, type, pronouns] of [
  ['wei', 'Wei', 'Chen', '0101', 'chens', 'supporter', 'he/him'],
  ['ada', 'Ada', 'Okafor', '0102', 'okafors', 'board', 'she/her'],
  ['tomas', 'Tomas', 'Reyes', '0103', 'riverside', 'volunteer', 'they/them'],
  ['grace', 'Grace', 'Lin', '0104', 'brightFutures', 'staff', 'she/they'],
  ['daniel', 'Daniel', 'Osei', '0105', 'northside', 'supporter', 'he/him'],
]) {
  ids[key] = await create('person', {
    firstName: first, lastName: last, pronouns, email: `${first}.${last}@example.org`.toLowerCase(),
    phone: `512-555-${phone}`, primaryGroup: ids[group], personType: type,
  })
}

for (const [person, group, role, isPrimary, startDate] of [
  ['mei', 'riverside', 'volunteer', false, '2024-09-01'],
  ['mei', 'chens', 'headOfHousehold', true, '2019-04-02'],
  ['wei', 'chens', 'spouse', true, '2019-04-02'],
  ['ada', 'okafors', 'headOfHousehold', true, '2015-06-01'],
  ['ada', 'brightFutures', 'boardMember', false, '2023-01-15'],
  ['tomas', 'riverside', 'employee', true, '2021-08-16'],
  ['grace', 'brightFutures', 'programOfficer', true, '2020-03-02'],
  ['daniel', 'northside', 'employee', true, '2018-10-01'],
]) await create('membership', { person: ids[person], group: ids[group], role, isPrimary, startDate })

ids.appeal = await create('initiative', { name: 'Spring Appeal 2026', type: 'appeal', status: 'active', startDate: '2026-03-01', endDate: '2026-05-31', goalAmount: 75000 })
ids.gala = await create('initiative', { name: 'Spring Gala', type: 'event', status: 'active', startDate: '2026-04-18', endDate: '2026-04-18', goalAmount: 20000, parentInitiative: ids.appeal })
ids.literacy = await create('initiative', { name: 'Literacy Grant 2026', type: 'grantCycle', status: 'planned', startDate: '2026-07-01' })

for (const [person, initiative, status, date] of [
  ['grace', 'literacy', 'invited', '2026-06-01'],
  ['mei', 'gala', 'attended', '2026-04-18'],
  ['wei', 'gala', 'attended', '2026-04-18'],
  ['ada', 'gala', 'registered', '2026-04-02'],
  ['daniel', 'gala', 'declined', '2026-03-28'],
  ['tomas', 'gala', 'noShow', '2026-04-18'],
]) await create('participation', { person: ids[person], initiative: ids[initiative], status, participationDate: date })

// TXN-1 to TXN-9, in this order.
for (const [key, data] of [
  ['txn1', { amount: 2500, stage: 'received', transactionDate: '2026-03-20', method: 'card', person: ids.mei, group: ids.brightFutures }],
  ['txn2', { amount: 25000, stage: 'pledged', transactionDate: '2026-04-01', group: ids.brightFutures, restriction: 'programRestricted' }],
  ['txn3', { amount: 500, stage: 'received', transactionDate: '2026-03-22', method: 'check', person: ids.daniel }],
  ['txn4', { amount: 1200, stage: 'received', transactionDate: '2026-04-18', method: 'card', person: ids.ada, initiative: ids.gala }],
  ['txn5', { amount: 7500, stage: 'committed', transactionDate: '2026-04-06', group: ids.northside, initiative: ids.gala }],
  ['txn6', { amount: 150, stage: 'received', transactionDate: '2026-04-19', method: 'cash', person: ids.wei, initiative: ids.gala }],
  ['txn7', { amount: 10000, stage: 'received', transactionDate: '2026-02-11', method: 'bankTransfer', group: ids.brightFutures }],
  ['txn8', { amount: 4000, stage: 'committed', transactionDate: '2026-06-15', direction: 'outgoing', group: ids.riverside }],
  ['txn9', { amount: 300, stage: 'refunded', transactionDate: '2026-04-20', method: 'card', person: ids.tomas, initiative: ids.gala }],
]) ids[key] = await create('transaction', { direction: 'incoming', restriction: 'unrestricted', ...data })

ids.checkIn = await create('interaction', { subject: 'Grant check-in with Grace', type: 'meeting', interactionDate: '2026-03-05', person: ids.grace, group: ids.brightFutures })
await create('interaction', { subject: 'Pledge confirmation email', type: 'email', interactionDate: '2026-04-02', group: ids.brightFutures, parentInteraction: ids.checkIn })
await create('interaction', { subject: 'Thank-you call for spring gift', type: 'call', interactionDate: '2026-03-21', person: ids.mei })
await create('interaction', { subject: 'Gala follow-up note', type: 'note', interactionDate: '2026-04-20', initiative: ids.gala })

for (const data of [
  { subject: 'Send pledge agreement to Bright Futures', status: 'open', priority: 'high', dueDate: '2026-04-10', group: ids.brightFutures },
  { subject: 'Post gala thank-you letters', status: 'done', priority: 'normal', dueDate: '2026-04-22', initiative: ids.gala },
  { subject: 'Call Wei about recurring gift', status: 'open', priority: 'normal', dueDate: '2026-04-24', person: ids.wei },
  { subject: 'Book venue for autumn event', status: 'inProgress', priority: 'normal', dueDate: '2026-05-02' },
  { subject: 'Confirm grant panel members', status: 'waiting', priority: 'low', dueDate: '2026-05-15', initiative: ids.literacy },
]) await create('task', data)

// Mei's later edits become her History.
await patch(`/records/person/${ids.mei}`, { data: { email: 'mei.chen@example.org' } })
await patch(`/records/person/${ids.mei}`, { data: { personType: 'supporter' } })
await patch(`/records/person/${ids.mei}`, { data: { notes: 'Prefers email. Interested in the literacy programme.' } })
await post(`/records/person/${ids.mei}/comments`, {
  body: `Spoke with @[Grace Lin](person/${ids.grace}) — the foundation will match Mei's gift through @[Bright Futures Foundation](group/${ids.brightFutures}).`,
})

// Files: the photo is on two records, the rest on the foundation.
await upload(`/records/group/${ids.brightFutures}/attachments`, 'board-photo.png', 'image/png')
await upload(`/records/group/${ids.brightFutures}/attachments`, 'grant-agreement-2025.pdf', 'application/pdf')
await upload(`/records/group/${ids.brightFutures}/attachments`, 'budget-fy25.xlsx', 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet')
await upload(`/records/group/${ids.brightFutures}/attachments`, 'board-minutes.docx', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document')
await upload(`/records/person/${ids.mei}/attachments`, 'board-photo.png', 'image/png')

// Views and a dashboard.
const view = (name, description, definition) => post('/views', {
  name, description, visibility: 'shared',
  definition: { filters: [], sorts: [], summarizeBy: [], aggregates: [], showRows: true, rowLimit: 50, ...definition },
})
ids.byStage = (await view('Giving by stage', null, {
  objectApiName: 'transaction', columns: ['name', 'amount', 'stage', 'transactionDate'],
  summarizeBy: ['stage'], aggregates: [{ function: 'sum', field: 'amount' }], showRows: false,
})).id
await view('Open pledges', 'Money promised but not yet received', {
  objectApiName: 'transaction', columns: ['name', 'amount', 'transactionDate', 'group', 'person'],
  filters: [{ field: 'stage', op: 'eq', value: 'pledged' }, { field: 'direction', op: 'eq', value: 'incoming' }],
})
await view('Spring gifts over $1,000', 'Received gifts of $1,000 or more since 1 March', {
  objectApiName: 'transaction', columns: ['name', 'amount', 'stage', 'transactionDate', 'person'],
  filters: [
    { field: 'amount', op: 'gte', value: '1000' },
    { field: 'stage', op: 'eq', value: 'received' },
    { field: 'transactionDate', op: 'gte', value: '2026-03-01' },
  ],
  sorts: [{ field: 'amount', direction: 'desc' }],
})
ids.galaGiving = (await view('Gala giving', 'Gifts toward the Spring Gala, with their total', {
  objectApiName: 'transaction', columns: ['name', 'transactionDate', 'person', 'group', 'stage', 'amount'],
  filters: [{ field: 'initiative', op: 'eq', value: ids.gala }],
  sorts: [{ field: 'transactionDate', direction: 'asc' }],
  aggregates: [{ function: 'sum', field: 'amount' }, { function: 'avg', field: 'amount' }],
})).id
const allPeople = (await get('/views?object=person')).find((v) => v.isDefault)
const allTasks = (await get('/views?object=task')).find((v) => v.isDefault)
await patch(`/views/${allTasks.id}`, {
  ...allTasks, definition: { ...allTasks.definition, sorts: [{ field: 'dueDate', direction: 'asc' }] },
})
const tile = (viewId, kind, measure, width, extra = {}) => ({ id: crypto.randomUUID(), viewId, kind, measure, width, ...extra })
ids.dashboard = (await post('/dashboards', {
  name: 'Fundraising overview', visibility: 'shared',
  tiles: [
    tile(ids.byStage, 'column', 'sum:amount', 2),
    tile(ids.byStage, 'donut', 'sum:amount', 2),
    tile(ids.byStage, 'gauge', 'sum:amount', 2, { target: 75000 }),
    tile(allPeople.id, 'metric', 'count', 1, { title: 'People on file' }),
  ],
})).id

// A gala registration form: each guest is a row, priced by membership.
const meals = ['Chicken', 'Fish', 'Vegetarian'].map((m) => ({ value: m, label: m, active: true }))
ids.galaForm = (await post('/admin/forms', {
  name: 'Gala registration', slug: 'gala', isActive: true,
  definition: {
    title: 'Spring Gala registration',
    description: 'Saturday 18 April 2026 at the Riverside Hall. Book a seat for yourself and your guests.',
    submitLabel: 'Register',
    statuses: ['New', 'Confirmed', 'Seated'],
    sections: [{ fields: [
      { apiName: 'name', label: 'Your name', type: 'text', required: true, width: 6 },
      { apiName: 'email', label: 'Email', type: 'email', required: true, width: 6 },
      { apiName: 'member', label: "I'm a member", type: 'checkbox', helpText: 'Members pay $40 a seat instead of $50' },
      { apiName: 'invitedBy', label: 'Invited by', type: 'reference', referenceTo: 'group', lookup: { show: ['name', 'city'] } },
      { apiName: 'guests', label: 'Guests', type: 'repeat', maxRows: 8, fields: [
        { apiName: 'guest', label: 'Name', type: 'text' },
        { apiName: 'meal', label: 'Meal', type: 'picklist', picklistValues: meals },
        { apiName: 'ticket', label: 'Ticket', type: 'formula', formula: 'IF(member, 40, 50)', formulaReturnType: 'currency' },
      ] },
      { apiName: 'total', label: 'Total', type: 'formula', formula: 'SUM(guests.ticket)', formulaReturnType: 'currency' },
    ] }],
  },
})).id
for (const [values, status] of [
  [{ name: 'Mei Chen', email: 'mei.chen@example.org', member: true, guests: [{ guest: 'Mei Chen', meal: 'Fish' }, { guest: 'Wei Chen', meal: 'Chicken' }] }, 'Seated'],
  [{ name: 'Ada Okafor', email: 'ada@example.org', invitedBy: ids.okafors, guests: [{ guest: 'Ada Okafor', meal: 'Vegetarian' }, { guest: 'Tunde Okafor', meal: 'Chicken' }, { guest: 'Ife Okafor', meal: 'Chicken' }] }, 'Confirmed'],
  [{ name: 'Grace Lin', email: 'grace@brightfutures.org', member: true, invitedBy: ids.brightFutures, guests: [{ guest: 'Grace Lin', meal: 'Vegetarian' }] }, 'Confirmed'],
  [{ name: 'Daniel Reyes', email: 'daniel@example.org', guests: [{ guest: 'Daniel Reyes', meal: 'Fish' }, { guest: 'Lucia Reyes', meal: 'Vegetarian' }] }, 'New'],
]) {
  await post('/forms/gala/submit', { values })
  const [latest] = (await get(`/entry-forms/${ids.galaForm}/entries`)).entries
  if (status !== 'New') await patch(`/entry-forms/${ids.galaForm}/entries/${latest.id}`, { status })
}
ids.mealsView = (await view('Gala meals', 'A line per guest, counted by meal', {
  objectApiName: '', form: { id: ids.galaForm, rows: 'guests' },
  columns: ['guests.guest', 'name', 'status', 'guests.ticket'],
  summarizeBy: ['guests.meal'], aggregates: [{ function: 'sum', field: 'guests.ticket' }],
})).id

// Profiles, users and tokens last, so they top the audit log rather than
// a column of file uploads.
const profiles = Object.fromEntries((await get('/admin/profiles')).map((p) => [p.name, p.id]))
const objects = ['group', 'person', 'membership', 'initiative', 'participation', 'transaction', 'interaction', 'task']
const perms = (map) => ({
  objects: Object.fromEntries(objects.map((o) => [o, {
    create: false, read: false, edit: false, delete: false, viewAll: false, modifyAll: false, ...map[o],
  }])),
  fields: map.fields ?? {},
})
const crud = { create: true, read: true, edit: true, viewAll: true }
profiles['Volunteer Coordinator'] = (await post('/admin/profiles', {
  name: 'Volunteer Coordinator',
  description: 'Runs events and volunteers; no access to money',
  permissions: perms({
    group: { read: true, viewAll: true },
    person: crud, membership: crud, initiative: crud, participation: { ...crud, delete: true },
    interaction: crud, task: crud,
    fields: { 'person.notes': 'read' },
  }),
})).id
profiles.Integration = (await post('/admin/profiles', {
  name: 'Integration',
  description: 'For API tokens: reads everything, changes nothing',
  permissions: perms(Object.fromEntries(objects.map((o) => [o, { read: true, viewAll: true }]))),
})).id

const users = {}
for (const [name, email, profile] of [
  ['Jo Park', 'jo@missionflow.local', 'Read Only'],
  ['Nia Bakari', 'nia@missionflow.local', 'Standard User'],
  ['Sam Rivera', 'sam@missionflow.local', 'Volunteer Coordinator'],
  ['Integration Service', 'integration@example.org', 'Integration'],
]) {
  users[name] = (await post('/admin/users', { name, email, password: 'a-long-sample-passphrase', profileId: profiles[profile] })).id
}
await post('/admin/tokens', { name: 'n8n — nightly sync', userId: users['Integration Service'], expiresAt: '2027-01-31T00:00:00Z' })
await post('/admin/tokens', { name: 'Windmill', userId: users['Integration Service'] })

// A roll-up on Person, and a private Matches object that an access rule
// shares with a user group, for the roll-up and access rule shots.
const personSchema = await get('/admin/objects/person')
personSchema.fields.push({
  apiName: 'totalReceived', label: 'Total Received', type: 'rollup',
  rollup: { object: 'transaction', via: 'person', function: 'sum', field: 'amount',
    filters: [{ field: 'stage', op: 'eq', value: 'received' }] },
})
await put('/admin/objects/person', personSchema)
ids.specialists = (await post('/admin/groups', {
  name: 'Program specialists', description: 'Staff who support every active mentoring match',
  users: [users['Nia Bakari'], users['Sam Rivera']], groups: [],
})).id
await post('/admin/objects', {
  apiName: 'match', label: 'Match', labelPlural: 'Matches', nameField: 'name',
  description: 'A mentor paired with a young person', sharingModel: 'private', showInNavigation: false,
  fields: [
    { apiName: 'name', label: 'Name', type: 'text', required: true },
    { apiName: 'status', label: 'Status', type: 'picklist', picklistValues: [
      { value: 'active', label: 'Active', active: true },
      { value: 'paused', label: 'Paused', active: true },
      { value: 'closed', label: 'Closed', active: true },
    ] },
    { apiName: 'mentor', label: 'Mentor', type: 'reference', referenceTo: 'person', relationshipName: 'mentorMatches' },
  ],
  accessRules: [{
    apiName: 'activeMatches', label: 'Active matches for program specialists', groups: [ids.specialists],
    access: 'read', filters: [{ field: 'status', op: 'eq', value: 'active' }], active: true,
  }],
})

// A sidebar the coordinators share, and a few pins for the admin, so the
// nav shot shows a Pinned group.
const navItem = (type, ref, title) => ({ type, ref, ...(title ? { title } : {}) })
ids.sidebar = (await post('/admin/sidebars', {
  name: 'Volunteer team', profiles: [profiles['Volunteer Coordinator']],
  groups: [
    { title: '', items: [navItem('page', 'home')] },
    { title: 'Volunteers', items: [navItem('object', 'person'), navItem('object', 'task'), navItem('object', 'interaction')] },
    { title: 'Events', items: [navItem('object', 'initiative'), navItem('form', ids.galaForm, 'Gala sign-up')] },
    { title: 'Help', items: [navItem('page', 'help'), navItem('link', 'https://hopewell.example.org/handbook', 'Volunteer handbook')] },
  ],
})).id
await put('/nav/pins', { pins: [navItem('record', `person/${ids.mei}`), navItem('record', `initiative/${ids.gala}`), navItem('view', ids.byStage)] })

// A home page for staff. It is not the default, so the admin's home (the
// 'home' shot) keeps the plain object cards.
ids.homePage = (await post('/admin/home-pages', {
  name: 'Staff home', layout: '25-50-25', isDefault: false, profiles: [profiles['Standard User']],
  regions: [
    [{ type: 'newRecord', ref: 'task', title: 'Add a task' }],
    [{ type: 'dashboard', ref: ids.dashboard }],
    [{ type: 'view', ref: allTasks.id, title: 'Due next', rows: 5 }, { type: 'view', ref: allPeople.id, title: 'People', rows: 5 }],
  ],
})).id

await post(`/views/${ids.byStage}/exported`, { rows: 4 })

// Two email accounts, one still waiting for its Microsoft sign-in, and an
// email sent from Mei's record.
const frontDesk = await post('/admin/email/accounts', {
  name: 'Front desk', fromAddress: 'hello@hopewell.example.org', fromName: 'Hopewell Community', provider: 'sendgrid',
  secret: 'SG.sample-key', allowedProfiles: [profiles['Standard User'], profiles['Volunteer Coordinator']],
})
await post('/admin/email/accounts', {
  name: 'Development office', fromAddress: 'giving@hopewell.example.org', provider: 'office365',
  settings: { clientId: '7c1e0d3a-0000-4000-8000-000000000000', tenantId: 'hopewell.example.org' }, secret: 'sample-secret',
})
await post(`/records/person/${ids.mei}/emails`, {
  accountId: frontDesk.id, to: 'mei.chen@example.org', subject: 'Saturday volunteer shift',
  body: 'Hi Mei,\n\nThanks for helping at the book drive. We start at 9 at Riverside.\n\nSee you then,\nJo',
})

// Two deletes waiting in the recycle bin, each taking a related record along.
for (const [first, last] of [['Samuel', 'Boateng'], ['Rosa', 'Delgado']]) {
  const id = await create('person', { firstName: first, lastName: last, email: `${first}.${last}@example.org`.toLowerCase() })
  await create('interaction', { subject: `Intro call with ${first}`, type: 'call', interactionDate: '2026-02-20', person: id })
  await call('DELETE', `/records/person/${id}`)
}

// --- the screenshots -----------------------------------------------------------

let lastPage = null
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const problems = []

/** A signed-in page at the docs' usual size, light unless asked otherwise.
 *  It reuses the script's own session, so the audit log isn't one sign-in per
 *  screenshot. */
async function open({ width = 1280, height = 820, scale = 1, theme = 'light', signedIn = true, locale = 'en-US' } = {}) {
  const context = await browser.newContext({
    viewport: { width, height }, deviceScaleFactor: scale, colorScheme: theme, reducedMotion: 'reduce', locale,
  })
  const page = await context.newPage()
  lastPage = page
  page.on('pageerror', (e) => problems.push(`${page.url()}: ${e.message}`))
  page.on('dialog', (d) => d.accept())
  if (signedIn) {
    await context.addCookies(cookie.split('; ').map((pair) => {
      const at = pair.indexOf('=')
      return { name: pair.slice(0, at), value: pair.slice(at + 1), url: BASE }
    }))
  }
  return page
}

async function visit(page, path) {
  await page.goto(BASE + path)
  await settle(page)
}

async function settle(page) {
  await page.waitForLoadState('networkidle')
  await page.waitForTimeout(300)
  await page.mouse.move(0, 0)
}

const card = (page, title) =>
  page.locator('.card', { has: page.locator('.section-title', { hasText: title }) }).first()

async function save(name, target, options = {}) {
  if (only.size && !only.has(name)) return
  const path = join(OUT, `${name}.png`)
  await target.screenshot({ path, animations: 'disabled', ...options })
  console.log(`  ${name}.png`)
}

const shots = []
const shot = (name, take) => shots.push([name, take])

shot('signin', async () => {
  const page = await open({ signedIn: false })
  await visit(page, '/login')
  await save('signin', page)
})

shot('signin-code', async () => {
  // After the password, an administrator is asked for the code from their app.
  const page = await open({ signedIn: false })
  await visit(page, '/login')
  await page.locator('input[type=email]').fill(ADMIN.email)
  await page.locator('input[type=password]').fill(ADMIN.password)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await page.getByLabel('Code from your authenticator app').waitFor()
  await settle(page)
  await save('signin-code', page)
})

shot('account', async () => {
  const page = await open()
  await visit(page, '/account')
  await save('my-account', page, { fullPage: true })
})

shot('home', async () => {
  const page = await open()
  await visit(page, '/')
  await save('home', page)
  await save('nav', page, { clip: { x: 0, y: 0, width: 220, height: 820 } })
})

shot('people-list', async () => {
  for (const [name, theme, height] of [['people-list', 'light', 820], ['theme-light', 'light', 800], ['theme-dark', 'dark', 800]]) {
    const page = await open({ theme, height })
    await visit(page, '/o/person')
    await save(name, page)
  }
})

shot('page-sort', async () => {
  // Full Name is a formula: the server works it out to sort the whole list.
  const page = await open({ height: 620 })
  await visit(page, '/o/person')
  await page.locator('thead th', { hasText: 'Full Name' }).click()
  await settle(page)
  await save('page-sort', page)
})

shot('person-detail', async () => {
  const page = await open()
  await visit(page, `/o/person/${ids.mei}`)
  await save('person-detail', page, { fullPage: true })
  await save('related-list', card(page, 'Group Memberships'))
  await save('record-history', card(page, 'History'))
  await card(page, 'Group Memberships').getByRole('link', { name: 'New' }).click()
  await settle(page)
  await save('membership-new', page)
})

shot('forms', async () => {
  const page = await open()
  for (const object of ['person', 'interaction', 'transaction']) {
    await visit(page, `/o/${object}/new`)
    await save(`${object}-new`, page)
  }
  await visit(page, '/o/transaction/new')
  await page.locator('.field', { hasText: 'Stage' }).first().locator('.help-tip-icon').click()
  await save('help-tooltip', page)

  await visit(page, '/o/person/new')
  const inputs = page.locator('.field input.form-control')
  await inputs.nth(0).fill('Sam')
  await inputs.nth(1).fill('Ito')
  await page.click('.page-header .btn-primary')
  await page.waitForSelector('.alert-danger')
  await settle(page)
  await save('validation-error', page)
})

shot('lists', async () => {
  const page = await open()
  await visit(page, '/o/task')
  await save('tasks-list', page)
  await visit(page, '/o/transaction')
  await save('transactions-list', page)
})

shot('group', async () => {
  const page = await open({ height: 760 })
  await visit(page, `/o/group/${ids.brightFutures}`)
  await save('group-transactions', card(page, 'Transactions'))
  await save('record-files', card(page, 'Files'))
  await card(page, 'Files').getByRole('link', { name: 'board-photo.png' }).click()
  await page.waitForSelector('.lightbox-frame img')
  await page.waitForTimeout(400)
  await save('file-viewer', page.locator('.lightbox-frame'))
  await page.keyboard.press('Escape')
  await card(page, 'Files').getByRole('link', { name: 'board-minutes.docx' }).click()
  await page.waitForSelector('.lightbox-frame .viewer-document')
  await page.waitForTimeout(1500)
  await save('file-viewer-document', page.locator('.lightbox-frame'))
})

shot('initiative-detail', async () => {
  const page = await open()
  await visit(page, `/o/initiative/${ids.gala}`)
  await save('initiative-detail', page, { fullPage: true })
})

shot('formula-related-values', async () => {
  const page = await open()
  await visit(page, `/o/transaction/${ids.txn1}`)
  await save('formula-related-values', card(page, 'Attribution'))
})

shot('views', async () => {
  const page = await open({ height: 860, scale: 2 })
  await visit(page, '/o/transaction')
  await save('view-list-picker', page)
  await visit(page, `/views/${ids.byStage}`)
  await save('view-summary', page)
  await visit(page, '/views')
  await save('views-list', page, { fullPage: true })

  // The guide's own example, built the way it describes.
  await visit(page, '/views/new?object=transaction')
  await page.locator('.field', { hasText: 'View name' }).locator('input').fill('Spring gifts over $1,000')
  const tokens = page.locator('.field-token')
  await tokens.filter({ hasText: 'Direction' }).locator('button[title="Remove"]').click()
  for (const field of ['Date', 'Person']) {
    const search = page.locator('.field-picker-search input')
    await search.fill(field)
    await page.locator('.field-picker-search .lookup-results div', { hasText: new RegExp(`^${field}$`) }).first().click()
  }
  await page.locator('.field-picker-search input').press('Escape')
  for (const [field, op, value] of [['amount', 'gte', '1000'], ['stage', 'eq', 'received'], ['transactionDate', 'gte', '2026-03-01']]) {
    await page.getByRole('button', { name: 'Add filter' }).click()
    const row = card(page, 'Filters').locator('.toolbar').last()
    await row.locator('select').nth(0).selectOption(field)
    await row.locator('select').nth(1).selectOption(op)
    // A choice field offers its values in a list; other fields take typed text.
    if (await row.locator('select').count() > 2) await row.locator('select').nth(2).selectOption(value)
    else await row.locator('input').fill(value)
  }
  await page.getByRole('button', { name: 'Add sort' }).click()
  const sort = card(page, 'Sort').locator('.toolbar').first()
  await sort.locator('select').nth(0).selectOption('amount')
  await sort.locator('select').nth(1).selectOption('desc')
  await page.waitForTimeout(1200)
  await settle(page)
  await save('view-builder', page, { fullPage: true })
})

shot('view-totals', async () => {
  const page = await open({ height: 620, scale: 2 })
  await visit(page, `/views/${ids.galaGiving}`)
  await save('view-totals', page)
  const phone = await open({ width: 390, height: 760, scale: 2 })
  await visit(phone, `/views/${ids.galaGiving}`)
  await phone.evaluate(() => window.scrollTo(0, document.body.scrollHeight))
  await phone.waitForTimeout(300)
  await save('view-totals-phone', phone)
})

shot('form-pages', async () => {
  const page = await open({ height: 900, scale: 2 })
  await visit(page, '/admin/forms')
  await save('forms-list', page)
  await visit(page, `/admin/forms/${ids.galaForm}`)
  await save('form-builder', page)
  await visit(page, `/entries/${ids.galaForm}`)
  await save('form-entries', page)
  await visit(page, `/views/${ids.mealsView}`)
  await save('form-entry-report', page, { fullPage: true })

  // The public page, filled in from a prefill link so the totals show.
  const entry = { name: 'Sam Ito', email: 'sam.ito@example.org', member: true,
    guests: [{ guest: 'Sam Ito', meal: 'Fish' }, { guest: 'Ren Ito', meal: 'Vegetarian' }] }
  const visitor = await open({ height: 1000, scale: 2, signedIn: false })
  await visit(visitor, `/f/gala?entry=${encodeURIComponent(JSON.stringify(entry))}`)
  await save('form-public', visitor, { fullPage: true })

  // The builder's embed code, and the form embedded on another site in both
  // looks. The site is served from its own port, so the form really is on
  // another origin. (A made-up address would not do: Chrome stops a public
  // site loading scripts from this machine.)
  const builder = await open({ height: 900, scale: 2 })
  await visit(builder, `/admin/forms/${ids.galaForm}`)
  await save('form-embed-code', card(builder, 'Put it on another site'))
  const host = createServer((_, res) => res.writeHead(200, { 'Content-Type': 'text/html' }).end(embedHost))
  await new Promise((done) => host.listen(PORT + 1, '127.0.0.1', done))
  try {
    const site = await open({ width: 1200, height: 560, scale: 2, signedIn: false })
    await site.goto(`http://127.0.0.1:${PORT + 1}/`)
    await settle(site)
    await save('form-embed', site, { fullPage: true })
  } finally {
    host.close()
  }
})

// A venue's own page with the gala form twice: in MissionFlow's look, and
// in the site's look, where the site's fonts, colours and buttons apply.
const embedHost = `<!doctype html><html><head><meta charset="utf-8"><title>Riverside Hall</title><style>
body{font-family:Georgia,serif;background:#fbf6ee;color:#3b2a1a;margin:0;padding:28px}
.wrap{display:grid;grid-template-columns:1fr 1fr;gap:40px;max-width:1140px;margin:auto}
h2{color:#8a3b12;font-size:15px;text-transform:uppercase;letter-spacing:.08em;border-bottom:1px solid #e3d5c2;padding-bottom:8px}
.site h1{font-size:28px;color:#8a3b12;font-style:italic;margin:0 0 8px}
.site input,.site select,.site output{border:0;border-bottom:2px solid #c9a27e;background:transparent;padding:6px 2px;font:inherit}
.site label{font-weight:bold;margin-bottom:2px}
.site button{background:#8a3b12;color:#fff;border:0;padding:8px 20px;border-radius:999px;font:inherit}
</style></head><body><div class="wrap">
<section><h2>MissionFlow's look</h2><div data-mission-flow-form="gala"></div></section>
<section class="site"><h2>The site's own look</h2><div data-mission-flow-form="gala" data-style="page"></div></section>
</div><script src="${BASE}/embed/form.js"></script></body></html>`

shot('dashboards', async () => {
  for (const [name, theme] of [['dashboard', 'light'], ['dashboard-dark', 'dark']]) {
    const page = await open({ width: 1360, height: 900, scale: 2, theme })
    await visit(page, `/dashboards/${ids.dashboard}`)
    await page.waitForTimeout(800)
    await save(name, page)
  }
  const page = await open({ width: 1360, height: 900, scale: 2 })
  await visit(page, `/dashboards/${ids.dashboard}/edit`)
  await save('dashboard-builder', page, { fullPage: true })
})

shot('admin-overview', async () => {
  const page = await open({ height: 900 })
  await visit(page, '/admin')
  await page.waitForSelector('.overview-tile')
  await save('admin-overview', page, { fullPage: true })
})

shot('objects', async () => {
  const page = await open()
  await visit(page, '/admin/objects')
  await save('admin-object-manager', page)
  await visit(page, '/admin/objects/transaction')
  await save('admin-object-builder', page, { fullPage: true })

  const properties = card(page, 'Properties')
  await properties.locator('.field', { hasText: 'Sharing model' }).locator('.help-tip-icon').click()
  const bubble = page.locator('.help-tip-bubble')
  await bubble.waitFor()
  const a = await properties.boundingBox()
  const b = await bubble.boundingBox()
  const bottom = Math.max(a.y + a.height, b.y + b.height) + 8
  await save('help-tooltip-admin', page, { clip: { x: a.x, y: a.y, width: a.width, height: bottom - a.y } })
  await page.keyboard.press('Escape')

  await visit(page, '/admin/objects/transaction')
  await page.locator('tr', { hasText: 'donorCity' }).getByRole('button', { name: 'Edit' }).click()
  await page.getByRole('button', { name: 'Check syntax' }).first().click()
  await page.waitForSelector('text=Expression is valid')
  await save('formula-editor', card(page, 'Edit field'))

  await visit(page, '/admin/objects/person')
  await page.locator('tr', { hasText: 'primaryGroup' }).getByRole('button', { name: 'Edit' }).click()
  await settle(page)
  await save('admin-field-editor', card(page, 'Edit field'))

  await visit(page, '/admin/objects/person')
  await page.locator('tr', { has: page.locator('td', { hasText: /^phone$/ }) }).getByRole('button', { name: 'Edit' }).click()
  await card(page, 'Edit field').locator('.field', { hasText: 'Encrypted' }).locator('input[type=checkbox]').check()
  await settle(page)
  await save('admin-field-encrypted', card(page, 'Edit field'))

  await visit(page, '/admin/objects/task')
  await page.getByRole('button', { name: 'Add rule' }).click()
  const rule = card(page, 'New rule')
  await rule.locator('.field', { hasText: 'API name' }).locator('input').fill('dueDateForOpenTasks')
  await rule.locator('.field', { hasText: 'Label' }).locator('input').fill('Open tasks need a due date')
  await rule.locator('.field', { hasText: 'Condition' }).locator('input').fill('status == "open" AND ISBLANK(dueDate)')
  await rule.locator('.field', { hasText: 'Error message' }).locator('input').fill('Give this task a due date so it shows up in the right week')
  await rule.getByRole('button', { name: 'Check syntax' }).click()
  await page.waitForSelector('text=Expression is valid')
  await settle(page)
  await save('admin-validation-rule', rule)

  await visit(page, '/admin/objects/person/layout')
  await save('admin-layout-builder', page, { fullPage: true })
})

shot('rollups-and-access-rules', async () => {
  const page = await open({ height: 900, scale: 2 })
  await visit(page, '/admin/objects/person')
  await page.locator('tr', { hasText: 'totalReceived' }).getByRole('button', { name: 'Edit' }).click()
  await settle(page)
  await save('rollup-editor', card(page, 'Edit field'))

  await visit(page, '/admin/objects/match')
  await page.locator('#access-rules').scrollIntoViewIfNeeded()
  await settle(page)
  await save('access-rules', card(page, 'Access rules'))
})

shot('form-entry-pdf', async () => {
  const page = await open({ height: 900, scale: 2 })
  await visit(page, `/entries/${ids.galaForm}`)
  await page.getByRole('button', { name: 'View' }).first().click()
  await settle(page)
  await save('form-entry-pdf', card(page, 'Entry sent'))
})

shot('people-admin', async () => {
  const page = await open()
  await visit(page, '/admin/users')
  await save('admin-users', page)
  await visit(page, '/admin/profiles')
  await save('admin-profiles', page)
  await page.locator('tr', { hasText: 'Volunteer Coordinator' }).getByRole('button', { name: 'Edit permissions' }).click()
  await settle(page)
  await save('admin-profile-permissions', card(page, 'People'))
  await visit(page, '/admin/tokens')
  await save('admin-api-tokens', page)
  await visit(page, '/admin/audit')
  await save('admin-audit-log', page)
  await visit(page, '/admin/recycle-bin')
  await save('admin-recycle-bin', page.locator('.card').last())
})

shot('import', async () => {
  const page = await open()
  await visit(page, '/admin/import')
  await page.locator('.field', { hasText: 'Object' }).locator('select').selectOption('person')
  await page.locator('input[type=file]').setInputFiles(join(FIXTURES, 'people-import.csv'))
  await page.waitForSelector('text=columns mapped')
  await settle(page)
  await save('admin-import', card(page, 'Columns'))
  await page.getByRole('button', { name: 'Check' }).click()
  await page.waitForSelector('text=Result')
  await settle(page)
  await save('admin-import-check', card(page, 'Result'))
})

shot('email', async () => {
  const page = await open({ height: 760 })
  await visit(page, '/admin/email')
  await page.waitForTimeout(500)
  // The docs server only logs email; the warning saying so is not the point.
  await page.addStyleTag({ content: '.alert-warning { display: none }' })
  await save('email-setup', page, { fullPage: true })
  const mei = await open()
  await visit(mei, `/o/person/${ids.mei}`)
  await card(mei, 'Emails').locator('.email-row').first().click()
  await save('record-emails', card(mei, 'Emails'))
})

shot('home-pages', async () => {
  const page = await open({ height: 900 })
  await visit(page, `/admin/home-pages/${ids.homePage}`)
  await save('home-page-builder', page, { fullPage: true })
  // Preview as an admin; the note saying it is a preview is not the point.
  await visit(page, `/?page=${ids.homePage}`)
  await page.addStyleTag({ content: '.alert-info { display: none }' })
  await page.waitForTimeout(500)
  await save('home-page', page, { fullPage: true })
})

shot('sidebar-builder', async () => {
  const page = await open({ height: 900 })
  await visit(page, `/admin/sidebars/${ids.sidebar}`)
  await save('sidebar-builder', page, { fullPage: true })
})

shot('admin-permission-types', async () => {
  // Ticked for the picture and never saved.
  const page = await open({ height: 900, scale: 2 })
  await visit(page, '/admin/profiles')
  await page.locator('tr', { hasText: 'Volunteer Coordinator' }).getByRole('button', { name: 'Edit permissions' }).click()
  await settle(page)
  const types = card(page, 'Admin permission types')
  for (const name of ['Forms', 'Look and navigation']) {
    await types.locator('label.admin-type', { hasText: new RegExp(`^\\s*${name}`) }).locator('input').check()
  }
  await save('admin-permission-types', types)
})

shot('payments', async () => {
  // The payment part of a form, filled in and never saved. Square has no
  // keys here; the warning saying so is not the point.
  await put('/admin/plugins/square/enabled', { enabled: true })
  const page = await open({ height: 900, scale: 2 })
  await visit(page, `/admin/forms/${ids.galaForm}`)
  const payment = card(page, 'Payment')
  await payment.getByLabel('Ask each person to pay once their entry is saved').check()
  await payment.locator('#pay-plugin').selectOption({ label: 'Square' })
  await payment.locator('#pay-currency').selectOption('USD')
  await payment.locator('#pay-description').fill('Spring Gala tickets')
  await payment.getByLabel('The amount in a question').check()
  await payment.locator('#pay-question').selectOption({ index: 1 })
  await page.addStyleTag({ content: '.alert-warning { display: none }' })
  await save('form-payment', payment)
})

shot('plugin-delete', async () => {
  const page = await open({ height: 1100, scale: 2 })
  // No repository to read here: the server's answer about one is made up.
  const object = (apiName, label) => ({ apiName, label, selected: false })
  const release = { repository: 'https://github.com/example-nonprofit/duplicates', tag: 'v1.0.0', commit: '3f9c2ab71d5e8046a1b2c3d4e5f60718293a4b5c' }
  await page.route('**/api/admin/plugins/releases', (route) => route.fulfill({ json: { repository: release.repository, releases: [release.tag] } }))
  await page.route('**/api/admin/plugins/preview', (route) => route.fulfill({ json: {
    ...release, reinstall: false, update: false, changes: [], problems: [], objects: [], sources: {},
    limits: { publicAddressesOnly: true, downloadMB: 20, webResponseMB: 5 },
    manifest: { name: 'Duplicates', version: '1.0.0', description: 'Finds people who are in twice, and merges them.', author: 'Example Nonprofit Tech',
      permissions: ['records.read:membership', 'records.delete'], logic: { entry: 'logic/index.ts' }, screens: [{ id: 'review', title: 'Duplicates' }] },
    deletable: [object('group', 'Group'), object('initiative', 'Initiative'), object('membership', 'Membership'), object('person', 'Person'), object('transaction', 'Transaction')],
  } }))
  await visit(page, '/admin/plugins')
  await page.getByLabel('Repository address').fill(release.repository)
  await page.getByRole('button', { name: 'Find releases' }).click()
  await page.getByRole('button', { name: 'Check what it adds' }).click()
  await page.getByRole('checkbox', { name: /^Person/ }).check()
  await save('plugin-delete', page.locator('.preview'))
})

shot('plugin-catalog', async () => {
  // The real list, so this one needs the internet.
  const page = await open({ height: 900, scale: 2 })
  await visit(page, '/admin/plugins')
  await page.locator('.entry').first().waitFor()
  await save('plugin-catalog', card(page, 'Browse plugins'))
})

// Near the end, as the account page offers a language from here on.
shot('languages', async () => {
  await put('/admin/languages', { default: '', offered: [
    { code: 'en', label: 'English', enabled: true }, { code: 'es', label: 'Spanish', enabled: true },
    { code: 'fr', label: 'French', enabled: true }, { code: 'zh', label: 'Chinese', enabled: false },
  ] })
  const page = await open({ height: 900, scale: 2 })
  await visit(page, '/admin/languages')
  await save('languages-setup', page.locator('.card', { has: page.getByRole('heading', { name: 'Languages' }) }).first())
  const reader = await open({ height: 820, scale: 2, locale: 'es-ES' })
  await visit(reader, `/o/person/${ids.mei}`)
  await save('language-spanish', reader)
  await put('/admin/languages', { default: '', offered: [{ code: 'en', label: 'English', enabled: true }] })
})

shot('branding', async () => {
  const page = await open({ height: 800 })
  await visit(page, '/admin/branding')
  await save('branding-setup', page)
})

shot('phone', async () => {
  const page = await open({ width: 390, height: 760, scale: 2 })
  await visit(page, '/o/person')
  await save('phone-list', page)
  await page.click('.nav-toggle')
  await page.waitForTimeout(400)
  await save('phone-nav', page)
})

console.log('Taking screenshots:')
for (const [name, take] of shots) {
  try {
    await take()
  } catch (error) {
    problems.push(`${name}: ${error.message.split('\n').slice(0, 3).join(' / ')}`)
    if (process.env.DOCS_DEBUG_DIR) await lastPage?.screenshot({ path: join(process.env.DOCS_DEBUG_DIR, `failed-${name}.png`), fullPage: true })
  }
}
await browser.close()

if (problems.length) console.error(`\n${problems.length} problem(s):\n  ${problems.join('\n  ')}`)
// The server is still running; exiting stops it and removes its database.
process.exit(problems.length ? 1 : 0)

// The food bank's everyday work as its people do it on screen, shared by the
// process tests and the generator: households registering and getting
// food, volunteers taking shifts, and food coming in.
import type { Browser, Page } from '@playwright/test'
import { type Someone, someone } from '../../lib/people.ts'
import type { Rand } from '../../lib/random.ts'
import { escapeRegex, isoDate } from '../../lib/ui/basics.ts'
import { entry, moveEntry, openEntries } from '../../lib/ui/entries.ts'
import { editRecord, newRecord, related, sendForm } from '../../lib/ui/records.ts'
import { openFromSearch, search } from '../../lib/ui/search.ts'
import { visitor } from '../../lib/ui/visitor.ts'

export const INTAKE = 'grace@food.example.org'
export const VOLUNTEER = 'luis@food.example.org'
export const COORDINATOR = 'dana@food.example.org'
export const WAREHOUSE = 'marcus@food.example.org'
export const DIRECTOR = 'helen@food.example.org'
export const DEVELOPMENT = 'priyanka@food.example.org'

const DIETS = ['Vegetarian', 'Halal', 'Kosher', 'Diabetic', 'Gluten-free', 'No pork']
const BANDS = ['Very low', 'Low', 'Moderate']
const ZIPS = ['60612', '60623', '60624', '60644', '60651']

export interface Household {
  first: string; last: string; full: string; email: string; phone: string
  /** Everyone else in the household. */
  others: { name: string; age: number }[]
  adults: number; children: number; seniors: number
  zip: string; income: string; diet: string[]
  /** The household's record name. */
  name: string
}

/** A household as it would walk in: a contact and 0 to 6 others. */
export function aHousehold(rand: Rand): Household {
  const p = someone(rand)
  const contactAge = rand.chance(0.2) ? rand.int(65, 88) : rand.int(19, 64)
  const ageOf = { child: [1, 17], adult: [18, 64], senior: [65, 90] } as const
  const others = Array.from({ length: Number(rand.weighted({ 0: 2, 1: 2, 2: 3, 3: 3, 4: 2, 6: 1 })) }, () => ({
    name: someone(rand, p.last).first,
    age: ((r) => rand.int(r[0], r[1]))(ageOf[rand.weighted({ child: 3, adult: 2, senior: 1 })]),
  }))
  const ages = [contactAge, ...others.map((o) => o.age)]
  return {
    first: p.first, last: p.last, full: p.full, email: p.email, phone: p.phone, others,
    adults: ages.filter((a) => a >= 18 && a < 65).length,
    children: ages.filter((a) => a < 18).length,
    seniors: ages.filter((a) => a >= 65).length,
    zip: rand.pick(ZIPS), income: rand.pick(BANDS),
    diet: rand.chance(0.3) ? rand.some(DIETS, 1, 2) : [],
    name: `${p.full} household`,
  }
}

export const size = (h: Household) => 1 + h.others.length

/** A person's name and whatever way to reach them they gave. With none,
 *  staff tick Do Not Contact, as Mission Flow asks. */
export function contact(p: Pick<Someone, 'first' | 'last' | 'email' | 'phone'>) {
  return {
    'First Name': p.first, 'Last Name': p.last,
    ...(p.email ? { Email: p.email } : {}), ...(p.phone ? { Phone: p.phone } : {}),
    ...(p.email || p.phone ? {} : { 'Do Not Contact': true }),
  }
}

/** The household fills in /f/register on their own phone before coming. */
export async function preRegister(browser: Browser, baseURL: string | undefined, rand: Rand, h: Household) {
  const device = await visitor(browser, baseURL, rand)
  await sendForm(await device.newPage(), 'register', {
    'Your first name': h.first, 'Your last name': h.last, ...(h.phone ? { Phone: h.phone } : {}),
    'Others in your household': h.others.map((o) => ({ Name: o.name, Age: o.age })),
    'Zip code': h.zip, 'Dietary needs': h.diet, 'Household income': h.income,
  })
  await device.close()
}

/** Intake: looks the person up first, adds them only if they are new, then
 *  registers the household as eligible from `date`, and closes their
 *  pre-registration entry if they sent one. Returns the household's id. */
export async function registerHousehold(page: Page, h: Household, date: Date, preRegistered: boolean): Promise<string> {
  const people = await search(page, h.full, 'People')
  const already = people.filter({ hasText: new RegExp(`^\\s*${escapeRegex(h.full)}(\\s|$)`) })
  if (!(await already.count())) {
    await newRecord(page, 'person', { ...contact(h), Type: 'Program Participant' })
  }
  const id = await newRecord(page, 'household', {
    'Household name': h.name, 'Primary contact': { find: h.full, pick: h.full },
    Adults: h.adults, Children: h.children, Seniors: h.seniors,
    ...(h.others.length ? { Members: h.others.map((o) => `${o.name} (${o.age})`).join(', ') } : {}),
    'Zip code': h.zip, 'Income band': h.income, 'Eligibility date': isoDate(date), 'Dietary needs': h.diet,
  })
  if (preRegistered) {
    await openEntries(page, 'Household pre-registration')
    await moveEntry(entry(page, h.first, h.last), 'Registered')
  }
  return id
}

/** A pantry volunteer finds the household by name and records what they
 *  took home. */
export async function giveFood(page: Page, h: Household, site: string, date: Date, pounds: number, items: number) {
  await openFromSearch(page, h.full, 'Households', h.name)
  await newRecord(page, 'distribution', {
    Visit: `${h.name} ${isoDate(date)}`, 'Visit date': isoDate(date), Household: { find: h.full, pick: h.name },
    Site: { find: site }, Pounds: pounds, Items: items,
  })
}

/** About 30 lb a visit plus 8 for each extra person, as pantries plan it. */
export const poundsFor = (rand: Rand, h: Household) => 22 + 8 * size(h) + rand.int(-4, 6)

/** A volunteer as they sign up: someone with an email address. */
export function aVolunteer(rand: Rand): Someone {
  const p = someone(rand)
  return { ...p, email: p.email || `${p.first}.${p.last}`.normalize('NFKD').replace(/[^A-Za-z.]/g, '').toLowerCase() + '@example.com' }
}

/** The shift as the volunteer form lists it. */
export interface ShiftRef { name: string; hours: number }

/** A volunteer signs up for a shift at /f/volunteer on their own device,
 *  typing the start of its name. */
export async function volunteerOnline(browser: Browser, baseURL: string | undefined, rand: Rand, v: Someone, shift: ShiftRef, first: boolean) {
  const device = await visitor(browser, baseURL, rand)
  await sendForm(await device.newPage(), 'volunteer', {
    'First name': v.first, 'Last name': v.last, Email: v.email, ...(v.phone ? { Phone: v.phone } : {}),
    Shift: { find: shift.name.slice(0, 6), pick: shift.name }, 'This is my first time': first, 'I agree to the safety rules': true,
  })
  await device.close()
}

/** The volunteer coordinator signs someone up for a shift, adding them if
 *  they are new. Returns the signup's id, or null when they are already on
 *  that shift (a second sign-up for it). */
export async function signUp(page: Page, v: Someone, shift: ShiftRef): Promise<string | null> {
  await openFromSearch(page, shift.name, 'Shifts', shift.name)
  if (await (await related(page, 'Shift Signups')).filter({ hasText: v.full }).count()) return null
  const people = await search(page, v.full, 'People')
  if (!(await people.filter({ hasText: new RegExp(`^\\s*${escapeRegex(v.full)}(\\s|$)`) }).count())) {
    await newRecord(page, 'person', {
      'First Name': v.first, 'Last Name': v.last, Email: v.email, ...(v.phone ? { Phone: v.phone } : {}), Type: 'Volunteer',
    })
  }
  return newRecord(page, 'shiftSignup', {
    Signup: `${v.full} – ${shift.name}`, Shift: { find: shift.name }, Volunteer: { find: v.full, pick: v.full }, Status: 'Signed up',
  })
}

/** Turns a volunteer form entry into a signup and moves the entry on. */
export async function takeSignupEntry(page: Page, v: Someone, shift: ShiftRef): Promise<string | null> {
  const id = await signUp(page, v, shift)
  await openEntries(page, 'Volunteer sign-up', 'New')
  await moveEntry(entry(page, v.first, v.last).first(), id ? 'Signed up' : 'Done')
  return id
}

/** After the shift: attended with its hours, or a no-show. */
export async function markAttendance(page: Page, signupId: string, came: boolean, hours: number) {
  await editRecord(page, 'shiftSignup', signupId, came ? { Status: 'Attended', Hours: hours } : { Status: 'No-show' })
}

/** Someone who gives food: a person, or an organization such as a grocer
 *  or a school. */
export type Donor =
  | { kind: 'person'; who: Someone }
  | { kind: 'group'; name: string; type: 'Company' | 'School' | 'Congregation' }

export const donorName = (d: Donor) => (d.kind === 'person' ? d.who.full : d.name)

export function aDonor(rand: Rand): Donor {
  const kind = rand.weighted({ person: 5, company: 3, school: 2 })
  if (kind === 'person') return { kind, who: aVolunteer(rand) }
  if (kind === 'school') return { kind: 'group', type: 'School', name: `${rand.faker.location.street()} ${rand.pick(['Elementary', 'Middle School', 'High School'])}` }
  return { kind: 'group', type: 'Company', name: `${rand.faker.company.name()} ${rand.pick(['Market', 'Foods', 'Grocers', ''])}`.trim() }
}

/** Finds the donor by search, adding them if they are new. */
export async function findOrAddDonor(page: Page, d: Donor) {
  const name = donorName(d)
  const section = d.kind === 'person' ? 'People' : 'Groups'
  const rows = await search(page, name, section)
  if (await rows.filter({ hasText: new RegExp(`^\\s*${escapeRegex(name)}(\\s|$)`) }).count()) return
  if (d.kind === 'person') {
    await newRecord(page, 'person', { 'First Name': d.who.first, 'Last Name': d.who.last, Email: d.who.email, Type: 'Supporter' })
  } else {
    await newRecord(page, 'group', { Name: d.name, Type: d.type })
  }
}

export interface Load {
  name: string; date: Date; donor: Donor; category: string; pounds: number; value: number
  source: 'Food drive' | 'Grocery rescue' | 'Purchase' | 'Individual'
  drive: string
}

/** The warehouse lead weighs a load in and logs it. Returns its id. */
export async function logLoad(page: Page, load: Load): Promise<string> {
  await findOrAddDonor(page, load.donor)
  const name = donorName(load.donor)
  return newRecord(page, 'foodDonation', {
    Load: load.name, Received: isoDate(load.date),
    ...(load.donor.kind === 'person' ? { Donor: { find: name, pick: name } } : { 'Donor organization': { find: name, pick: name } }),
    Category: load.category, 'Weight (lb)': load.pounds, 'Estimated value': load.value, Source: load.source,
    Drive: { find: load.drive, pick: load.drive },
  })
}

export const CATEGORIES = ['Produce', 'Canned goods', 'Dairy', 'Meat', 'Bakery', 'Dry goods', 'Mixed']

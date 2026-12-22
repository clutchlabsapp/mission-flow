// What the food bank's staff enter on their first day, after the admin's
// setup: its partner agencies, its sites and the next two weeks of shifts.
// It is the same every run, so every process test starts from it.
import type { Page } from '@playwright/test'
import { isoDate } from '../../lib/ui/basics.ts'
import { newRecord } from '../../lib/ui/records.ts'

const day = (offset: number) => isoDate(new Date(Date.now() + offset * 86_400_000))

/** Partner agencies: they refer households and run some of the sites. */
export const AGENCIES = [
  { name: 'Grace Fellowship Church', type: 'Congregation' },
  { name: 'Eastside Elementary', type: 'School' },
  { name: 'County Family Services', type: 'Government' },
] as const

export const SITES = [
  { name: 'Main pantry', type: 'Pantry', address: '410 Mill Street', openDays: 'Tue, Thu, Sat' },
  { name: 'Mobile pantry', type: 'Mobile', address: 'Different stop each week', openDays: 'Wed' },
  { name: 'Grace Fellowship pantry', type: 'Agency', address: '88 Chapel Road', openDays: 'Mon', agency: 'Grace Fellowship Church' },
] as const

export interface Shift { name: string; site: string; inDays: number; starts: string; ends: string; role: string; slots: number }

/** The next two weeks at the main pantry and the mobile pantry. */
export const SHIFTS: Shift[] = [
  { name: 'Tue sorting', site: 'Main pantry', inDays: 2, starts: '9:00', ends: '12:00', role: 'Sorting', slots: 4 },
  { name: 'Tue distribution', site: 'Main pantry', inDays: 2, starts: '13:00', ends: '17:00', role: 'Distribution', slots: 6 },
  { name: 'Wed mobile driver', site: 'Mobile pantry', inDays: 3, starts: '8:00', ends: '14:00', role: 'Driver', slots: 2 },
  { name: 'Sat intake', site: 'Main pantry', inDays: 5, starts: '9:00', ends: '13:00', role: 'Intake', slots: 2 },
  { name: 'Sat distribution', site: 'Main pantry', inDays: 5, starts: '9:00', ends: '13:00', role: 'Distribution', slots: 8 },
  { name: 'Next Tue sorting', site: 'Main pantry', inDays: 9, starts: '9:00', ends: '12:00', role: 'Sorting', slots: 4 },
]

/** The year-round program food comes in under when it isn't from a drive. */
export const RESCUE = 'Grocery rescue'

/** An admin adds the partner agencies, the sites and the grocery rescue
 *  program. */
export async function addSites(page: Page) {
  for (const a of AGENCIES) await newRecord(page, 'group', { Name: a.name, Type: a.type })
  await newRecord(page, 'initiative', { Name: RESCUE, Type: 'Other', Status: 'Active', 'Start Date': day(-365) })
  for (const s of SITES) {
    await newRecord(page, 'site', {
      'Site name': s.name, 'Site type': s.type, Address: s.address, 'Open days': s.openDays,
      ...('agency' in s ? { 'Run by': { find: s.agency } } : {}),
    })
  }
}

/** The volunteer coordinator puts up the next two weeks of shifts. */
export async function addShifts(page: Page, shifts: Shift[] = SHIFTS) {
  for (const s of shifts) {
    await newRecord(page, 'shift', {
      Shift: s.name, Site: { find: s.site }, 'Shift date': day(s.inDays), Starts: s.starts, Ends: s.ends,
      Role: s.role, 'Slots needed': s.slots,
    })
  }
}

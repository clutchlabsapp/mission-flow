// What the arts center's staff enter on their first day, after the admin's
// setup: membership plans, this term, its teaching artists and courses.
// It is the same every run, so every process test starts from it.
import type { Page } from '@playwright/test'
import { isoDate } from '../../lib/ui/basics.ts'
import { newRecord } from '../../lib/ui/records.ts'

const day = (offset: number) => isoDate(new Date(Date.now() + offset * 86_400_000))

export const PLANS = [
  { name: 'Individual', price: 60, months: 12, discount: 10 },
  { name: 'Family', price: 120, months: 12, discount: 10 },
  { name: 'Patron', price: 250, months: 12, discount: 20 },
] as const

export const TERM = 'Spring term'

export const ARTISTS = [
  { first: 'Mei', last: 'Tanaka', email: 'mei.tanaka@example.net' },
  { first: 'Jordan', last: "O'Neill", email: 'jordan.oneill@example.net' },
  { first: 'Adaeze', last: 'Okonkwo', email: 'adaeze@example.net' },
  { first: 'Lucía', last: 'Fernández', email: 'lucia.f@example.net' },
] as const

export interface Course {
  title: string; artist: number; room: string; dayAndTime: string
  sessions: number; capacity: number; fee: number; ageRange: string
}

/** "Wheel throwing for teens" has 2 places, so it fills fast. */
export const COURSES: Course[] = [
  { title: 'Wheel throwing basics', artist: 0, room: 'Ceramics studio', dayAndTime: 'Tue 6–8pm', sessions: 8, capacity: 10, fee: 220, ageRange: 'Adults' },
  { title: 'Wheel throwing for teens', artist: 0, room: 'Ceramics studio', dayAndTime: 'Sat 10–12', sessions: 6, capacity: 2, fee: 150, ageRange: 'Teens 13-17' },
  { title: 'Screen printing', artist: 1, room: 'Print shop', dayAndTime: 'Wed 6–9pm', sessions: 6, capacity: 8, fee: 190, ageRange: 'Adults' },
  { title: 'Comics and zines', artist: 1, room: 'Print shop', dayAndTime: 'Sat 1–3pm', sessions: 6, capacity: 12, fee: 90, ageRange: 'Kids 6-12' },
  { title: 'Watercolor landscapes', artist: 2, room: 'Painting studio', dayAndTime: 'Thu 10–12', sessions: 8, capacity: 12, fee: 175, ageRange: 'Adults' },
  { title: 'Painting for families', artist: 2, room: 'Painting studio', dayAndTime: 'Sun 11–1', sessions: 4, capacity: 16, fee: 60, ageRange: 'All ages' },
  { title: 'Hip-hop dance', artist: 3, room: 'Dance studio', dayAndTime: 'Fri 4–5pm', sessions: 10, capacity: 15, fee: 120, ageRange: 'Kids 6-12' },
  { title: 'Digital illustration', artist: 3, room: 'Digital lab', dayAndTime: 'Mon 6–8pm', sessions: 6, capacity: 10, fee: 200, ageRange: 'Teens 13-17' },
]

/** An admin adds the plans; front desk can only read them. */
export async function addPlans(page: Page) {
  for (const p of PLANS) {
    await newRecord(page, 'membershipPlan', {
      'Plan name': p.name, Price: p.price, 'Length (months)': p.months, 'Class discount': p.discount,
    })
  }
}

/** The education director adds this term, its artists and its courses. */
export async function addTerm(page: Page) {
  await newRecord(page, 'initiative', {
    Name: TERM, Type: 'Other', Status: 'Active', 'Start Date': day(14), 'End Date': day(98),
  })
  for (const a of ARTISTS) {
    await newRecord(page, 'person', { 'First Name': a.first, 'Last Name': a.last, Email: a.email, Type: 'Other' })
  }
  for (const c of COURSES) {
    const artist = ARTISTS[c.artist]
    await newRecord(page, 'course', {
      'Course title': c.title, Term: { find: TERM }, 'Teaching artist': { find: artist.last, pick: `${artist.first} ${artist.last}` },
      Room: c.room, 'Day and time': c.dayAndTime, Sessions: c.sessions, Capacity: c.capacity, Fee: c.fee, 'Age range': c.ageRange,
    })
  }
}

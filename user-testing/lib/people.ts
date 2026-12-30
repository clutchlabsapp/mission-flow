// Made-up people with the messiness of real data: about 5% have no email,
// some names have accents or apostrophes, and phone numbers come in
// different formats.
import type { Rand } from './random.ts'

export interface Someone {
  first: string
  last: string
  /** Empty for the 5% who give no email. */
  email: string
  phone: string
  full: string
}

const ODD_LAST = ["O'Brien", "D'Angelo", 'Nguyễn', 'Müller', 'Søren', 'García-López', 'Van der Berg', "N'Diaye"]
const ODD_FIRST = ['José', 'Zoë', 'Siobhán', 'Renée', 'Łukasz', 'Ngọc', 'Anne-Marie', 'Chloé']

/** The part of an email before the @: first.last, in plain letters. */
export const handleOf = (first: string, last: string) =>
  `${first}.${last}`.normalize('NFKD').replace(/[^A-Za-z.]/g, '').toLowerCase()

/** A new person; pass `last` for someone in the same family. */
export function someone(rand: Rand, last?: string): Someone {
  const f = rand.faker
  const first = rand.chance(0.08) ? rand.pick(ODD_FIRST) : f.person.firstName()
  last ??= rand.chance(0.1) ? rand.pick(ODD_LAST) : f.person.lastName()
  // A number on the end keeps emails unique across a long run.
  const user = handleOf(first, last)
  const email = rand.chance(0.05) ? '' : `${user}${rand.int(1, 9999)}@${rand.pick(['example.com', 'example.net', 'example.org'])}`
  const digits = Array.from({ length: 7 }, () => rand.int(0, 9)).join('')
  const area = rand.int(201, 989)
  const formats = {
    dashed: `${area}-${digits.slice(0, 3)}-${digits.slice(3)}`,
    brackets: `(${area}) ${digits.slice(0, 3)}-${digits.slice(3)}`,
    dotted: `${area}.${digits.slice(0, 3)}.${digits.slice(3)}`,
    bare: `${area}${digits}`,
  }
  const phone = formats[rand.weighted({ dashed: 6, brackets: 2, dotted: 1, bare: 1 })]
  return { first, last, email, phone, full: `${first} ${last}` }
}

/** A person's name and whatever way to reach them they gave, for the New
 *  Person screen. With none, staff tick Do Not Contact, as Mission Flow asks. */
export function contact(p: Pick<Someone, 'first' | 'last' | 'email' | 'phone'>) {
  return {
    'First Name': p.first, 'Last Name': p.last,
    ...(p.email ? { Email: p.email } : {}), ...(p.phone ? { Phone: p.phone } : {}),
    ...(p.email || p.phone ? {} : { 'Do Not Contact': true }),
  }
}

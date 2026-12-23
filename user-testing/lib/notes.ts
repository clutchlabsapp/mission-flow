// What one scenario remembers: the made-up people in it, the records it has
// opened or made, and the figures it saw first. Feature files name these in
// braces, so {member} is a person who is different on every run and {n} is a
// number no other scenario uses. Everything else in a feature is typed as is.
import type { DataTable } from 'playwright-bdd'
import { type Someone, someone } from './people.ts'
import type { Rand } from './random.ts'
import { isoDate } from './ui/basics.ts'

const DAY = 86_400_000

/** A day as a feature says it ("today", "in 7 days", "3 months ago",
 *  "January 1", "December 12 last year"), or nothing when the text isn't one. */
export function dayFrom(text: string, today = new Date()): Date | undefined {
  if (text === 'today') return today
  if (text === 'tomorrow') return new Date(today.getTime() + DAY)
  const year = today.getUTCFullYear()
  const named = /^(January|December) (\d+)( last year)?$/.exec(text)
  if (named) return new Date(Date.UTC(year - (named[3] ? 1 : 0), named[1] === 'January' ? 0 : 11, Number(named[2])))
  const said = /^(?:in (\d+) (day|month)s?|(\d+) (day|month)s? ago)$/.exec(text)
  if (!said) return undefined
  const count = said[1] ? Number(said[1]) : -Number(said[3])
  if ((said[2] ?? said[4]) === 'day') return new Date(today.getTime() + count * DAY)
  return new Date(Date.UTC(today.getUTCFullYear(), today.getUTCMonth() + count, today.getUTCDate()))
}

/** What a view's groups held: how many records, and their total. */
export interface Groups { total: number; groups: Map<string, { count: number; sum: number }> }

export class Notes {
  private readonly people = new Map<string, Someone>()
  private readonly words = new Map<string, string>()
  private readonly records = new Map<string, string>()
  /** Each view as this scenario first found it, by name. */
  readonly views = new Map<string, Groups>()
  /** Who is signed in, by email address. */
  signedIn = ''

  constructor(readonly rand: Rand) {
    this.words.set('n', String(rand.int(10_000, 99_999)))
  }

  /** Makes up a person the feature calls {name}. They can be reached unless
   *  the feature says otherwise. */
  newPerson(name: string, given: { last?: string; reachable?: boolean } = {}): Someone {
    const p = someone(this.rand, given.last)
    const handle = `${p.first}.${p.last}`.normalize('NFKD').replace(/[^A-Za-z.]/g, '').toLowerCase()
    const reached = given.reachable ?? true
    return this.meet(name, {
      ...p, email: reached ? p.email || `${handle}${this.rand.int(1, 9999)}@example.com` : '', phone: reached ? p.phone : '',
    })
  }

  /** Lets the feature call someone who already exists {name}. */
  meet<T extends Someone>(name: string, who: T): T {
    this.people.set(name, who)
    return who
  }

  /** Whether a word is kept under {name}. */
  has = (name: string) => this.words.has(name)

  person(name: string): Someone {
    const found = this.people.get(name)
    if (!found) throw new Error(`Nobody is called {${name}} yet: start with "Given a new person, {${name}}"`)
    return found
  }

  /** Remembers a word or number under {name}. */
  keep(name: string, word: string) {
    this.words.set(name, word)
  }

  /** The text with its braces filled in: {member} is a full name, and
   *  {member.first}, .last, .email and .phone are its parts. */
  text(said: string): string {
    return said.replace(/\{(\w+)(?:\.(first|last|email|phone))?\}/g, (_, name: string, part?: keyof Someone) =>
      !part && this.words.has(name) ? this.words.get(name)! : this.person(name)[part ?? 'full'])
  }

  /** What a table's cell means: a day as a date box takes it, or text. */
  value(cell: string): string {
    const day = dayFrom(cell)
    return day ? isoDate(day) : this.text(cell)
  }

  /** A two-column table as labels and values, leaving out blank values. */
  values(table: DataTable): Record<string, string> {
    return Object.fromEntries(table.raw().map(([label, cell]) => [this.text(label), this.value(cell)] as const).filter(([, cell]) => cell !== ''))
  }

  /** A table with a heading row, as one object for each row, leaving out
   *  blank values. */
  rows(table: DataTable): Record<string, string>[] {
    return table.hashes().map((row) => Object.fromEntries(
      Object.entries(row).filter(([, cell]) => cell !== '').map(([column, cell]) => [column, this.value(cell)])))
  }

  /** The people in a column of a table, by the names in its braces. */
  peopleIn(table: DataTable, column: string): Someone[] {
    return table.hashes().map((row) => this.person(row[column].replace(/[{}]/g, '')))
  }

  remember(object: string, name: string, id: string) {
    this.records.set(`${object}: ${name}`, id)
  }

  /** The id of a record this scenario made or opened. */
  idOf(object: string, name: string): string | undefined {
    return this.records.get(`${object}: ${name}`)
  }
}

/** The address of a form a scenario makes, from its name. */
export const slugFor = (name: string) => name.toLowerCase().replace(/\W+/g, '-')

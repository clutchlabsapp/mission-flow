// The generator's moving parts, shared by every model: how big a run is,
// people working side by side in their own browsers, and a ledger of what
// they entered, which the reports are checked against at the end.
import type { Browser, Page } from '@playwright/test'
import type { Rand } from './random.ts'
import { signIn } from './ui/basics.ts'
import { visitor } from './ui/visitor.ts'
import { daysFrom } from '../lib/ui/basics.ts'

/** small: a month of work in 4 browsers, for every test run.
 *  full: a year in 8 browsers, run overnight and saved for demos. */
export const SIZE = process.env.RUN_SIZE === 'full' ? 'full' : 'small'
export const RUN = { small: { weeks: 4, browsers: 4 }, full: { weeks: 52, browsers: 8 } }[SIZE]

/** One piece of work, done by one person. */
export interface Job {
  what: string
  run: (page: Page) => Promise<void>
}

/** Someone working in their own browser: a signed-in staff member, or a
 *  lane of public visitors, each job on a new device of its own. */
export class Lane {
  readonly jobs: Job[] = []
  private page?: Page

  /** `open` gives the lane's browser page; with `fresh`, a new one for
   *  every job, closed when the job is done. */
  constructor(readonly who: string, private readonly open: () => Promise<Page>, private readonly fresh = false) {}

  add(what: string, run: (page: Page) => Promise<void>) {
    this.jobs.push({ what, run })
  }

  /** Does the lane's jobs in order, then empties the list. */
  async work() {
    for (const job of this.jobs.splice(0)) {
      const page = this.fresh ? await this.open() : (this.page ??= await this.open())
      try {
        await job.run(page)
      } catch (e) {
        throw new Error(`${this.who}, ${job.what}: ${(e as Error).message}`, { cause: e })
      } finally {
        if (this.fresh) await page.context().close()
      }
    }
  }
}

/** A staff member's lane: one browser, signed in once for the whole run. */
export function staffLane(browser: Browser, baseURL: string, who: string, email: string, password: string): Lane {
  return new Lane(who, async () => {
    const page = await (await browser.newContext({ baseURL })).newPage()
    await signIn(page, email, password)
    return page
  })
}

/** A lane of public visitors, each on a new device. */
export function visitorLane(browser: Browser, baseURL: string, rand: Rand, who = 'visitors'): Lane {
  return new Lane(who, async () => (await visitor(browser, baseURL, rand)).newPage(), true)
}

/** Runs every lane at once; each lane's jobs one after another. */
export async function together(lanes: Lane[]) {
  const results = await Promise.allSettled(lanes.map((lane) => lane.work()))
  const failed = results.find((r) => r.status === 'rejected')
  if (failed) throw (failed as PromiseRejectedResult).reason
}

/** Counts and sums of what was entered, by a key such as
 *  "revenue:Dues" or "enrolled:Hip-hop dance". */
export class Ledger {
  private readonly values = new Map<string, number>()

  add(key: string, amount = 1) {
    this.values.set(key, Math.round(((this.values.get(key) ?? 0) + amount) * 100) / 100)
  }

  get(key: string): number {
    return this.values.get(key) ?? 0
  }

  /** Every key starting with `prefix`, without it. */
  under(prefix: string): Map<string, number> {
    return new Map([...this.values].filter(([k]) => k.startsWith(prefix)).map(([k, v]) => [k.slice(prefix.length), v]))
  }

  toString(): string {
    return [...this.values].sort().map(([k, v]) => `${k}: ${v}`).join('\n')
  }
}

/** The calendar day `weeksAgo` weeks before today, plus `day` days. */
export function dayOf(weeksAgo: number, day = 0): Date {
  return daysFrom(day - weeksAgo * 7)
}

/** What a model's generator needs: browsers, the app's address, the run's
 *  own luck, and the ledger to add to. */
export interface Play { browser: Browser; url: string; rand: Rand; ledger: Ledger }

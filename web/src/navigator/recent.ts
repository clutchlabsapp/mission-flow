/** What each person opens from the search box, kept in their browser only,
 *  so what they use most and most lately ranks higher and an empty box can
 *  offer it again. */

export interface RecentEntry {
  key: string
  label: string
  to: string
  tag: string
  detail?: string
  count: number
  /** When it was last opened, in milliseconds. */
  last: number
}

/** The part of localStorage this needs, so tests can pass their own. */
export interface Storage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
}

const KEPT = 50
const DAY = 24 * 60 * 60 * 1000

export class Recents {
  private entries: RecentEntry[] = []
  private storage: Storage | null
  private storageKey: string
  private now: () => number

  // Plain fields rather than constructor shorthand, which Node's type
  // stripping in the tests cannot run.
  constructor(storage: Storage | null, storageKey: string, now = () => Date.now()) {
    this.storage = storage
    this.storageKey = storageKey
    this.now = now
    try {
      const saved = JSON.parse(storage?.getItem(storageKey) ?? '[]')
      if (Array.isArray(saved)) this.entries = saved.filter((e) => e && typeof e.key === 'string' && typeof e.to === 'string')
    } catch {
      this.entries = []
    }
  }

  /** Notes that something was opened. */
  opened(entry: Omit<RecentEntry, 'count' | 'last'>) {
    const was = this.entries.find((e) => e.key === entry.key)
    this.entries = this.entries.filter((e) => e.key !== entry.key)
    this.entries.unshift({ ...entry, count: (was?.count ?? 0) + 1, last: this.now() })
    this.entries = this.entries.slice(0, KEPT)
    try {
      this.storage?.setItem(this.storageKey, JSON.stringify(this.entries))
    } catch {
      // Storage may be full or blocked; ranking just forgets.
    }
  }

  /** Most recent first. */
  list(): RecentEntry[] {
    return [...this.entries]
  }

  /** Extra points, up to 20: more for things opened often, and more for
   *  things opened in the last few days. */
  boost(key: string): number {
    const entry = this.entries.find((e) => e.key === key)
    if (!entry) return 0
    const often = Math.min(12, 4 * Math.log2(entry.count + 1))
    const lately = Math.max(0, 8 * (1 - (this.now() - entry.last) / (7 * DAY)))
    return often + lately
  }
}

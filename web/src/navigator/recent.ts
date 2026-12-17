/** What each person opens from the search box, kept in their browser only,
 *  so what they use most and most lately ranks higher and an empty box can
 *  offer it again.
 *
 *  Only where things are is kept, never what they are called: names of
 *  people and records would otherwise stay on a shared computer after
 *  signing out, and go stale when renamed. The box looks names up when it
 *  shows the list, which also drops anything no longer allowed. Signing out
 *  clears it all. */

export interface RecentEntry {
  key: string
  to: string
  tag: string
  count: number
  /** When it was last opened, in milliseconds. */
  last: number
}

/** The part of localStorage this needs, so tests can pass their own. */
export interface Storage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
  removeItem(key: string): void
  key(index: number): string | null
  readonly length: number
}

const KEPT = 50
const DAY = 24 * 60 * 60 * 1000
const PREFIX = 'mission-flow-navigator-'

/** The storage key for one person's list. */
export function recentsKey(userId: string): string {
  return PREFIX + userId
}

/** Removes every person's list from this browser, on signing out. */
export function forgetRecents(storage: Storage | null) {
  if (!storage) return
  try {
    const keys: string[] = []
    for (let i = 0; i < storage.length; i++) {
      const key = storage.key(i)
      if (key?.startsWith(PREFIX)) keys.push(key)
    }
    for (const key of keys) storage.removeItem(key)
  } catch {
    // Storage may be blocked; then nothing was kept either.
  }
}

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
      if (Array.isArray(saved)) {
        this.entries = saved
          .filter((e) => e && typeof e.key === 'string' && typeof e.to === 'string')
          // Lists kept before names were left out lose them here.
          .map((e) => ({ key: e.key, to: e.to, tag: String(e.tag ?? ''), count: Number(e.count) || 1, last: Number(e.last) || 0 }))
      }
    } catch {
      this.entries = []
    }
    this.save()
  }

  /** Notes that something was opened. */
  opened(entry: { key: string; to: string; tag: string }) {
    const was = this.entries.find((e) => e.key === entry.key)
    this.entries = this.entries.filter((e) => e.key !== entry.key)
    this.entries.unshift({ key: entry.key, to: entry.to, tag: entry.tag, count: (was?.count ?? 0) + 1, last: this.now() })
    this.entries = this.entries.slice(0, KEPT)
    this.save()
  }

  /** Forgets one entry, such as a record that is gone or no longer allowed. */
  forget(key: string) {
    this.entries = this.entries.filter((e) => e.key !== key)
    this.save()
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

  private save() {
    try {
      this.storage?.setItem(this.storageKey, JSON.stringify(this.entries))
    } catch {
      // Storage may be full or blocked; ranking just forgets.
    }
  }
}

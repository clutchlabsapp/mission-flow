// "Loading…" for a page that is slow to fill. A quick answer shows nothing,
// so most pages don't flash; one that takes longer than a moment says it is
// still working instead of sitting blank.

export interface Timers {
  later(run: () => void, ms: number): unknown
  cancel(handle: unknown): void
}

const browserTimers: Timers = {
  later: (run, ms) => setTimeout(run, ms),
  cancel: (handle) => clearTimeout(handle as ReturnType<typeof setTimeout>),
}

/** Returns `track`: wrap each load in it. `show(true)` comes only once some
 *  load has run for `after` ms, and `show(false)` once every load has ended,
 *  so a search typed while the page loads doesn't hide the note early. */
export function slowness(show: (on: boolean) => void, after = 300, timers: Timers = browserTimers) {
  let running = 0
  let timer: unknown = null
  let shown = false

  function end() {
    running--
    if (running > 0) return
    if (timer !== null) timers.cancel(timer)
    timer = null
    if (shown) show((shown = false))
  }

  return async function track<T>(work: Promise<T> | (() => Promise<T>)): Promise<T> {
    running++
    if (running === 1 && !shown) timer = timers.later(() => { timer = null; show((shown = true)) }, after)
    try {
      return await (typeof work === 'function' ? work() : work)
    } finally {
      end()
    }
  }
}

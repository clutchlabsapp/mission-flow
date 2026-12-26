// Where the window goes when the page changes, for routes with no #part.
//
// Back and forward return to where the person was. A link to another page
// starts at its top: without this a long list or record, scrolled down,
// opened the next page partway down, out of sight of its title. A change
// that stays on the same page (a filter, a sort, a tab kept in the query)
// leaves the scroll alone, so the person keeps their place.

export interface Place {
  path: string
}

export type Scroll = { left: number, top: number } | false

export function scrollFor(to: Place, from: Place, saved: { left: number, top: number } | null): Scroll {
  if (saved) return saved
  if (to.path === from.path) return false
  return { left: 0, top: 0 }
}

/** Resolves once the page is tall enough to scroll to `top`, or after
 *  `limit` ms. Going back restores a place in a page whose rows arrive after
 *  it draws: scrolled at once, the browser would stop short at what fits. */
export function whenReachable(
  top: number,
  room: () => number,
  { limit = 3000, every = 50, now = () => Date.now(), later = (f: () => void, ms: number) => { setTimeout(f, ms) } } = {},
): Promise<void> {
  const started = now()
  return new Promise((resolve) => {
    const look = () => {
      if (room() >= top || now() - started >= limit) resolve()
      else later(look, every)
    }
    look()
  })
}

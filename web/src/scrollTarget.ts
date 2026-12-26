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

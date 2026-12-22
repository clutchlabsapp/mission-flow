// A table too wide for the screen scrolls sideways inside its .table-wrap.
// Someone on a keyboard can only scroll a box they can reach, so while a
// wrap scrolls it takes focus (tabindex 0) and is a region named after its
// card's title, which a screen reader reads out on reaching it. A wrap that
// fits gets none of that, so it adds no extra stop to the Tab order.
// Watching the whole page means every table gets this, current and future.
// Help pages hold plain tables and code samples that scroll by themselves.
const SELECTOR = '.table-wrap, .help-content table, .help-content pre'
const MARK = 'data-scroll-region'

// Both the wrap and what it holds are watched: rows arriving or a column
// widening changes the table's size without always changing the wrap's.
const sizes = new ResizeObserver((entries) => {
  for (const entry of entries) {
    const wrap = (entry.target as HTMLElement).closest<HTMLElement>(SELECTOR)
    if (wrap) update(wrap)
  }
})

function nameOf(wrap: HTMLElement): string {
  const card = wrap.closest('.card')
  const title = card?.querySelector('.section-title, h2, h3')?.textContent?.trim()
    || wrap.closest('.help-main')?.querySelector('h2')?.textContent?.trim()
    || document.querySelector('h1')?.textContent?.trim()
  const kind = wrap.matches('pre') ? 'code' : 'table'
  return title ? `${title} ${kind}` : kind
}

function update(wrap: HTMLElement) {
  const scrolls = wrap.scrollWidth > wrap.clientWidth + 1
  if (scrolls && !wrap.hasAttribute(MARK)) {
    wrap.setAttribute(MARK, '')
    wrap.setAttribute('tabindex', '0')
    // A table that scrolls by itself must stay a table to a screen reader.
    if (!wrap.matches('table')) wrap.setAttribute('role', 'region')
    wrap.setAttribute('aria-label', nameOf(wrap))
  } else if (!scrolls && wrap.hasAttribute(MARK)) {
    for (const a of [MARK, 'tabindex', 'role', 'aria-label']) wrap.removeAttribute(a)
  }
}

function observe(wrap: HTMLElement) {
  sizes.observe(wrap)
  if (wrap.firstElementChild) sizes.observe(wrap.firstElementChild)
}

function watch(root: ParentNode) {
  root.querySelectorAll<HTMLElement>(SELECTOR).forEach(observe)
}

/** Starts watching the page for tables that scroll. */
export function watchScrollRegions() {
  watch(document)
  new MutationObserver((changes) => {
    for (const change of changes) {
      change.addedNodes.forEach((node) => {
        if (!(node instanceof HTMLElement)) return
        if (node.matches(SELECTOR)) observe(node)
        watch(node)
      })
    }
  }).observe(document.body, { childList: true, subtree: true })
}

// The browser's storage can be blocked or full. These treat that as nothing
// kept, so a choice simply lasts for this page.

/** What this browser kept under key, or null. */
export function stored(key: string): string | null {
  try { return localStorage.getItem(key) } catch { return null }
}

/** Keeps value under key, or forgets the key when value is null. */
export function store(key: string, value: string | null) {
  try {
    if (value === null) localStorage.removeItem(key)
    else localStorage.setItem(key, value)
  } catch { /* not kept */ }
}

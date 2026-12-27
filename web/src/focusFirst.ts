// The first box someone can type in or choose from, in the order shown.
// Hidden, disabled and read-only boxes are skipped: the cursor can't do
// anything in them.
export const FOCUSABLE = [
  'input:not([type="hidden"]):not(:disabled):not([readonly])',
  'select:not(:disabled)',
  'textarea:not(:disabled):not([readonly])',
].join(', ')

/** Puts the cursor in the first box inside `root`. Returns whether it did. */
export function focusFirst(root: ParentNode | null | undefined): boolean {
  const box = root?.querySelector<HTMLElement>(FOCUSABLE)
  if (!box) return false
  box.focus()
  return true
}

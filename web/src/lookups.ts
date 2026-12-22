/** Checks every lookup box under root holds a record that was picked, not
 *  just typed text, which no save would keep. A box that doesn't says so,
 *  and the first one gets the focus. */
export function lookupsPicked(root: ParentNode | null | undefined): boolean {
  const boxes = root ? Array.from(root.querySelectorAll<HTMLInputElement>('.lookup input')) : []
  const unpicked = boxes.filter((box) => !box.checkValidity())
  unpicked[0]?.focus()
  return !unpicked.length
}

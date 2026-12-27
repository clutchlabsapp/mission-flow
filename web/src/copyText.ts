// Copy buttons. Browsers allow navigator.clipboard only on https or
// localhost, so on an install served over plain http it is missing or
// refuses. Then the text is put in a hidden box, selected and copied the
// older way, which still works there.

export interface Clipboard {
  writeText(text: string): Promise<void>
}

export interface CopyWays {
  clipboard?: Clipboard
  /** Copies by selecting the text; true when the browser says it copied. */
  bySelecting(text: string): boolean
}

function bySelecting(text: string): boolean {
  const box = document.createElement('textarea')
  box.value = text
  box.setAttribute('readonly', '')
  box.style.position = 'fixed'
  box.style.opacity = '0'
  box.style.pointerEvents = 'none'
  document.body.append(box)
  const focused = document.activeElement as HTMLElement | null
  box.select()
  box.setSelectionRange(0, text.length)
  let copied = false
  try {
    copied = document.execCommand('copy')
  } catch {
    copied = false
  }
  box.remove()
  focused?.focus?.()
  return copied
}

const browser = (): CopyWays => ({
  clipboard: typeof navigator !== 'undefined' && window.isSecureContext ? navigator.clipboard : undefined,
  bySelecting,
})

/** Copies text, and says whether it worked, so a button can show Copied or ask
 * the person to copy it by hand. */
export async function copyText(text: string, ways: CopyWays = browser()): Promise<boolean> {
  if (ways.clipboard) {
    try {
      await ways.clipboard.writeText(text)
      return true
    } catch {
      // Refused (no permission, or the page lost focus): try the older way.
    }
  }
  return ways.bySelecting(text)
}

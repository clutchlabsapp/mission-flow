/** The people an email goes to, as the To, Cc and Bcc boxes keep them. */
export interface Recipient {
  address: string
  /** Who it is, when picked from People; blank for a typed address. */
  name?: string
  personId?: string
}

/** The most To, Cc and Bcc addresses one email may have together, as the
 *  server allows. */
export const MAX_RECIPIENTS = 50

const ADDRESS = /^[^\s@<>(),;:"[\]]+@[^\s@<>(),;:"[\]]+\.[^\s@<>(),;:"[\]]+$/

/** Whether text is one plain email address, such as ada@example.org. */
export function isAddress(text: string) {
  return ADDRESS.test(text.trim())
}

/** Reads what someone typed or pasted: addresses separated by commas,
 *  semicolons, spaces or lines, each bare or as Name <address>, the way a
 *  mail app copies them. What isn't an address is handed back as left. */
export function readAddresses(text: string): { found: Recipient[]; left: string } {
  const found: Recipient[] = []
  const left: string[] = []
  let rest = text
  // Name <address> first: its name may hold spaces.
  rest = rest.replace(/"?([^"<,;\n]*?)"?\s*<([^<>]+)>/g, (whole, name: string, address: string) => {
    if (!isAddress(address)) return whole
    found.push({ address: address.trim(), name: name.trim() || undefined })
    return ' '
  })
  for (const part of rest.split(/[\s,;]+/)) {
    if (!part) continue
    if (isAddress(part)) found.push({ address: part })
    else left.push(part)
  }
  return { found, left: left.join(' ') }
}

/** The list with these added, leaving out any it has already, whatever
 *  their case. */
export function withRecipients(list: Recipient[], more: Recipient[]): Recipient[] {
  const out = [...list]
  for (const r of more) {
    if (!out.some((have) => same(have.address, r.address))) out.push(r)
  }
  return out
}

/** Whether two addresses are one: mail servers take either case. */
export function same(a: string, b: string) {
  return a.trim().toLowerCase() === b.trim().toLowerCase()
}

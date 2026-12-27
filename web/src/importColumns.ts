// Which column of an imported file holds record IDs, by its heading.

const key = (text: string) => text.normalize('NFKD').replace(/[\u0300-\u036f]/g, '').replace(/[^\p{L}\p{N}]/gu, '').toLowerCase()

/** The first column headed with the words an export uses for record IDs in
 *  the language shown (`label`), or -1. Case, accents, spaces and
 *  punctuation don't count, as they don't for field names. */
export function recordIdColumn(columns: string[], label: string): number {
  const want = key(label)
  return want ? columns.findIndex((column) => key(column) === want) : -1
}

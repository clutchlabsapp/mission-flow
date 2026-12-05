/** `firstName`, `first_name` or `first-name` → `First Name`. */
export function labelFromApiName(apiName: string): string {
  return apiName
    .replace(/[_-]+/g, ' ')
    .replace(/([a-z0-9])([A-Z])/g, '$1 $2')
    .replace(/([A-Z]+)([A-Z][a-z])/g, '$1 $2')
    .trim()
    .split(/\s+/)
    .filter(Boolean)
    .map((word) => word[0].toUpperCase() + word.slice(1))
    .join(' ')
}

/** A plain English plural, good enough to prefill a field the admin can edit. */
export function pluralize(label: string): string {
  if (!label) return ''
  if (/[^aeiou]y$/i.test(label)) return `${label.slice(0, -1)}ies`
  if (/(s|x|z|ch|sh)$/i.test(label)) return `${label}es`
  return `${label}s`
}

/**
 * `How many children?` → `howManyChildren`: an API name from a label, for a
 * name nobody will type. A leading number gets a letter in front, and a name
 * already taken gets a number after it.
 */
export function apiNameFromLabel(label: string, taken: Iterable<string> = []): string {
  const words = label.normalize('NFKD').replace(/[^A-Za-z0-9]+/g, ' ').trim().split(' ').filter(Boolean)
  let name = words
    .map((word, i) => (i === 0 ? word.toLowerCase() : word[0].toUpperCase() + word.slice(1).toLowerCase()))
    .join('')
  if (!name) name = 'question'
  if (!/^[A-Za-z]/.test(name)) name = `q${name}`
  name = name.slice(0, 56)
  const used = new Set(taken)
  let candidate = name
  for (let n = 2; used.has(candidate); n++) candidate = `${name}${n}`
  return candidate
}

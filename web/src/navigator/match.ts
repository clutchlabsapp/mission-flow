/** Forgiving matching for the search box's "go to" results: whole words,
 *  word starts in any order ("fields person"), and letters in order with
 *  gaps ("pfld" for Person fields, "obj mgr" for Object Manager). Scores run
 *  from 0 (no match) to 100 (the same text). */

/** Lower case without accents, so "Café" matches "cafe". */
export function normalize(text: string): string {
  return text.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().trim()
}

/** How many of the letters must start a word or follow the last one. */
const SUBSEQUENCE_TIGHTNESS = 0.62

function words(text: string): string[] {
  return text.split(/[^\p{L}\p{N}]+/u).filter(Boolean)
}

/** How well the query matches one piece of text; both already normalized. */
export function scoreText(query: string, text: string): number {
  if (!query || !text) return 0
  if (text === query) return 100
  if (text.startsWith(query)) return 90
  const tokens = words(query)
  const textWords = words(text)
  if (tokens.length && tokens.every((t) => textWords.some((w) => w.startsWith(t)))) {
    return 80 - Math.min(textWords.length, 10)
  }
  if (text.includes(query)) return 70
  if (tokens.length > 1 && tokens.every((t) => text.includes(t))) return 60
  return subsequence(tokens.join(''), text)
}

/** Every letter of the query in order somewhere in the text, scoring 30 to
 *  50: higher when the letters land on word starts or run together. The
 *  first letter must start a word, and letters scattered through the middle
 *  of words are too loose to count: "sam" would otherwise find
 *  "Transaction Method". */
function subsequence(query: string, text: string): number {
  if (!query) return 0
  // The first letter must start a word, as people type the start of what
  // they mean.
  let at = [...text.matchAll(/(?:^|[^\p{L}\p{N}])(\p{L}|\p{N})/gu)]
    .map((m) => m.index! + m[0].length - 1)
    .find((i) => text[i] === query[0]) ?? -1
  if (at < 0) return 0
  let points = 0
  let previous = -2
  for (const letter of query) {
    const found = text.indexOf(letter, at)
    if (found < 0) return 0
    const wordStart = found === 0 || !/[\p{L}\p{N}]/u.test(text[found - 1])
    points += wordStart ? 3 : found === previous + 1 ? 2 : 1
    previous = found
    at = found + 1
  }
  const tightness = points / (3 * query.length)
  return tightness < SUBSEQUENCE_TIGHTNESS ? 0 : 30 + 20 * tightness
}

/** The best score over a thing's label, other names for it (weighted a
 *  little lower) and its detail line (lower still). */
export function score(query: string, label: string, keywords: string[] = [], detail = ''): number {
  const q = normalize(query)
  if (!q) return 0
  let best = scoreText(q, normalize(label))
  for (const keyword of keywords) best = Math.max(best, 0.85 * scoreText(q, normalize(keyword)))
  if (detail) best = Math.max(best, 0.7 * scoreText(q, normalize(detail)))
  return best
}

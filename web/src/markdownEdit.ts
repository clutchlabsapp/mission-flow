// The markdown editor's buttons: each changes the words and says what to
// select afterwards. Selected words are wrapped, or unwrapped if they already
// are; with nothing selected, the marks go in with the cursor between them,
// ready to type.

/** Words with a selection in them, from start to end. */
export interface Edit { text: string; start: number; end: number }

export type Action = 'bold' | 'italic' | 'link' | 'heading' | 'bullets' | 'numbers'

/** How many of `mark` sit right before `at`, and right after `end`. */
function runs(text: string, at: number, end: number, mark: string) {
  let before = 0
  while (text[at - before - 1] === mark) before++
  let after = 0
  while (text[end + after] === mark) after++
  return Math.min(before, after)
}

/** Bold is two stars and italic one, so three around words are both. */
function wrap(edit: Edit, stars: number): Edit {
  const { text, start, end } = edit
  const around = runs(text, start, end, '*')
  const has = stars === 2 ? around === 2 || around === 3 : around === 1 || around === 3
  if (has) {
    return { text: text.slice(0, start - stars) + text.slice(start, end) + text.slice(end + stars), start: start - stars, end: end - stars }
  }
  const mark = '*'.repeat(stars)
  return { text: text.slice(0, start) + mark + text.slice(start, end) + mark + text.slice(end), start: start + stars, end: end + stars }
}

/** The selected words become a link's words, and the cursor goes where its
 *  address is typed. With nothing selected, the cursor goes where the words are. */
function link(edit: Edit): Edit {
  const { text, start, end } = edit
  const words = text.slice(start, end)
  const made = `[${words}]()`
  const next = text.slice(0, start) + made + text.slice(end)
  const at = words ? start + made.length - 1 : start + 1
  return { text: next, start: at, end: at }
}

/** Each line the selection touches gets a mark at its start, such as "## "
 *  or "- "; if every one has it already, it comes off them all. A mark of
 *  the same kind, such as a heading of another size, is replaced. */
function prefix(edit: Edit, mark: (i: number) => string, has: RegExp, kind: RegExp = has): Edit {
  const { text, start, end } = edit
  const from = text.lastIndexOf('\n', start - 1) + 1
  const lineEnd = text.indexOf('\n', end)
  const to = lineEnd < 0 ? text.length : lineEnd
  const lines = text.slice(from, to).split('\n')
  const off = lines.every((line) => has.test(line))
  const changed = lines.map((line, i) => (off ? line.replace(has, '') : mark(i) + line.replace(kind, '')))
  const block = changed.join('\n')
  const next = text.slice(0, from) + block + text.slice(to)
  if (lines.length === 1) {
    const by = block.length - (to - from)
    const at = Math.max(from, start + by)
    return { text: next, start: at, end: Math.max(at, end + by) }
  }
  return { text: next, start: from, end: from + block.length }
}

export function apply(action: Action, edit: Edit): Edit {
  switch (action) {
    case 'bold': return wrap(edit, 2)
    case 'italic': return wrap(edit, 1)
    case 'link': return link(edit)
    case 'heading': return prefix(edit, () => '## ', /^## /, /^#{1,6} /)
    case 'bullets': return prefix(edit, () => '- ', /^- /, /^[-*] /)
    case 'numbers': return prefix(edit, (i) => `${i + 1}. `, /^\d+\. /)
  }
}

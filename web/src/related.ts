import { watch } from 'vue'
import { reachingLookups, type Related, type Worked } from './forms'
import type { FormQuestion, LookupChoices } from './types'

type Find = (question: string, search: string, row?: number, id?: string) => Promise<LookupChoices>

/** Each record picked in a lookup whose fields formulas read: the lookup,
 *  the row it is in, and the record's id. */
function picked(questions: FormQuestion[], worked: Worked) {
  const all: { question: string; row: number; id: string; reads: string[] }[] = []
  for (const l of reachingLookups(questions)) {
    if (!l.row) {
      const id = worked.values[l.field]
      if (typeof id === 'string' && id) all.push({ question: l.question, row: 0, id, reads: l.reads })
      continue
    }
    worked.rows[l.row]?.forEach((r, row) => {
      const id = r.values[l.field]
      if (typeof id === 'string' && id) all.push({ question: l.question, row, id, reads: l.reads })
    })
  }
  return all
}

/**
 * followRelated keeps related filled in with what lookups let formulas read
 * of the records picked: from each reply find gives, and by asking for any
 * record picked but not yet known, such as one a link prefilled into a
 * hidden question. It returns find, remembering what each reply carries.
 */
export function followRelated(related: Related, questions: () => FormQuestion[], worked: () => Worked, find: Find): Find {
  const asked = new Set<string>()
  const remember = (reply: LookupChoices) => {
    for (const choice of reply.choices) if (choice.fields) related[choice.id] = { ...related[choice.id], ...choice.fields }
    return reply
  }
  watch(() => picked(questions(), worked()), (all) => {
    for (const p of all) {
      const key = `${p.question}/${p.id}/${p.reads.join()}`
      const known = related[p.id]
      if ((known && p.reads.every((name) => name in known)) || asked.has(key)) continue
      asked.add(key)
      find(p.question, '', p.row, p.id).then(remember).catch(() => asked.delete(key))
    }
  }, { immediate: true })
  return async (question, search, row, id) => remember(await find(question, search, row, id))
}

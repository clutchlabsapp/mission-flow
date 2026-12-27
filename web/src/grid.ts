// An editable grid's rows: what each holds, what changed, and saving the
// changed ones one by one, so a row that is refused leaves the others saved.

export type Values = Record<string, unknown>

/** A row being edited: what it held when loaded or last saved, and now. */
export interface Draft { before: Values; now: Values }

const same = (a: unknown, b: unknown) => JSON.stringify(a ?? null) === JSON.stringify(b ?? null)

/** The fields of a row that differ from what it held, to save on their own. */
export function changes(draft: Draft): Values {
  return Object.fromEntries(Object.entries(draft.now).filter(([field, value]) => !same(value, draft.before[field])))
}

export const isChanged = (draft: Draft | undefined) => !!draft && Object.keys(changes(draft)).length > 0

/** What became of one row's save: its record as stored, or why not, with
 *  the fields at fault. */
export type Outcome = { ok: true; data: Values } | { ok: false; message: string; fields: Record<string, string> }

/** Saves each changed row in turn and says what became of each. One
 *  refused does not stop the rest. */
export async function saveRows(
  drafts: Map<string, Draft>,
  save: (id: string, data: Values) => Promise<Values>,
): Promise<Map<string, Outcome>> {
  const outcomes = new Map<string, Outcome>()
  for (const [id, draft] of drafts) {
    const data = changes(draft)
    if (!Object.keys(data).length) continue
    try {
      outcomes.set(id, { ok: true, data: await save(id, data) })
    } catch (e) {
      const error = e as Error & { fieldErrors?: { field: string | null; message: string }[] }
      const fields = Object.fromEntries((error.fieldErrors ?? []).filter((f) => f.field).map((f) => [f.field!, f.message]))
      outcomes.set(id, { ok: false, message: error.message, fields })
    }
  }
  return outcomes
}

// Saving changes to a record someone else may be changing too. The server
// refuses a save made from an out-of-date copy; that matters only when the
// other person changed one of the same fields. Otherwise the changes are
// saved again on top of theirs, and nobody is asked anything.
import type { ApiError } from './api.ts'
import type { RecordDTO } from './types.ts'

type Api = {
  get: <T>(path: string) => Promise<T>
  patch: <T>(path: string, body: unknown) => Promise<T>
}

/** Whether two field values are the same, empty counting as empty. */
export const same = (a: unknown, b: unknown) => JSON.stringify(a ?? null) === JSON.stringify(b ?? null)

/** The fields among `changed` that someone else also changed since `opened`. */
export function clashes(opened: RecordDTO['data'], theirs: RecordDTO['data'], changed: string[]): string[] {
  return changed.filter((field) => !same(opened[field], theirs[field]))
}

/** A save refused because someone else changed the same fields: `theirs` is
 *  the record as they saved it, `fields` the ones both changed. */
export class SaveConflict extends Error {
  readonly theirs: RecordDTO
  readonly fields: string[]
  /** `message` is the server's own refusal, in the reader's language. */
  constructor(theirs: RecordDTO, fields: string[], message = '') {
    super(message)
    this.theirs = theirs
    this.fields = fields
  }
}

/** Saves `data`, the fields changed since `opened`, as of that version. A
 *  few tries, in case others keep saving other fields meanwhile. */
export async function saveChanges(api: Api, path: string, opened: RecordDTO, data: Record<string, unknown>, extra: Record<string, unknown> = {}): Promise<RecordDTO> {
  let version = opened.updatedAt
  for (let tries = 0; ; tries++) {
    try {
      return await api.patch<RecordDTO>(path, { ...extra, data, updatedAt: version })
    } catch (e) {
      if ((e as ApiError).status !== 409 || tries >= 3) throw e
      const theirs = await api.get<RecordDTO>(path)
      const both = clashes(opened.data, theirs.data, Object.keys(data))
      if (both.length) throw new SaveConflict(theirs, both, (e as Error).message)
      version = theirs.updatedAt
    }
  }
}

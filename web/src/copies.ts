/** A deep copy of plain data, safe to edit without changing the original. */
export const copyOf = <T>(value: T): T => JSON.parse(JSON.stringify(value))

/** Whether two pieces of plain data hold the same values. */
export const sameData = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b)

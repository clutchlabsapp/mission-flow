/** The date n days after from, as YYYY-MM-DD. */
export function addDays(from: Date, n: number): string {
  return new Date(from.getTime() + n * 86_400_000).toISOString().slice(0, 10)
}

/** Today, as YYYY-MM-DD. */
export const today = (): string => addDays(new Date(), 0)

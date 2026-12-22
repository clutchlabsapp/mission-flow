import type { Words } from '../types.ts'

/** The languages this build carries besides English, by the tag a browser
 *  reports. Each is a file of its own, fetched only by someone reading it. */
export const shipped: Record<string, () => Promise<Words>> = {
  es: () => import('./es.ts').then((m) => m.words),
  fr: () => import('./fr.ts').then((m) => m.words),
  zh: () => import('./zh.ts').then((m) => m.words),
}

/** What the server says, in English: fetched only to translate it. */
export const serverEnglish = (): Promise<Words> => import('./server.ts').then((m) => m.server)

import type { Catalog } from '../types.ts'

/**
 * Spanish. Empty until someone writes it: until this catalog has a translation
 * for every key in en.ts the app keeps speaking English, and <html lang> keeps
 * saying English. i18n.test.ts enforces that, so the first key added here has
 * to come with the rest.
 */
export const catalog: Catalog = {}

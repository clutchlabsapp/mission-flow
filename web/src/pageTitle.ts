import { reactive } from 'vue'
import { setupPage } from './adminTypes.ts'

// The browser tab's title. A record's page names the record and a Setup page
// names itself, so a row of tabs can be told apart; every other page shows
// the app's name alone.

/** The name a page has put forward, such as the record it shows. */
export const pageName = reactive({ value: '' })

/** What a page at this address is called before it says anything itself. */
export const nameForPath = (path: string) => setupPage(path)?.label ?? ''

/** The tab's text: the page's name, then the app's. */
export function composeTitle(name: string, appName: string): string {
  const clean = name.trim()
  return clean && clean !== appName ? `${clean} · ${appName}` : appName
}

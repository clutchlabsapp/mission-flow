// Stands in for i18n/catalogs.ts in the script other sites load, which is one
// file: the languages stay beside it on the server, and a visitor's browser
// fetches only the one it reads.
import { apiConfig } from '../api'
import type { Words } from '../types'

const fetched = async (name: string): Promise<Words> => {
  const res = await fetch(`${apiConfig.base.replace(/\/api$/, '')}/embed/words/${name}.json`)
  if (!res.ok) throw new Error(res.statusText)
  return res.json()
}

export const shipped: Record<string, () => Promise<Words>> = {
  es: () => fetched('es'),
  fr: () => fetched('fr'),
  zh: () => fetched('zh'),
}
export const serverEnglish = () => fetched('server')

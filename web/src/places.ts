import { language } from './i18n.ts'
import type { FieldDef, PicklistValue } from './types'

// Countries and the states inside them. A country picklist stores ISO codes,
// so its names come from the browser in the reader's own language, the way
// Setup's Languages page names languages.

/** A country's name in the language being read, or the field's own label. */
export function countryName(code: string, label?: string): string {
  try {
    const name = new Intl.DisplayNames([language.inUse], { type: 'region' }).of(code)
    if (name && name !== code) return name
  } catch {
    // Not a code the browser knows, such as an imported "USA".
  }
  return label ?? code
}

/** What a picklist choice is called on screen. */
export const choiceLabel = (field: FieldDef, choice: PicklistValue) =>
  field.valueList === 'countries' ? countryName(choice.value, choice.label) : choice.label

/** A picklist's choices to offer: countries in the reader's alphabetical
 *  order, the rest as the field lists them. A value the list lacks, such as
 *  an imported country, stays offered so saving doesn't drop it. */
export function choicesFor(field: FieldDef, current?: unknown): { value: string; label: string }[] {
  const active = (field.picklistValues ?? []).filter((p) => p.active)
  const out = active.map((p) => ({ value: p.value, label: choiceLabel(field, p) }))
  if (field.valueList === 'countries') out.sort((a, b) => a.label.localeCompare(b.label, language.inUse))
  if (typeof current === 'string' && current && !out.some((o) => o.value === current)) {
    const known = field.picklistValues?.find((p) => p.value === current)
    out.unshift({ value: current, label: known ? choiceLabel(field, known) : current })
  }
  return out
}

const US = 'Alabama|Alaska|Arizona|Arkansas|California|Colorado|Connecticut|Delaware|District of Columbia|Florida|Georgia|Hawaii|Idaho|Illinois|Indiana|Iowa|Kansas|Kentucky|Louisiana|Maine|Maryland|Massachusetts|Michigan|Minnesota|Mississippi|Missouri|Montana|Nebraska|Nevada|New Hampshire|New Jersey|New Mexico|New York|North Carolina|North Dakota|Ohio|Oklahoma|Oregon|Pennsylvania|Rhode Island|South Carolina|South Dakota|Tennessee|Texas|Utah|Vermont|Virginia|Washington|West Virginia|Wisconsin|Wyoming' // not words: place names, as each place writes them
const CA = 'Alberta|British Columbia|Manitoba|New Brunswick|Newfoundland and Labrador|Northwest Territories|Nova Scotia|Nunavut|Ontario|Prince Edward Island|Quebec|Saskatchewan|Yukon' // not words: place names, as each place writes them
const AU = 'Australian Capital Territory|New South Wales|Northern Territory|Queensland|South Australia|Tasmania|Victoria|Western Australia' // not words: place names, as each place writes them
const MX = 'Aguascalientes|Baja California|Baja California Sur|Campeche|Chiapas|Chihuahua|Coahuila|Colima|Durango|Guanajuato|Guerrero|Hidalgo|Jalisco|Mexico City|México|Michoacán|Morelos|Nayarit|Nuevo León|Oaxaca|Puebla|Querétaro|Quintana Roo|San Luis Potosí|Sinaloa|Sonora|Tabasco|Tamaulipas|Tlaxcala|Veracruz|Yucatán|Zacatecas' // not words: place names, as each place writes them
const GB = 'England|Northern Ireland|Scotland|Wales' // not words: place names, as each place writes them

const split = (list: string) => list.split('|')

const SUBDIVISIONS: Record<string, string[]> = {
  AU: split(AU), CA: split(CA), GB: split(GB), MX: split(MX), US: split(US),
}

/** The states or provinces of a country, where the app knows them. */
export function subdivisionsOf(country: unknown): string[] | undefined {
  return typeof country === 'string' ? SUBDIVISIONS[country] : undefined
}

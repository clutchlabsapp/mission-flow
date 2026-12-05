// How record values read, in the same way as the server's meta package
// (server/internal/meta/value.go and dates.go). The formula evaluator relies
// on these matching exactly, so a form shows what the server will save.

export type Value = null | boolean | number | string | Value[] | { [key: string]: Value }

// Go's unicode.IsSpace: JavaScript's \s less the byte-order mark.
const space = /[\s]/u
export function isSpace(char: string): boolean {
  return char !== '﻿' && space.test(char)
}

export function trimSpace(text: string): string {
  const chars = [...text]
  let start = 0
  let end = chars.length
  while (start < end && isSpace(chars[start])) start++
  while (end > start && isSpace(chars[end - 1])) end--
  return chars.slice(start, end).join('')
}

export function isBlank(value: unknown): boolean {
  if (value === null || value === undefined) return true
  if (typeof value === 'string') return trimSpace(value) === ''
  if (Array.isArray(value)) return value.length === 0
  return false
}

const decimal = /^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$/
const special = /^[+-]?(inf|infinity|nan)$/i

// parseFloat as Go's strconv.ParseFloat reads text: no surrounding spaces,
// no empty string, and Inf or NaN spelled out.
export function parseNumber(text: string): number | null {
  if (decimal.test(text)) return Number(text)
  if (special.test(text)) {
    if (/nan/i.test(text)) return NaN
    return text.startsWith('-') ? -Infinity : Infinity
  }
  return null
}

export function doubleValue(value: unknown): number | null {
  if (typeof value === 'number') return value
  if (typeof value === 'string') return parseNumber(value)
  return null
}

export function boolValue(value: unknown): boolean | null {
  if (typeof value === 'boolean') return value
  if (typeof value === 'number') return value !== 0
  if (typeof value === 'string') {
    switch (value.toLowerCase()) {
      case 'true': case 'yes': case '1': return true
      case 'false': case 'no': case '0': return false
    }
  }
  return null
}

export function displayString(value: unknown): string {
  if (value === null || value === undefined) return ''
  if (typeof value === 'boolean') return value ? 'true' : 'false'
  if (typeof value === 'number') return formatNumber(value)
  if (typeof value === 'string') return value
  if (Array.isArray(value)) return value.map(displayString).join(';')
  return '[object]'
}

// formatNumber writes a whole number as an integer and anything else in its
// shortest form: plain decimals from 0.0001 up to 2^53, exponent notation
// ("1e-05") outside that.
export function formatNumber(v: number): string {
  if (Math.abs(v) < 9e18 && v === Math.trunc(v)) return BigInt(v).toString()
  const abs = Math.abs(v)
  if (abs >= 1e-4 && abs < 2 ** 53) return String(v)
  if (Number.isNaN(v)) return 'NaN'
  if (!Number.isFinite(v)) return v > 0 ? '+Inf' : '-Inf'
  const [mantissa, exponent] = v.toExponential().split('e')
  const sign = exponent.startsWith('-') ? '-' : '+'
  return `${mantissa}e${sign}${exponent.replace(/^[+-]/, '').padStart(2, '0')}`
}

// roundHalfAway is Go's math.Round: halves go away from zero.
export function roundHalfAway(n: number): number {
  if (!Number.isFinite(n)) return n
  const rounded = Math.sign(n) * Math.round(Math.abs(n))
  return rounded === 0 && (n < 0 || Object.is(n, -0)) ? -0 : rounded
}

// compareText orders text by code point, as Go compares UTF-8 bytes.
export function compareText(a: string, b: string): number {
  const x = [...a]
  const y = [...b]
  for (let i = 0; i < Math.min(x.length, y.length); i++) {
    const d = x[i].codePointAt(0)! - y[i].codePointAt(0)!
    if (d !== 0) return d
  }
  return x.length - y.length
}

const dateShape = /^(\d{4})-(\d{2})-(\d{2})(?:([T ])(\d{1,2}):(\d{2})(?::(\d{2})(?:[.,](\d+))?)?(Z|[+-]\d{2}:\d{2})?)?$/

function daysIn(year: number, month: number): number {
  const leap = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0)
  return [31, leap ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31][month - 1]
}

// utc is Date.UTC without its habit of reading years 0 to 99 as 1900 to 1999.
function utc(year: number, month: number, day: number, hour = 0, minute = 0, second = 0): number {
  const date = new Date(0)
  date.setUTCFullYear(year, month - 1, day)
  date.setUTCHours(hour, minute, second, 0)
  return date.getTime()
}

// parseDate reads the shapes the server accepts: a date; a date and time
// with T, with or without seconds; with a space and seconds; or with a zone.
// It answers milliseconds since 1970 in UTC, or null.
export function parseDate(text: string): number | null {
  const match = dateShape.exec(trimSpace(text))
  if (!match) return null
  const [, y, mo, d, sep, h, mi, s, fraction, zone] = match
  const year = Number(y), month = Number(mo), day = Number(d)
  if (month < 1 || month > 12 || day < 1 || day > daysIn(year, month)) return null
  if (sep === undefined) return utc(year, month, day)
  const hour = Number(h), minute = Number(mi), second = s === undefined ? 0 : Number(s)
  if (hour > 23 || minute > 59 || second > 59) return null
  if (sep === ' ' && (s === undefined || zone !== undefined)) return null
  if (s === undefined && zone !== undefined) return null
  let offset = 0
  if (zone !== undefined && zone !== 'Z') {
    const zh = Number(zone.slice(1, 3)), zm = Number(zone.slice(4, 6))
    if (zh > 24 || zm > 60) return null
    offset = (zone[0] === '-' ? -1 : 1) * (zh * 60 + zm) * 60000
  }
  const millis = fraction === undefined ? 0 : Number(('0.' + fraction).slice(0, 5)) * 1000
  return utc(year, month, day, hour, minute, second) + Math.trunc(millis) - offset
}

const pad = (n: number, width = 2) => String(n).padStart(width, '0')

export function formatDate(millis: number): string {
  const d = new Date(millis)
  return `${pad(d.getUTCFullYear(), 4)}-${pad(d.getUTCMonth() + 1)}-${pad(d.getUTCDate())}`
}

export function formatDateTime(millis: number): string {
  const d = new Date(millis)
  return `${formatDate(millis)}T${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}:${pad(d.getUTCSeconds())}Z`
}

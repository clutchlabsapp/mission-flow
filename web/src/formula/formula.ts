// The formula language in the browser: the same lexer, parser and evaluator
// as the server (server/internal/formula), so a form can show a formula's
// answer, or whether a rule fires, before anything is saved. Both pass the
// cases in server/internal/formula/testdata/cases.json.

import {
  boolValue, compareText, displayString, doubleValue, formatDate, formatDateTime, formatNumber,
  isBlank, isSpace, parseDate, parseNumber, roundHalfAway, trimSpace, type Value,
} from './values.ts'
import { t as say } from '../i18n.ts'

/** A formula that cannot be read or worked out, worded for the person writing it. */
export class FormulaError extends Error {}

const syntaxError = (message: string) => new FormulaError(say('formula.syntaxError') + message)
const typeError = (message: string) => new FormulaError(say('formula.typeError') + message)
const unknownIdentifier = (name: string) => new FormulaError(say('formula.unknownFieldOrVariable', { name }))
const wrongArity = (name: string, expected: string, got: number) =>
  new FormulaError(say('formula.expectsArgumentSGot', { name, expected, got }))

// ---------------------------------------------------------------- lexer

type Token =
  | { kind: 'number'; number: number }
  | { kind: 'string' | 'identifier' | 'operator'; text: string }
  | { kind: '(' | ')' | ',' | 'end' }

const isDigit = (c: string | undefined) => c !== undefined && /\p{N}/u.test(c)
const isLetter = (c: string | undefined) => c !== undefined && /\p{L}/u.test(c)

// tokenize splits a formula into numbers, strings, names, operators and
// punctuation. = and == both mean equals, <> means not equal, and && and ||
// mean AND and OR.
function tokenize(source: string): Token[] {
  const chars = [...source]
  const tokens: Token[] = []
  let pos = 0
  for (;;) {
    while (pos < chars.length && isSpace(chars[pos])) pos++
    if (pos >= chars.length) {
      tokens.push({ kind: 'end' })
      return tokens
    }
    const c = chars[pos]
    if (isDigit(c) || (c === '.' && isDigit(chars[pos + 1]))) {
      const start = pos
      while (pos < chars.length && (isDigit(chars[pos]) || chars[pos] === '.')) pos++
      const literal = chars.slice(start, pos).join('')
      const value = parseNumber(literal)
      if (value === null) throw syntaxError(say('formula.invalidNumber', { literal }))
      tokens.push({ kind: 'number', number: value })
    } else if (c === '"' || c === "'") {
      pos++
      let literal = ''
      while (pos < chars.length && chars[pos] !== c) {
        if (chars[pos] === '\\' && pos + 1 < chars.length) {
          pos++
          literal += chars[pos] === 'n' ? '\n' : chars[pos] === 't' ? '\t' : chars[pos]
        } else {
          literal += chars[pos]
        }
        pos++
      }
      if (pos >= chars.length) throw syntaxError(say('formula.unterminatedString'))
      pos++
      tokens.push({ kind: 'string', text: literal })
    } else if (isLetter(c) || c === '_' || c === '$') {
      const start = pos
      while (pos < chars.length && (isLetter(chars[pos]) || isDigit(chars[pos]) || '_$.'.includes(chars[pos]))) pos++
      tokens.push({ kind: 'identifier', text: chars.slice(start, pos).join('') })
    } else {
      pos++
      const next = (want: string) => {
        if (chars[pos] === want) {
          pos++
          return true
        }
        return false
      }
      const op = (text: string) => tokens.push({ kind: 'operator', text })
      switch (c) {
        case '(': case ')': case ',': tokens.push({ kind: c }); break
        case '=': next('='); op('=='); break
        case '!': op(next('=') ? '!=' : '!'); break
        case '<': op(next('=') ? '<=' : next('>') ? '!=' : '<'); break
        case '>': op(next('=') ? '>=' : '>'); break
        case '&': op(next('&') ? 'AND' : '&'); break
        case '|':
          if (!next('|')) throw syntaxError(say('formula.unexpected', { text: '|' }))
          op('OR')
          break
        case '+': case '-': case '*': case '/': op(c); break
        default: throw syntaxError(say('formula.unexpectedCharacter', { c }))
      }
    }
  }
}

// ---------------------------------------------------------------- parser

/** A parsed formula. */
export type Expr =
  | { kind: 'literal'; value: Value }
  | { kind: 'identifier'; name: string }
  | { kind: 'unary'; op: string; operand: Expr }
  | { kind: 'binary'; op: string; left: Expr; right: Expr }
  | { kind: 'call'; name: string; args: Expr[] }

/** Parse reads a formula. Precedence, loosest first: OR, AND, NOT, comparisons, + - &, * /, unary minus. */
export function parse(source: string): Expr {
  const tokens = tokenize(source)
  let pos = 0
  const peek = () => tokens[pos]
  const advance = () => {
    const t = tokens[pos]
    if (pos < tokens.length - 1) pos++
    return t
  }
  // match consumes an operator, which may also be written as a word: AND,
  // OR, NOT in any case.
  const match = (op: string) => {
    const t = peek()
    if ((t.kind === 'operator' && t.text === op) || (t.kind === 'identifier' && t.text.toUpperCase() === op)) {
      advance()
      return true
    }
    return false
  }
  const leftAssociative = (next: () => Expr, ...ops: string[]) => {
    let left = next()
    for (;;) {
      const matched = ops.find(match)
      if (matched === undefined) return left
      left = { kind: 'binary', op: matched, left, right: next() } as Expr
    }
  }
  const or = (): Expr => leftAssociative(and, 'OR')
  const and = (): Expr => leftAssociative(not, 'AND')
  const not = (): Expr => (match('NOT') || match('!') ? { kind: 'unary', op: 'NOT', operand: not() } : comparison())
  // comparison allows one comparison: a < b < c is an error, not a chain.
  const comparison = (): Expr => {
    const left = additive()
    for (const op of ['==', '!=', '<=', '>=', '<', '>']) {
      if (match(op)) return { kind: 'binary', op, left, right: additive() }
    }
    return left
  }
  const additive = (): Expr => leftAssociative(multiplicative, '+', '-', '&')
  const multiplicative = (): Expr => leftAssociative(unaryMinus, '*', '/')
  const unaryMinus = (): Expr => (match('-') ? { kind: 'unary', op: '-', operand: unaryMinus() } : primary())
  const primary = (): Expr => {
    const t = advance()
    switch (t.kind) {
      case 'number': return { kind: 'literal', value: t.number }
      case 'string': return { kind: 'literal', value: t.text }
      case 'identifier': {
        switch (t.text.toUpperCase()) {
          case 'TRUE': return { kind: 'literal', value: true }
          case 'FALSE': return { kind: 'literal', value: false }
          case 'NULL': return { kind: 'literal', value: null }
        }
        if (peek().kind !== '(') return { kind: 'identifier', name: t.text }
        advance()
        const args: Expr[] = []
        if (peek().kind !== ')') {
          for (;;) {
            args.push(or())
            if (peek().kind !== ',') break
            advance()
          }
        }
        if (peek().kind !== ')') throw syntaxError(say('formula.expectedAfter', { text: t.text }))
        advance()
        return { kind: 'call', name: t.text.toUpperCase(), args }
      }
      case '(': {
        const expr = or()
        if (peek().kind !== ')') throw syntaxError(say('formula.expectedClose'))
        advance()
        return expr
      }
      case 'operator': throw syntaxError(say('formula.unexpectedOperator', { text: t.text }))
      case ',': throw syntaxError(say('formula.unexpected', { text: ',' }))
      case ')': throw syntaxError(say('formula.unexpected', { text: ')' }))
    }
    throw syntaxError(say('formula.unexpectedEndOfExpression'))
  }
  const expr = or()
  if (peek().kind !== 'end') throw syntaxError(say('formula.unexpectedTrailingInput'))
  return expr
}

// ---------------------------------------------------------------- evaluator

/**
 * What a formula can read: the record's fields by API name (and related
 * values by path, such as "group.name"), and $-prefixed variables such as
 * "$User.name". now is the moment TODAY and NOW report, in milliseconds;
 * left out, it is the real time.
 */
export interface Context {
  fields: Record<string, Value>
  variables?: Record<string, Value>
  now?: number
}

// columnOf reads "rows.column" as that column's answer in each row, when
// rows is a list of rows such as a repeating question's answer. A blank
// list has no rows.
function columnOf(name: string, fields: Record<string, Value>): Value[] | undefined {
  const dot = name.indexOf('.')
  if (dot < 0 || name.startsWith('$')) return undefined
  const list = name.slice(0, dot)
  const column = name.slice(dot + 1)
  if (!Object.hasOwn(fields, list)) return undefined
  const value = fields[list] ?? null
  if (value === null) return []
  if (!Array.isArray(value)) return undefined
  return value.map(row => (row !== null && typeof row === 'object' && !Array.isArray(row) ? row[column] ?? null : null))
}

/** evaluate parses and works out a formula. It throws FormulaError. */
export function evaluate(source: string, context: Context): Value {
  return evaluateExpr(parse(source), context)
}

export function evaluateExpr(expr: Expr, context: Context): Value {
  switch (expr.kind) {
    case 'literal':
      return expr.value
    case 'identifier': {
      const values = (expr.name.startsWith('$') ? context.variables : context.fields) ?? {}
      if (!Object.hasOwn(values, expr.name)) {
        const column = columnOf(expr.name, context.fields)
        if (column !== undefined) return column
        throw unknownIdentifier(expr.name)
      }
      return values[expr.name] ?? null
    }
    case 'unary': {
      const value = evaluateExpr(expr.operand, context)
      if (expr.op === 'NOT') return !truthy(value)
      const n = doubleValue(value)
      if (n === null) throw typeError(say('formula.cannotNegate', { displayString: displayString(value) }))
      return -n
    }
    case 'binary': {
      // AND and OR stop as soon as the answer is known.
      if (expr.op === 'AND' || expr.op === 'OR') {
        const left = evaluateExpr(expr.left, context)
        if (truthy(left) === (expr.op === 'OR')) return expr.op === 'OR'
        return truthy(evaluateExpr(expr.right, context))
      }
      const left = evaluateExpr(expr.left, context)
      return finite(applyBinary(expr.op, left, evaluateExpr(expr.right, context)))
    }
    case 'call':
      return finite(callFunction(expr.name, expr.args, context))
  }
}

/** finite refuses an answer too large to be a number. */
function finite(value: Value): Value {
  if (typeof value === 'number' && !Number.isFinite(value)) throw typeError(say('formula.theNumberIsToo'))
  return value
}

/**
 * truthy is how a value reads as a condition: booleans and yes/no words as
 * themselves, numbers as non-zero, and anything else as true unless blank.
 */
export function truthy(value: Value): boolean {
  return boolValue(value) ?? !isBlank(value)
}

function applyBinary(op: string, left: Value, right: Value): Value {
  switch (op) {
    case '&': return displayString(left) + displayString(right)
    case '==': return equals(left, right)
    case '!=': return !equals(left, right)
    case '<': case '<=': case '>': case '>=': {
      // A blank compares as zero against a number, as arithmetic treats it.
      const a = numericForComparison(left)
      const b = numericForComparison(right)
      if (a !== null && b !== null && (doubleValue(left) !== null || doubleValue(right) !== null)) {
        return compare(op, a, b)
      }
      // ISO dates order correctly as text.
      return compare(op, compareText(displayString(left), displayString(right)), 0)
    }
    case '+':
      if (typeof left === 'string' || typeof right === 'string') return displayString(left) + displayString(right)
  }
  const a = number(left)
  const b = number(right)
  switch (op) {
    case '+': return a + b
    case '-': return a - b
    case '*': return a * b
    case '/':
      if (b === 0) throw typeError(say('formula.divisionByZero'))
      return a / b
  }
  throw syntaxError(say('formula.unknownOperator', { op }))
}

function numericForComparison(value: Value): number | null {
  return doubleValue(value) ?? (isBlank(value) ? 0 : null)
}

function compare(op: string, a: number, b: number): boolean {
  switch (op) {
    case '<': return a < b
    case '<=': return a <= b
    case '>': return a > b
  }
  return a >= b
}

function deepEqual(a: Value, b: Value): boolean {
  if (a === b) return true
  if (Array.isArray(a) && Array.isArray(b)) return a.length === b.length && a.every((x, i) => deepEqual(x, b[i]))
  if (a && b && typeof a === 'object' && typeof b === 'object' && !Array.isArray(a) && !Array.isArray(b)) {
    const keys = Object.keys(a)
    return keys.length === Object.keys(b).length && keys.every(k => Object.hasOwn(b, k) && deepEqual(a[k], b[k]))
  }
  return false
}

// equals is loose: two blanks are equal, numbers compare as numbers even
// when one is text, and anything else compares as displayed.
function equals(left: Value, right: Value): boolean {
  if (deepEqual(left, right)) return true
  if (isBlank(left) && isBlank(right)) return true
  const a = doubleValue(left)
  const b = doubleValue(right)
  if (a !== null && b !== null) return a === b
  return displayString(left) === displayString(right)
}

// number is a value for arithmetic; null counts as zero.
function number(value: Value): number {
  if (value === null) return 0
  const n = doubleValue(value)
  if (n === null) throw typeError(say('formula.isNotANumber', { value: displayString(value) }))
  return n
}

// Go maps case one character at a time and leaves a character alone when
// its other case is longer, as ß is; JavaScript would write SS.
function mapCase(text: string, upper: boolean): string {
  let out = ''
  for (const c of text) {
    if (c === 'İ' && !upper) {
      out += 'i'
      continue
    }
    const mapped = upper ? c.toUpperCase() : c.toLowerCase()
    out += [...mapped].length === 1 ? mapped : c
  }
  return out
}

// Go's time.Duration holds about 292 years, and a longer span is cut to it.
const maxSpan = 9223372036854.775

function callFunction(name: string, args: Expr[], context: Context): Value {
  const arg = (i: number): Value => {
    if (i >= args.length) throw wrongArity(name, formatNumber(i + 1), args.length)
    return evaluateExpr(args[i], context)
  }
  const numberArg = (i: number) => number(arg(i))
  const text = (i: number) => displayString(arg(i))
  const arity = (n: number) => {
    if (args.length !== n) throw wrongArity(name, formatNumber(n), args.length)
  }

  switch (name) {
    case 'IF':
      arity(3)
      return truthy(arg(0)) ? arg(1) : arg(2)
    case 'AND': case 'OR': {
      const stopAt = name === 'OR'
      for (let i = 0; i < args.length; i++) {
        if (truthy(arg(i)) === stopAt) return stopAt
      }
      return !stopAt
    }
    case 'NOT': case 'ISBLANK': case 'ISNULL': case 'NOTBLANK': {
      arity(1)
      const value = arg(0)
      if (name === 'NOT') return !truthy(value)
      if (name === 'NOTBLANK') return !isBlank(value)
      return isBlank(value)
    }
    case 'LEN': case 'UPPER': case 'LOWER': case 'TRIM': case 'TEXT': {
      arity(1)
      const s = text(0)
      switch (name) {
        case 'LEN': return [...s].length
        case 'UPPER': return mapCase(s, true)
        case 'LOWER': return mapCase(s, false)
        case 'TRIM': return trimSpace(s)
      }
      return s
    }
    case 'VALUE':
      arity(1)
      return doubleValue(arg(0))
    case 'CONTAINS': case 'STARTSWITH': case 'ENDSWITH': {
      arity(2)
      const haystack = text(0)
      const needle = text(1)
      if (name === 'CONTAINS') return haystack.includes(needle)
      if (name === 'STARTSWITH') return haystack.startsWith(needle)
      return haystack.endsWith(needle)
    }
    case 'INCLUDES': {
      // INCLUDES(multipicklistField, "value")
      arity(2)
      const haystack = arg(0)
      const needle = text(1)
      const values = Array.isArray(haystack) ? haystack : displayString(haystack).split(';')
      return values.some(value => displayString(value) === needle)
    }
    case 'ABS': case 'FLOOR': case 'CEILING': {
      arity(1)
      const n = numberArg(0)
      if (name === 'ABS') return Math.abs(n)
      return name === 'FLOOR' ? Math.floor(n) : Math.ceil(n)
    }
    case 'ROUND': {
      if (args.length !== 1 && args.length !== 2) throw wrongArity(name, '1 or 2', args.length)
      const n = numberArg(0)
      const places = args.length === 2 ? numberArg(1) : 0
      const factor = 10 ** Math.trunc(places)
      return roundHalfAway(n * factor) / factor
    }
    case 'COUNT': {
      arity(1)
      const value = arg(0)
      if (!Array.isArray(value)) return isBlank(value) ? 0 : 1
      return value.filter(item => !isBlank(item)).length
    }
    case 'SUM': case 'AVG': case 'MIN': case 'MAX': {
      if (args.length === 0) throw wrongArity(name, '1+', 0)
      const numbers: number[] = []
      for (let i = 0; i < args.length; i++) {
        const value = arg(i)
        // A list, such as a column of a repeating question, gives each of
        // its answers; blank answers are left out.
        if (Array.isArray(value)) {
          for (const item of value) if (!isBlank(item)) numbers.push(number(item))
        } else {
          numbers.push(number(value))
        }
      }
      if (numbers.length === 0) return name === 'SUM' ? 0 : null
      let result = numbers[0]
      for (const n of numbers.slice(1)) {
        if (name === 'SUM' || name === 'AVG') result += n
        else result = name === 'MIN' ? Math.min(result, n) : Math.max(result, n)
      }
      return name === 'AVG' ? result / numbers.length : result
    }
    case 'TODAY': case 'NOW': {
      arity(0)
      const now = context.now ?? Date.now()
      return name === 'TODAY' ? formatDate(now) : formatDateTime(now)
    }
    case 'YEAR': case 'MONTH': case 'DAY': {
      arity(1)
      const parts = text(0).slice(0, 10).split('-')
      if (parts.length !== 3) return null
      return doubleValue(parts[{ YEAR: 0, MONTH: 1, DAY: 2 }[name]])
    }
    case 'DAYSBETWEEN': {
      arity(2)
      const start = parseDate(text(0))
      const end = parseDate(text(1))
      if (start === null || end === null) return null
      const span = Math.max(-maxSpan, Math.min(maxSpan, end - start))
      return roundHalfAway(span / 3600000 / 24)
    }
    case 'BLANKVALUE': {
      arity(2)
      const value = arg(0)
      return isBlank(value) ? arg(1) : value
    }
  }
  throw new FormulaError(say('formula.unknownFunction', { name }))
}

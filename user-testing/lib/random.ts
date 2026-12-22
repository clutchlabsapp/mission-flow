// Every run is driven by one seed number. The same seed makes the same
// people, choices and mistakes; a new seed makes a different but equally
// realistic organization. Each test prints the seed it used.
import { Faker, base, en, en_US } from '@faker-js/faker'

/** The run's seed: SEED from the environment, else a new one. */
export const RUN_SEED: number = process.env.SEED ? Number(process.env.SEED) : Math.floor(Math.random() * 2 ** 31)

/** A number for a name, so each test gets its own stream from the run seed. */
export function hash(...parts: (string | number)[]): number {
  let h = 2166136261
  for (const c of parts.join('\u0000')) {
    h ^= c.codePointAt(0)!
    h = Math.imul(h, 16777619)
  }
  return h >>> 0
}

export class Rand {
  private state: number
  readonly faker: Faker

  constructor(readonly seed: number) {
    this.state = seed >>> 0
    this.faker = new Faker({ locale: [en_US, en, base] })
    this.faker.seed(seed)
  }

  /** 0 up to, not including, 1 (mulberry32). */
  next(): number {
    let t = (this.state = (this.state + 0x6d2b79f5) >>> 0)
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }

  /** A whole number from min to max, both included. */
  int(min: number, max: number): number {
    return min + Math.floor(this.next() * (max - min + 1))
  }

  chance(p: number): boolean {
    return this.next() < p
  }

  pick<T>(items: readonly T[]): T {
    return items[Math.floor(this.next() * items.length)]
  }

  /** Picks by weight: `{ small: 8, large: 1 }` is small eight times in nine. */
  weighted<T extends string>(weights: Record<T, number>): T {
    const entries = Object.entries(weights) as [T, number][]
    let roll = this.next() * entries.reduce((sum, [, w]) => sum + w, 0)
    for (const [value, w] of entries) {
      roll -= w
      if (roll < 0) return value
    }
    return entries[entries.length - 1][0]
  }

  /** Some of the items, in a new order. */
  some<T>(items: readonly T[], min = 0, max = items.length): T[] {
    const copy = [...items]
    for (let i = copy.length - 1; i > 0; i--) {
      const j = Math.floor(this.next() * (i + 1))
      ;[copy[i], copy[j]] = [copy[j], copy[i]]
    }
    return copy.slice(0, this.int(min, Math.min(max, copy.length)))
  }

  /** Most values small, a few very large: amounts, donations, hours. */
  skewed(min: number, max: number): number {
    return Math.round(min + (max - min) * this.next() ** 3)
  }

  /** A child stream, so adding draws in one place does not move another. */
  child(name: string): Rand {
    return new Rand(hash(this.seed, name))
  }
}

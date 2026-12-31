// The three models, by their folder's name, and how a feature's words lead
// to their people and objects.
import { PASSWORD as ARTS, artsCenter } from '../models/arts-center/spec.ts'
import { PASSWORD as FOOD, foodBank } from '../models/food-bank/spec.ts'
import { PASSWORD as MENTORING, youthMentoring } from '../models/youth-mentoring/spec.ts'
import { ADMIN } from './server.ts'
import type { ModelSpec } from './spec.ts'

/** Objects MissionFlow comes with, and the test plugin's. */
const STANDARD = [
  { apiName: 'person', label: 'Person', plural: 'People' },
  { apiName: 'group', label: 'Group', plural: 'Groups' },
  { apiName: 'relationship', label: 'Relationship', plural: 'Relationships' },
  { apiName: 'initiative', label: 'Initiative', plural: 'Initiatives' },
  { apiName: 'transaction', label: 'Transaction', plural: 'Transactions' },
  { apiName: 'interaction', label: 'Interaction', plural: 'Interactions' },
  { apiName: 'task', label: 'Task', plural: 'Tasks' },
  { apiName: 'grants__funder', label: 'Funder', plural: 'Funders' },
  { apiName: 'grants__grant', label: 'Grant', plural: 'Grants' },
]

export class Model {
  /** Objects a scenario makes for itself. */
  private readonly made: typeof STANDARD = []

  constructor(readonly folder: string, readonly spec: ModelSpec, readonly password: string) {}

  /** An object by its label, such as "Food Donation". */
  object(label: string) {
    const found = [...this.spec.objects, ...STANDARD, ...this.made].find((o) => o.label === label)
    if (!found) throw new Error(`${this.spec.name} has no object called "${label}"`)
    return found
  }

  /** From here on, object() finds this one too. */
  add(object: (typeof STANDARD)[number]) {
    this.made.push(object)
  }

  /** The sign-in of someone a feature names by role ("the front desk"), by
   *  name ("Sam Okafor") or as "the admin". */
  staff(who: string): { name: string; email: string; password: string } {
    const said = who.replace(/^the /, '').toLowerCase()
    if (said === 'admin') return ADMIN
    const user = this.spec.users.find((u) => [u.role, u.name].some((one) => one.toLowerCase() === said))
    if (!user) throw new Error(`${this.spec.name} has nobody called "${who}"`)
    return { ...user, password: this.password }
  }

  form(name: string) {
    const found = this.spec.forms.find((f) => f.name === name)
    if (!found) throw new Error(`${this.spec.name} has no form called "${name}"`)
    return found
  }
}

export const MODELS: Record<string, Model> = {
  'arts-center': new Model('arts-center', artsCenter, ARTS),
  'food-bank': new Model('food-bank', foodBank, FOOD),
  'youth-mentoring': new Model('youth-mentoring', youthMentoring, MENTORING),
}

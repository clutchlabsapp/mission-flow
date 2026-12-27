import type { FieldType } from '../../types'
import { typeLabel } from '../../fieldTypes'
import { t } from '../../i18n'
import type { Problem } from './PluginProblems.vue'

/** What a plugin says about itself, and those things in words. */

export interface Manifest {
  id: string
  name: string
  version: string
  description?: string
  author?: string
  homepage?: string
  permissions?: string[]
  logic?: Logic
  screens?: Screen[]
  endpoints?: { id: string; title: string; access?: 'token' | 'public'; write?: boolean }[]
  pages?: { id: string; title: string; address: string }[]
  connections?: { id: string; label: string; hosts: string[]; webhooks?: boolean }[]
  payments?: { connection: string; currencies: string[] }
  signIn?: { connection: string; label: string }
}

export interface Screen { id: string; title: string; audience?: 'admins' | 'everyone'; fetch?: boolean }

export interface Logic {
  entry: string
  beforeSave?: string[]
  events?: string[]
  schedules?: { name: string; every: 'minute' | 'hour' | 'day' }[]
}

/** The permission to delete records, in objects an administrator selects. */
export const DELETE_PERMISSION = 'records.delete'

/** In logic.beforeSave or logic.events: every object the plugin may change
 *  or read, including what an administrator gives it. */
export const ANY_OBJECT = '*'

export interface DeletableObject { apiName: string; label: string; selected: boolean }

/** What a plugin may do in an object that isn't its own. asked is what its
 *  manifest asks for, which it has whatever is set here. */
export interface ObjectAccess {
  apiName: string
  label: string
  read: boolean
  write: boolean
  delete: boolean
  asked: { read: boolean; write: boolean }
}

export interface PlannedObject { apiName: string; label: string; fieldCount: number; restored: boolean }

export interface Preview {
  repository: string
  tag: string
  commit: string
  manifest: Manifest
  objects: PlannedObject[]
  reinstall: boolean
  /** A newer release than the one installed, `from`. */
  update: boolean
  from?: string
  changes: Change[]
  problems: Problem[]
  sources?: Record<string, string>
  /** The objects to select from when it newly asks to delete records. */
  deletable: DeletableObject[] | null
  /** What it needs that the desktop app can't do, when this is one. */
  noDesktop?: ('signIn' | 'webhooks')[]
  limits: { publicAddressesOnly: boolean; downloadMB: number; webResponseMB: number }
}

/// What a permission lets the plugin do, in words, with the limits it
/// runs under.
export function describe(permission: string, limits?: Preview['limits']): string {
  const [action, target] = permission.split(':')
  switch (action) {
    case 'records.read': return t('plugins.readRecords', { target })
    case 'records.write': return t('plugins.readCreateAndChange', { target })
    case DELETE_PERMISSION: return t('pluginDelete.deleteRecordsIn')
    case 'files.read': return t('plugins.filesRead')
    case 'files.write': return t('plugins.filesWrite')
    case 'email.send': return t('plugins.sendEmailFromYour')
    case 'site.scripts': return t('plugins.runScriptsOnPages')
    case 'http':
      return limits
        ? t('plugins.reachOnTheWeb', { target, webResponseMB: limits.webResponseMB })
        : t('plugins.reachOnTheWeb2', { target })
  }
  return permission
}

const RUNS = { minute: 'plugins.runsEveryMinute', hour: 'plugins.runsEveryHour', day: 'plugins.runsEveryDay' }

/// When the plugin's code runs, in words.
export function moments(m: Manifest): string[] {
  const logic = m.logic
  return [
    ...(logic?.beforeSave ?? []).map((o) => o === ANY_OBJECT ? t('plugins.checksEveryObject') : t('plugins.checksRecordsBeforeEach', { o })),
    ...(logic?.events ?? []).map((o) => o === ANY_OBJECT ? t('plugins.isToldOfEveryObject') : t('plugins.isToldWhenRecords', { o })),
    ...(logic?.schedules ?? []).map((s) => t(RUNS[s.every], { name: s.name })),
    ...(m.screens ?? []).map((s) => s.fetch ? t('plugins.addsScreenThatFetches', { title: s.title, audience: audience(s) }) : t('plugins.addsScreen', { title: s.title, audience: audience(s) })),
    ...(m.endpoints ?? []).map((e) => t('plugins.canAnswerCallsFrom', { title: e.title, e: callers(e) })),
    ...(m.pages ?? []).map((p) => t('plugins.showsAPublicPage', { title: p.title, address: p.address })),
    ...(m.connections ?? []).map((c) => t('plugins.connectsToAtWith', { label: c.label, hosts: c.hosts.join(', ') })),
    ...(m.connections ?? []).filter((c) => c.webhooks).map((c) => t('plugins.takesCalls', { label: c.label })),
    ...(m.signIn ? [t('plugins.signsPeopleIn', { label: m.signIn.label })] : []),
    ...(m.payments ? [t('plugins.takesPaymentsOnForms', { currencies: m.payments.currencies.join(', ') })] : []),
  ]
}

const callers = (e: { access?: string; write?: boolean }) =>
  e.access === 'public' ? t('plugins.anyoneWithoutAToken')
    : e.write ? t('plugins.withTokenChange') : t('plugins.withTokenRead')

const audience = (s: Screen) => (s.audience === 'everyone' ? t('plugins.everyoneSignedIn') : t('plugins.administratorsOnly'))

/** One thing an update does. */
export interface Change {
  kind: string
  objectLabel?: string
  label?: string
  from?: FieldType
  to?: FieldType
  records?: number
}

/** A newer release of an installed plugin, as last checked. */
export interface Update {
  pluginId: string
  repository: string
  from: string
  checkedAt: string
  tag?: string
  commit?: string
  problem?: string
  changes: Change[]
  problems: Problem[]
}

export function changeText(c: Change, limits?: Preview['limits']): string {
  const args = { object: c.objectLabel ?? '', label: c.label ?? '' }
  switch (c.kind) {
    case 'objectRemoved': return t('pluginUpdate.change.objectRemoved', { ...args, count: c.records ?? 0 })
    case 'typeChanged': return t('pluginUpdate.change.typeChanged', { ...args, from: typeLabel(c.from!), to: typeLabel(c.to!) })
    case 'permission': return t('pluginUpdate.change.permission', { what: describe(c.label!, limits) })
  }
  return t(`pluginUpdate.change.${c.kind}`, args)
}

/** Changes that rewrite or delete what records hold. */
export const rewrites = (changes: Change[]) => changes.some((c) => ['objectRemoved', 'fieldRemoved', 'typeChanged'].includes(c.kind))

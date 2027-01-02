import { t } from './i18n'

/** A single sign-on provider to offer on the sign-in page. */
export interface SsoChoice { slug: string; name: string }

/** The reasons the server sends people back with. */
const REASONS = ['expired', 'off', 'refused', 'provider', 'email', 'noRule', 'inactive', 'taken', 'twoStep'] as const

/** The message for why a single sign-on didn't go through, or '' for none. */
export function ssoError(reason: unknown): string {
  if (typeof reason !== 'string' || !reason) return ''
  const known = (REASONS as readonly string[]).includes(reason) ? reason : 'provider'
  return t(`ssoError.${known}`)
}

/** Where a button sends someone, to come back to next. */
export function ssoAddress(slug: string, next: string): string {
  return `/api/auth/sso/${encodeURIComponent(slug)}/start?${new URLSearchParams({ next })}`
}

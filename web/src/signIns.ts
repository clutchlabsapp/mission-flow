import { t } from './i18n'

/** An outside account to sign in with, such as Google, that a plugin adds. */
export interface SignInChoice { plugin: string; label: string }

const REASONS = ['emailTaken', 'expired', 'inactive', 'noEmail', 'notConnected', 'off', 'organization', 'provider', 'refused', 'taken',
  'tooMany', 'twoStep']

/** Why signing in with an outside account didn't work. The server puts a
 *  word for the reason in the address; anything else is not shown. */
export function signInError(reason: unknown, label = ''): string {
  if (!reason) return ''
  const known = REASONS.includes(reason as string) ? (reason as string) : 'provider'
  return t(`signInError.${known}`, { label: label || t('signInError.theProvider') })
}

/** Where signing in with an outside account starts. */
export const signInAddress = (plugin: string, next: string) =>
  `/api/sign-in/${encodeURIComponent(plugin)}/start?${new URLSearchParams({ next })}`

/** One entry of the audit log, as the server sends it. */
export interface AuditEntry {
  id: number
  at: string
  action: string
  actorId: string | null
  actorEmail: string | null
  actorName: string | null
  targetType: string | null
  targetId: string | null
  detail: Record<string, unknown>
  ip: string | null
}

const LABELS: Record<string, string> = {
  'auth.signIn': 'Signed in',
  'auth.signInFailed': 'Sign-in failed',
  'auth.signOut': 'Signed out',
  'auth.mfaFailed': 'Two-step code wrong',
  'auth.mfaEnabled': 'Two-step sign-in on',
  'auth.mfaDisabled': 'Two-step sign-in off',
  'auth.recoveryCodeUsed': 'Recovery code used',
  'auth.recoveryCodesRenewed': 'Recovery codes renewed',
  'user.mfaReset': 'Two-step sign-in reset',
  'object.created': 'Object created',
  'object.updated': 'Object changed',
  'object.deleted': 'Object deleted',
  'layout.saved': 'Layout saved',
  'user.created': 'User created',
  'user.updated': 'User changed',
  'profile.created': 'Profile created',
  'profile.updated': 'Profile changed',
  'profile.deleted': 'Profile deleted',
  'group.created': 'Group created',
  'group.updated': 'Group changed',
  'group.deleted': 'Group deleted',
  'connection.saved': 'Connection keys saved',
  'payment.refunded': 'Payment refunded',
  'connection.deleted': 'Connection keys removed',
  'job.updated': 'Scheduled job changed',
  'job.run': 'Scheduled job run',
  'timeZone.changed': 'Time zone changed',
  'token.created': 'API token issued',
  'token.updated': 'API token changed',
  'token.revoked': 'API token revoked',
  'emailAccount.created': 'Email account added',
  'emailAccount.updated': 'Email account changed',
  'emailAccount.deleted': 'Email account deleted',
  'emailAccount.signedIn': 'Email account signed in',
  'plugin.installed': 'Plugin installed',
  'plugin.removed': 'Plugin removed',
  'plugin.erased': 'Plugin deleted',
  'plugin.turned_on': 'Plugin turned on',
  'plugin.turned_off': 'Plugin turned off',
  'plugin.screen_access': 'Plugin screen access changed',
  'plugin.endpoint_on': 'Plugin endpoint turned on',
  'plugin.endpoint_off': 'Plugin endpoint turned off',
  'view.exported': 'Exported CSV',
  'homePage.created': 'Home page created',
  'homePage.updated': 'Home page changed',
  'homePage.deleted': 'Home page deleted',
  'sidebar.created': 'Sidebar created',
  'sidebar.updated': 'Sidebar changed',
  'sidebar.deleted': 'Sidebar deleted',
  'form.created': 'Form created',
  'form.updated': 'Form changed',
  'form.deleted': 'Form deleted',
  'form.entryDeleted': 'Form entry deleted',
  'help.created': 'Help page created',
  'help.updated': 'Help page changed',
  'help.moved': 'Help page moved',
  'help.reset': 'Help page reset',
  'help.deleted': 'Help page deleted',
  'help.imageUploaded': 'Help picture uploaded',
}

/** An action in words: "Object changed" for object.updated. */
export function actionLabel(action: string): string {
  return LABELS[action] ?? action
}

/** What happened, in words: "Object changed". */
export function auditLabel(entry: AuditEntry): string {
  return actionLabel(entry.action)
}

/** What it happened to, when the entry names it: an object's label, a
 *  user's email, a page's name. */
export function auditSubject(entry: AuditEntry): string {
  for (const key of ['label', 'name', 'email', 'object']) {
    const value = entry.detail[key]
    if (typeof value === 'string' && value) return value
  }
  return ''
}

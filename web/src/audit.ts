import { t } from './i18n.ts'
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
  get 'auth.signIn'() { return t('audit.signedIn') },
  get 'auth.signInFailed'() { return t('audit.signInFailed') },
  get 'auth.signOut'() { return t('audit.signedOut') },
  get 'auth.mfaFailed'() { return t('audit.twoStepCodeWrong') },
  get 'auth.mfaEnabled'() { return t('audit.twoStepSignIn') },
  get 'auth.mfaDisabled'() { return t('audit.twoStepSignInOff') },
  get 'auth.recoveryCodeUsed'() { return t('audit.recoveryCodeUsed') },
  get 'auth.recoveryCodesRenewed'() { return t('audit.recoveryCodesRenewed') },
  get 'auth.passwordResetRequested'() { return t('audit.passwordResetRequested') },
  get 'auth.passwordResetRefused'() { return t('audit.passwordResetRefused') },
  get 'auth.passwordReset'() { return t('audit.passwordReset') },
  get 'auth.passwordChanged'() { return t('audit.passwordChanged') },
  get 'user.passwordReset'() { return t('audit.passwordReplaced') },
  get 'user.mfaReset'() { return t('audit.twoStepSignInReset') },
  get 'object.created'() { return t('audit.objectCreated') },
  get 'object.updated'() { return t('audit.objectChanged') },
  get 'object.deleted'() { return t('audit.objectDeleted') },
  get 'layout.saved'() { return t('audit.layoutSaved') },
  get 'user.created'() { return t('audit.userCreated') },
  get 'user.updated'() { return t('audit.userChanged') },
  get 'profile.created'() { return t('audit.profileCreated') },
  get 'profile.updated'() { return t('audit.profileChanged') },
  get 'profile.deleted'() { return t('audit.profileDeleted') },
  get 'group.created'() { return t('audit.groupCreated') },
  get 'group.updated'() { return t('audit.groupChanged') },
  get 'group.deleted'() { return t('audit.groupDeleted') },
  get 'connection.saved'() { return t('audit.connectionKeysSaved') },
  get 'payment.refunded'() { return t('audit.paymentRefunded') },
  get 'connection.deleted'() { return t('audit.connectionKeysRemoved') },
  get 'connection.addressReplaced'() { return t('audit.webhookAddressReplaced') },
  get 'signIn.connected'() { return t('audit.signInConnected') },
  get 'signIn.disconnected'() { return t('audit.signInDisconnected') },
  get 'signIn.settings'() { return t('audit.signInSettingsChanged') },
  get 'fileLimit.changed'() { return t('audit.fileLimitChanged') },
  get 'fileStore.changed'() { return t('audit.fileStoreChanged') },
  get 'job.updated'() { return t('audit.scheduledJobChanged') },
  get 'job.run'() { return t('audit.scheduledJobRun') },
  get 'timeZone.changed'() { return t('audit.timeZoneChanged') },
  get 'siteAddress.changed'() { return t('audit.siteAddressChanged') },
  get 'token.created'() { return t('audit.apiTokenIssued') },
  get 'token.updated'() { return t('audit.apiTokenChanged') },
  get 'token.revoked'() { return t('audit.apiTokenRevoked') },
  get 'emailAccount.created'() { return t('audit.emailAccountAdded') },
  get 'emailAccount.updated'() { return t('audit.emailAccountChanged') },
  get 'emailAccount.deleted'() { return t('audit.emailAccountDeleted') },
  get 'emailAccount.signedIn'() { return t('audit.emailAccountSignedIn') },
  get 'emailAccount.passwordSender'() { return t('audit.passwordSenderChosen') },
  get 'emailAddress.created'() { return t('audit.fromAddressAdded') },
  get 'emailAddress.updated'() { return t('audit.fromAddressChanged') },
  get 'emailAddress.deleted'() { return t('audit.fromAddressDeleted') },
  get 'plugin.installed'() { return t('audit.pluginInstalled') },
  get 'plugin.updated'() { return t('audit.pluginUpdated') },
  get 'plugin.removed'() { return t('audit.pluginRemoved') },
  get 'plugin.erased'() { return t('audit.pluginDeleted') },
  get 'plugin.turned_on'() { return t('audit.pluginTurnedOn') },
  get 'plugin.turned_off'() { return t('audit.pluginTurnedOff') },
  get 'plugin.screen_access'() { return t('audit.pluginScreenAccessChanged') },
  get 'plugin.deletable'() { return t('audit.pluginDeletingChanged') },
  get 'plugin.access'() { return t('audit.pluginAccessChanged') },
  get 'plugin.endpoint_on'() { return t('audit.pluginEndpointTurnedOn') },
  get 'plugin.endpoint_off'() { return t('audit.pluginEndpointTurnedOff') },
  get 'plugin.page_on'() { return t('audit.pluginPageTurnedOn') },
  get 'plugin.page_off'() { return t('audit.pluginPageTurnedOff') },
  get 'plugin.front_page'() { return t('audit.frontPageChanged') },
  get 'view.exported'() { return t('audit.exportedCsv') },
  get 'homePage.created'() { return t('audit.homePageCreated') },
  get 'homePage.updated'() { return t('audit.homePageChanged') },
  get 'homePage.deleted'() { return t('audit.homePageDeleted') },
  get 'sidebar.created'() { return t('audit.sidebarCreated') },
  get 'sidebar.updated'() { return t('audit.sidebarChanged') },
  get 'sidebar.deleted'() { return t('audit.sidebarDeleted') },
  get 'data.imported'() { return t('audit.dataImported') },
  get 'record.restored'() { return t('audit.recordRestored') },
  get 'record.purged'() { return t('audit.recordDeletedForGood') },
  get 'file.attached'() { return t('audit.fileAttached') },
  get 'file.detached'() { return t('audit.fileDetached') },
  get 'form.created'() { return t('audit.formCreated') },
  get 'form.updated'() { return t('audit.formChanged') },
  get 'form.deleted'() { return t('audit.formDeleted') },
  get 'form.entryDeleted'() { return t('audit.formEntryDeleted') },
  get 'help.created'() { return t('audit.helpPageCreated') },
  get 'help.updated'() { return t('audit.helpPageChanged') },
  get 'help.moved'() { return t('audit.helpPageMoved') },
  get 'help.reset'() { return t('audit.helpPageReset') },
  get 'help.deleted'() { return t('audit.helpPageDeleted') },
  get 'help.imageUploaded'() { return t('audit.helpPictureUploaded') },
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

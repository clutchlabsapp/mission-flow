import { base } from './base.ts'

/** Where the documentation lives in the app, for "learn more" links in help text. */
const DOCS = `${base}help`

export const docs = {
  fields: `${DOCS}/admin/fields`,
  relationships: `${DOCS}/admin/relationships`,
  formulas: `${DOCS}/admin/formulas`,
  validationRules: `${DOCS}/admin/validation-rules`,
  layouts: `${DOCS}/admin/layouts`,
  permissions: `${DOCS}/admin/permissions`,
  views: `${DOCS}/admin/views`,
  schemaChanges: `${DOCS}/admin/changing-a-live-schema`,
  starterSchema: `${DOCS}/admin/starter-schema`,
  userGuide: `${DOCS}/guide`,
  money: `${DOCS}/guide/money`,
  events: `${DOCS}/integrations/events`,
  apiTokens: `${DOCS}/integrations/api-tokens`,
  fieldHistory: `${DOCS}/admin/field-history`,
  auditLog: `${DOCS}/admin/audit-log`,
  email: `${DOCS}/admin/email`,
  plugins: `${DOCS}/admin/plugins`,
  payments: `${DOCS}/admin/payments`,
}

/** The documentation as published in the repository, which older help text links to. */
const PUBLISHED = 'https://github.com/clutchlabsapp/mission-flow/blob/main/docs/'

/**
 * A link to a published documentation page goes to the same page in the
 * app: admin/fields.md#x is /help/admin/fields#x, and a folder's README is
 * the folder.
 */
export function inApp(href: string): string {
  if (!href.startsWith(PUBLISHED)) return href
  const [path, hash] = href.slice(PUBLISHED.length).split('#')
  if (!path.endsWith('.md')) return href
  const slug = path.slice(0, -3).replace(/(^|\/)README$/, '') || 'index'
  return `${DOCS}/${slug}${hash ? `#${hash}` : ''}`
}

const ESCAPES: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
}

/**
 * Renders help text as safe HTML. Everything is escaped first, so admin-authored
 * text can never inject markup; a small markdown subset is then re-introduced:
 * [label](https://…) and [label](/help/…) links, `code`, and **bold**. Links
 * open in a new tab, so a half-filled screen is not lost.
 */
export function renderHelp(text: string): string {
  const escaped = (text ?? '').replace(/[&<>"']/g, (c) => ESCAPES[c])
  return escaped
    .replace(
      /\[([^\]]+)\]\(((?:https?:\/\/|\/help\/)[^\s)]+)\)/g,
      (_match, label, href) => `<a href="${inApp(href)}" target="_blank" rel="noopener noreferrer">${label}</a>`,
    )
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
}

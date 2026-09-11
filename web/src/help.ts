/** Where the written documentation lives, for "learn more" links in help text. */
const DOCS = 'https://github.com/clutchlabsapp/mission-flow/blob/main/docs'

export const docs = {
  fields: `${DOCS}/admin/fields.md`,
  relationships: `${DOCS}/admin/relationships.md`,
  formulas: `${DOCS}/admin/formulas.md`,
  validationRules: `${DOCS}/admin/validation-rules.md`,
  layouts: `${DOCS}/admin/layouts.md`,
  permissions: `${DOCS}/admin/permissions.md`,
  reports: `${DOCS}/admin/reports.md`,
  schemaChanges: `${DOCS}/admin/changing-a-live-schema.md`,
  starterSchema: `${DOCS}/admin/starter-schema.md`,
  userGuide: `${DOCS}/guide/README.md`,
  money: `${DOCS}/guide/money.md`,
  events: `${DOCS}/integrations/events.md`,
  apiTokens: `${DOCS}/integrations/api-tokens.md`,
  fieldHistory: `${DOCS}/admin/field-history.md`,
  auditLog: `${DOCS}/admin/audit-log.md`,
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
 * [label](https://…) links, `code`, and **bold**.
 */
export function renderHelp(text: string): string {
  const escaped = (text ?? '').replace(/[&<>"']/g, (c) => ESCAPES[c])
  return escaped
    .replace(
      /\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g,
      (_match, label, href) => `<a href="${href}" target="_blank" rel="noopener noreferrer">${label}</a>`,
    )
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
}

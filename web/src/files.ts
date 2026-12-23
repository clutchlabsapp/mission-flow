import { t } from './i18n.ts'
/** How files are described wherever they are listed or shown. */

/** Sizes people read: one decimal, and never "0.4 KB" for 400 bytes. */
export function fileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return t('common.kilobytes', { bytes: Math.round(bytes / 1024) })
  if (bytes < 1024 * 1024 * 1024) return t('common.megabytes', { toFixed: (bytes / 1024 / 1024).toFixed(1) })
  return t('files.gb', { toFixed: (bytes / 1024 / 1024 / 1024).toFixed(1) })
}

/// The tail of a media type is enough to tell a spreadsheet from a PDF.
export function fileKind(contentType: string): string {
  const map: Record<string, string> = {
    'application/pdf': 'PDF',
    'application/zip': 'ZIP',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document': t('files.word'),
    'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet': t('files.excel'),
    'application/vnd.openxmlformats-officedocument.presentationml.presentation': 'PowerPoint',
    'application/octet-stream': t('common.file'),
  }
  if (map[contentType]) return map[contentType]
  const [type, subtype] = contentType.split('/')
  if (type === 'image') return subtype.replace('svg+xml', 'SVG').toUpperCase()
  if (type === 'text') return t('fieldType.text')
  return subtype?.toUpperCase() ?? t('common.file')
}

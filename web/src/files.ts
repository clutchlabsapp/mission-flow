/** How files are described wherever they are listed or shown. */

/** Sizes people read: one decimal, and never "0.4 KB" for 400 bytes. */
export function fileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(1)} MB`
  return `${(bytes / 1024 / 1024 / 1024).toFixed(1)} GB`
}

/// The tail of a media type is enough to tell a spreadsheet from a PDF.
export function fileKind(contentType: string): string {
  const map: Record<string, string> = {
    'application/pdf': 'PDF',
    'application/zip': 'ZIP',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document': 'Word',
    'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet': 'Excel',
    'application/vnd.openxmlformats-officedocument.presentationml.presentation': 'PowerPoint',
    'application/octet-stream': 'File',
  }
  if (map[contentType]) return map[contentType]
  const [type, subtype] = contentType.split('/')
  if (type === 'image') return subtype.replace('svg+xml', 'SVG').toUpperCase()
  if (type === 'text') return 'Text'
  return subtype?.toUpperCase() ?? 'File'
}

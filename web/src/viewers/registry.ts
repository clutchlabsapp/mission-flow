import { defineAsyncComponent, type Component } from 'vue'
import ImageViewer from './ImageViewer.vue'

/**
 * What the file viewer can show in place, and how.
 *
 * Every viewer is a component handed the same two props — the file's metadata
 * and an authenticated URL for its bytes — so adding a format is adding a row
 * to `viewers` below and nothing else. A format with no row here is not a
 * failure: the lightbox offers the file for download instead, which is what
 * happens today for anything that is not an image.
 *
 * Registering something heavy (a PDF or Word renderer is hundreds of
 * kilobytes) should use `defineAsyncComponent(() => import('./PdfViewer.vue'))`
 * rather than a plain import, so the library is fetched the first time someone
 * opens that kind of file and never by someone who only reads records.
 */
export interface ViewerProps {
  /** The attachment being shown, for its filename, type and size. */
  file: ViewableFile
  /** Where the bytes are. Same origin, so a fetch here carries the session. */
  src: string
}

/** The part of an attachment a viewer is allowed to care about. */
export interface ViewableFile {
  filename: string
  contentType: string
  size: number
}

interface Registration {
  matches: (contentType: string) => boolean
  component: Component
  /**
   * `contain` centres the content and lets it fill the frame; `document`
   * scrolls it like a page, which is what a PDF or a spreadsheet will want.
   */
  fit: 'contain' | 'document'
}

const WORD = 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
const EXCEL = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
const POWERPOINT = 'application/vnd.openxmlformats-officedocument.presentationml.presentation'

const viewers: Registration[] = [
  // An <img> never executes what it loads, so an uploaded SVG is as safe here
  // as a photograph. Anything that would *run* in the page — HTML, say — has
  // no business being in this list.
  { matches: (type) => type.startsWith('image/'), component: ImageViewer, fit: 'contain' },
  {
    matches: (type) => type === 'application/pdf',
    component: defineAsyncComponent(() => import('./PdfViewer.vue')),
    fit: 'document',
  },
  {
    matches: (type) => type === WORD,
    component: defineAsyncComponent(() => import('./DocxViewer.vue')),
    fit: 'document',
  },
  {
    matches: (type) => type === EXCEL,
    component: defineAsyncComponent(() => import('./XlsxViewer.vue')),
    fit: 'document',
  },
  {
    matches: (type) => type === POWERPOINT,
    component: defineAsyncComponent(() => import('./PptxViewer.vue')),
    fit: 'document',
  },
]

export function viewerFor(contentType: string): Registration | undefined {
  return viewers.find((viewer) => viewer.matches(contentType))
}

/** Whether opening this file in the app shows anything better than a download. */
export function canView(contentType: string): boolean {
  return viewerFor(contentType) !== undefined
}

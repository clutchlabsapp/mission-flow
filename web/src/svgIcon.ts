/** The width and height of the PNG made for browsers that can't show an SVG
 *  tab icon. The server uses the same size for other images. */
const SIZE = 192

/** Draws an SVG as a square PNG, fitted without stretching or cropping. The
 *  browser does it because it draws every SVG the way the logo itself looks. */
export async function svgToPng(file: Blob): Promise<Blob> {
  const failed = new Error("This SVG couldn't be read. Check that it opens in a browser, or upload a PNG.")
  const doc = new DOMParser().parseFromString(await file.text(), 'image/svg+xml')
  const root = doc.documentElement
  if (root.localName !== 'svg' || doc.querySelector('parsererror')) throw failed
  // Without a viewBox a resized SVG is cropped rather than scaled.
  if (!root.hasAttribute('viewBox')) {
    const width = parseFloat(root.getAttribute('width') ?? '')
    const height = parseFloat(root.getAttribute('height') ?? '')
    if (width > 0 && height > 0) root.setAttribute('viewBox', `0 0 ${width} ${height}`)
  }
  root.setAttribute('width', String(SIZE))
  root.setAttribute('height', String(SIZE))
  root.setAttribute('preserveAspectRatio', 'xMidYMid meet')

  const url = URL.createObjectURL(new Blob([new XMLSerializer().serializeToString(doc)], { type: 'image/svg+xml' }))
  try {
    const image = new Image()
    await new Promise<void>((resolve, reject) => {
      image.onload = () => resolve()
      image.onerror = () => reject(failed)
      image.src = url
    })
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = SIZE
    canvas.getContext('2d')!.drawImage(image, 0, 0, SIZE, SIZE)
    return await new Promise<Blob>((resolve, reject) =>
      canvas.toBlob((png) => (png ? resolve(png) : reject(failed)), 'image/png'))
  } finally {
    URL.revokeObjectURL(url)
  }
}

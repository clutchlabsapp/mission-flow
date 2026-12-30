/** Saves a blob as a file on the person's computer. */
export function saveBlob(name: string, blob: Blob) {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = name
  link.click()
  // Some browsers start the download after click returns.
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}

/** Rows of cells as a spreadsheet file. The mark at the front has Excel read
 *  it as UTF-8. */
export function toCsv(rows: string[][]): string {
  return '\ufeff' + rows.map((row) => row.map((cell) => `"${cell.replace(/"/g, '""')}"`).join(',')).join('\r\n')
}

/** A record's value as a cell to open in a spreadsheet. Text starting with one
 *  of these runs as a formula there, and anyone can type one into a public
 *  form, so a ' in front keeps it text. Numbers and phone numbers can't do
 *  harm, and stay as they are. */
export function forSpreadsheet(value: unknown): string {
  const text = String(value ?? '')
  return /^[=+\-@\t\r]/.test(text) && !/^[+-]?[\d\s().-]*$/.test(text) ? `'${text}` : text
}

/** Reads one back. Programs that write commas as semicolons or tabs are
 *  understood too, by the first line. */
export function fromCsv(text: string): string[][] {
  const body = text.replace(/^\ufeff/, '')
  const first = body.split(/\r?\n/, 1)[0]
  const comma = [',', ';', '\t'].sort((a, b) => first.split(b).length - first.split(a).length)[0]
  const rows: string[][] = []
  let row: string[] = []
  let cell = ''
  let quoted = false
  const endRow = () => {
    row.push(cell)
    if (row.some((one) => one !== '')) rows.push(row)
    row = []
    cell = ''
  }
  for (let i = 0; i < body.length; i++) {
    const c = body[i]
    if (quoted) {
      if (c !== '"') cell += c
      else if (body[i + 1] === '"') { cell += '"'; i++ }
      else quoted = false
    } else if (c === '"' && cell === '') quoted = true
    else if (c === comma) { row.push(cell); cell = '' }
    else if (c === '\n') endRow()
    else if (c !== '\r') cell += c
  }
  endRow()
  return rows
}

/** Saves text as a file on the person's computer. */
export function saveText(name: string, content: string, type = 'text/csv') {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([content], { type }))
  link.download = name
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}

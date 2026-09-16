import Foundation

/// Reading a CSV the way spreadsheets actually write them.
///
/// Excel and Google Sheets both quote any field containing a comma, a quote or
/// a newline, and double a quote to escape it. A split on commas gets an
/// address column wrong on the first row that has one, so this walks the text
/// instead. Separators other than a comma are handled because a European Excel
/// writes semicolons.
enum DelimitedFile {
    /// Rows of fields, in file order. Blank lines are dropped: they carry no
    /// values and every one of them would otherwise be an error row.
    static func rows(from text: String, separator: Character = ",") -> [[String]] {
        var rows: [[String]] = []
        var row: [String] = []
        var field = ""
        var quoted = false
        var iterator = text.startIndex

        func endField() {
            row.append(field)
            field = ""
        }
        func endRow() {
            endField()
            if !(row.count == 1 && row[0].trimmingCharacters(in: .whitespaces).isEmpty) {
                rows.append(row)
            }
            row = []
        }

        while iterator < text.endIndex {
            let character = text[iterator]
            if quoted {
                if character == "\"" {
                    let next = text.index(after: iterator)
                    if next < text.endIndex, text[next] == "\"" {
                        // "" inside quotes is one literal quote.
                        field.append("\"")
                        iterator = next
                    } else {
                        quoted = false
                    }
                } else {
                    field.append(character)
                }
            } else {
                switch character {
                case "\"" where field.isEmpty:
                    quoted = true
                case separator:
                    endField()
                // Swift reads CRLF as one character, so a Windows file never
                // matches "\r" alone. All three endings are listed: CRLF from
                // Windows, LF from everywhere else, CR from an old Mac export.
                case "\r\n", "\n", "\r":
                    endRow()
                default:
                    field.append(character)
                }
            }
            iterator = text.index(after: iterator)
        }
        if !field.isEmpty || !row.isEmpty { endRow() }
        return rows
    }

    /// Decodes bytes as text, stripping the byte-order mark Excel writes.
    /// UTF-8 first; Windows-1252 as the fallback, because a CSV exported from
    /// an older system is usually that and an accented name should not fail
    /// the whole import.
    static func text(from data: Data) -> String? {
        var bytes = data
        if bytes.starts(with: [0xEF, 0xBB, 0xBF]) { bytes = bytes.dropFirst(3) }
        if let utf8 = String(data: bytes, encoding: .utf8) { return utf8 }
        return String(data: bytes, encoding: .windowsCP1252)
    }

    /// The separator a file uses, guessed from its first line: whichever of
    /// comma, semicolon or tab appears most outside quotes.
    static func guessSeparator(in text: String) -> Character {
        let firstLine = text.prefix(while: { $0 != "\n" && $0 != "\r" })
        var counts: [Character: Int] = [",": 0, ";": 0, "\t": 0]
        var quoted = false
        for character in firstLine {
            if character == "\"" { quoted.toggle(); continue }
            if !quoted, counts[character] != nil { counts[character, default: 0] += 1 }
        }
        return counts.max(by: { $0.value < $1.value })?.value ?? 0 > 0
            ? counts.max(by: { $0.value < $1.value })!.key
            : ","
    }
}

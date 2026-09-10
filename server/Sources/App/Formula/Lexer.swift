import Foundation

enum FormulaError: Error, CustomStringConvertible {
    case syntax(String)
    case unknownIdentifier(String)
    case unknownFunction(String)
    case wrongArity(String, expected: String, got: Int)
    case type(String)

    var description: String {
        switch self {
        case .syntax(let m): return "Syntax error: \(m)"
        case .unknownIdentifier(let n): return "Unknown field or variable '\(n)'"
        case .unknownFunction(let n): return "Unknown function '\(n)'"
        case .wrongArity(let n, let expected, let got): return "\(n) expects \(expected) argument(s), got \(got)"
        case .type(let m): return "Type error: \(m)"
        }
    }
}

enum Token: Equatable {
    case number(Double)
    case string(String)
    case identifier(String)
    case op(String)
    case lparen, rparen, comma
    case eof
}

struct Lexer {
    private let chars: [Character]
    private var pos = 0

    init(_ source: String) {
        chars = Array(source)
    }

    static func tokenize(_ source: String) throws -> [Token] {
        var lexer = Lexer(source)
        var tokens: [Token] = []
        while true {
            let token = try lexer.next()
            tokens.append(token)
            if token == .eof { break }
        }
        return tokens
    }

    private mutating func next() throws -> Token {
        while pos < chars.count, chars[pos].isWhitespace { pos += 1 }
        guard pos < chars.count else { return .eof }

        let c = chars[pos]

        if c.isNumber || (c == "." && pos + 1 < chars.count && chars[pos + 1].isNumber) {
            var literal = ""
            while pos < chars.count, chars[pos].isNumber || chars[pos] == "." {
                literal.append(chars[pos])
                pos += 1
            }
            guard let value = Double(literal) else {
                throw FormulaError.syntax("invalid number '\(literal)'")
            }
            return .number(value)
        }

        if c == "\"" || c == "'" {
            let quote = c
            pos += 1
            var literal = ""
            while pos < chars.count, chars[pos] != quote {
                if chars[pos] == "\\", pos + 1 < chars.count {
                    pos += 1
                    switch chars[pos] {
                    case "n": literal.append("\n")
                    case "t": literal.append("\t")
                    default: literal.append(chars[pos])
                    }
                } else {
                    literal.append(chars[pos])
                }
                pos += 1
            }
            guard pos < chars.count else { throw FormulaError.syntax("unterminated string") }
            pos += 1
            return .string(literal)
        }

        if c.isLetter || c == "_" || c == "$" {
            var literal = ""
            while pos < chars.count, chars[pos].isLetter || chars[pos].isNumber || chars[pos] == "_" || chars[pos] == "$" || chars[pos] == "." {
                literal.append(chars[pos])
                pos += 1
            }
            return .identifier(literal)
        }

        pos += 1
        switch c {
        case "(": return .lparen
        case ")": return .rparen
        case ",": return .comma
        case "=":
            if pos < chars.count, chars[pos] == "=" { pos += 1 }
            return .op("==")
        case "!":
            if pos < chars.count, chars[pos] == "=" { pos += 1; return .op("!=") }
            return .op("!")
        case "<":
            if pos < chars.count, chars[pos] == "=" { pos += 1; return .op("<=") }
            if pos < chars.count, chars[pos] == ">" { pos += 1; return .op("!=") }
            return .op("<")
        case ">":
            if pos < chars.count, chars[pos] == "=" { pos += 1; return .op(">=") }
            return .op(">")
        case "&":
            if pos < chars.count, chars[pos] == "&" { pos += 1; return .op("AND") }
            return .op("&")
        case "|":
            if pos < chars.count, chars[pos] == "|" { pos += 1; return .op("OR") }
            throw FormulaError.syntax("unexpected '|'")
        case "+", "-", "*", "/":
            return .op(String(c))
        default:
            throw FormulaError.syntax("unexpected character '\(c)'")
        }
    }
}

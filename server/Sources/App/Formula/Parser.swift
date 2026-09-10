import Foundation

indirect enum Expr {
    case literal(JSONValue)
    case identifier(String)
    case unary(String, Expr)
    case binary(String, Expr, Expr)
    case call(String, [Expr])
}

/// Recursive-descent parser for the validation/formula language.
struct Parser {
    private let tokens: [Token]
    private var pos = 0

    private init(tokens: [Token]) {
        self.tokens = tokens
    }

    static func parse(_ source: String) throws -> Expr {
        var parser = Parser(tokens: try Lexer.tokenize(source))
        let expr = try parser.parseOr()
        guard parser.peek == .eof else {
            throw FormulaError.syntax("unexpected trailing input")
        }
        return expr
    }

    private var peek: Token { tokens[pos] }

    private mutating func advance() -> Token {
        let token = tokens[pos]
        if pos < tokens.count - 1 { pos += 1 }
        return token
    }

    private mutating func match(op: String) -> Bool {
        if case .op(let value) = peek, value == op { _ = advance(); return true }
        if case .identifier(let value) = peek, value.uppercased() == op { _ = advance(); return true }
        return false
    }

    private mutating func parseOr() throws -> Expr {
        var left = try parseAnd()
        while match(op: "OR") {
            left = .binary("OR", left, try parseAnd())
        }
        return left
    }

    private mutating func parseAnd() throws -> Expr {
        var left = try parseNot()
        while match(op: "AND") {
            left = .binary("AND", left, try parseNot())
        }
        return left
    }

    private mutating func parseNot() throws -> Expr {
        if match(op: "NOT") || match(op: "!") {
            return .unary("NOT", try parseNot())
        }
        return try parseComparison()
    }

    private mutating func parseComparison() throws -> Expr {
        let left = try parseAdditive()
        for op in ["==", "!=", "<=", ">=", "<", ">"] where match(op: op) {
            return .binary(op, left, try parseAdditive())
        }
        return left
    }

    private mutating func parseAdditive() throws -> Expr {
        var left = try parseMultiplicative()
        while true {
            if match(op: "+") {
                left = .binary("+", left, try parseMultiplicative())
            } else if match(op: "-") {
                left = .binary("-", left, try parseMultiplicative())
            } else if match(op: "&") {
                left = .binary("&", left, try parseMultiplicative())
            } else {
                return left
            }
        }
    }

    private mutating func parseMultiplicative() throws -> Expr {
        var left = try parseUnary()
        while true {
            if match(op: "*") {
                left = .binary("*", left, try parseUnary())
            } else if match(op: "/") {
                left = .binary("/", left, try parseUnary())
            } else {
                return left
            }
        }
    }

    private mutating func parseUnary() throws -> Expr {
        if match(op: "-") {
            return .unary("-", try parseUnary())
        }
        return try parsePrimary()
    }

    private mutating func parsePrimary() throws -> Expr {
        switch advance() {
        case .number(let value):
            return .literal(.number(value))
        case .string(let value):
            return .literal(.string(value))
        case .identifier(let name):
            switch name.uppercased() {
            case "TRUE": return .literal(.bool(true))
            case "FALSE": return .literal(.bool(false))
            case "NULL": return .literal(.null)
            default: break
            }
            if peek == .lparen {
                _ = advance()
                var args: [Expr] = []
                if peek != .rparen {
                    repeat {
                        args.append(try parseOr())
                    } while consumeComma()
                }
                guard peek == .rparen else { throw FormulaError.syntax("expected ')' after \(name)(") }
                _ = advance()
                return .call(name.uppercased(), args)
            }
            return .identifier(name)
        case .lparen:
            let expr = try parseOr()
            guard peek == .rparen else { throw FormulaError.syntax("expected ')'") }
            _ = advance()
            return expr
        case .op(let value):
            throw FormulaError.syntax("unexpected operator '\(value)'")
        case .comma:
            throw FormulaError.syntax("unexpected ','")
        case .rparen:
            throw FormulaError.syntax("unexpected ')'")
        case .eof:
            throw FormulaError.syntax("unexpected end of expression")
        }
    }

    private mutating func consumeComma() -> Bool {
        if peek == .comma { _ = advance(); return true }
        return false
    }
}

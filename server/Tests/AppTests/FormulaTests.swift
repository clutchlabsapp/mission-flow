import XCTest
@testable import App

final class FormulaTests: XCTestCase {
    private func context(_ fields: [String: JSONValue] = [:]) -> FormulaContext {
        FormulaContext(fields: fields, variables: ["$User.name": .string("Ada"), "$User.isAdmin": .bool(false)])
    }

    private func eval(_ source: String, _ fields: [String: JSONValue] = [:]) throws -> JSONValue {
        try Evaluator.evaluate(source, context: context(fields))
    }

    func testArithmeticAndPrecedence() throws {
        XCTAssertEqual(try eval("2 + 3 * 4"), .number(14))
        XCTAssertEqual(try eval("(2 + 3) * 4"), .number(20))
        XCTAssertEqual(try eval("-3 + 1"), .number(-2))
    }

    func testComparisonsAndLogic() throws {
        XCTAssertEqual(try eval("amount > 100", ["amount": .number(150)]), .bool(true))
        XCTAssertEqual(try eval("amount <= 0", ["amount": .number(0)]), .bool(true))
        XCTAssertEqual(try eval("a == 1 AND b == 2", ["a": .number(1), "b": .number(2)]), .bool(true))
        XCTAssertEqual(try eval("a == 1 OR b == 9", ["a": .number(1), "b": .number(2)]), .bool(true))
        XCTAssertEqual(try eval("NOT(flag)", ["flag": .bool(false)]), .bool(true))
    }

    func testStringFunctions() throws {
        XCTAssertEqual(try eval("TRIM(first & \" \" & last)", ["first": .string("Ada"), "last": .string("Lovelace")]), .string("Ada Lovelace"))
        XCTAssertEqual(try eval("UPPER(name)", ["name": .string("ada")]), .string("ADA"))
        XCTAssertEqual(try eval("LEN(name)", ["name": .string("ada")]), .number(3))
        XCTAssertEqual(try eval("CONTAINS(email, \"@\")", ["email": .string("a@b.org")]), .bool(true))
    }

    func testBlankComparesAsZeroAgainstNumbers() throws {
        // A blank must not compare as text here: "" < "0" is true, which made
        // every validation rule of the form `amount < 0` fire on empty fields.
        XCTAssertEqual(try eval("amount < 0", ["amount": .null]), .bool(false))
        XCTAssertEqual(try eval("amount <= 0", ["amount": .null]), .bool(true))
        XCTAssertEqual(try eval("amount > 0", ["amount": .null]), .bool(false))
        XCTAssertEqual(try eval("amount >= 5", ["amount": .string("")]), .bool(false))
        // Dates still compare as text
        XCTAssertEqual(try eval("a < b", ["a": .string("2026-01-01"), "b": .string("2026-06-01")]), .bool(true))
    }

    func testBlankHandling() throws {
        XCTAssertEqual(try eval("ISBLANK(email)", ["email": .null]), .bool(true))
        XCTAssertEqual(try eval("ISBLANK(email)", ["email": .string("   ")]), .bool(true))
        XCTAssertEqual(try eval("ISBLANK(email)", ["email": .string("a@b.org")]), .bool(false))
        XCTAssertEqual(try eval("BLANKVALUE(nickname, name)", ["nickname": .null, "name": .string("Ada")]), .string("Ada"))
    }

    func testIfAndMultipicklist() throws {
        XCTAssertEqual(try eval("IF(amount > 100, \"large\", \"small\")", ["amount": .number(500)]), .string("large"))
        XCTAssertEqual(try eval("INCLUDES(tags, \"board\")", ["tags": .array([.string("donor"), .string("board")])]), .bool(true))
        XCTAssertEqual(try eval("INCLUDES(tags, \"staff\")", ["tags": .array([.string("donor")])]), .bool(false))
    }

    func testUserVariables() throws {
        XCTAssertEqual(try eval("$User.name"), .string("Ada"))
        XCTAssertEqual(try eval("NOT($User.isAdmin)"), .bool(true))
    }

    func testUnknownIdentifierIsAnError() {
        XCTAssertThrowsError(try eval("nope == 1")) { error in
            guard case FormulaError.unknownIdentifier(let name) = error else {
                return XCTFail("expected unknownIdentifier, got \(error)")
            }
            XCTAssertEqual(name, "nope")
        }
    }

    func testSyntaxErrors() {
        XCTAssertThrowsError(try eval("1 +"))
        XCTAssertThrowsError(try eval("LEN("))
        XCTAssertThrowsError(try eval("MISSINGFN(1)"))
    }

    func testArityIsChecked() {
        XCTAssertThrowsError(try eval("IF(true, 1)")) { error in
            guard case FormulaError.wrongArity = error else {
                return XCTFail("expected wrongArity, got \(error)")
            }
        }
    }
}

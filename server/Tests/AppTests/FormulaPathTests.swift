import XCTest
import Vapor
@testable import App

final class FormulaPathTests: XCTestCase {
    private let group = ObjectSchema(
        apiName: "group", label: "Group", labelPlural: "Groups", nameField: "name",
        fields: [
            FieldDef(apiName: "name", label: "Name", type: .text),
            FieldDef(apiName: "city", label: "City", type: .text),
            FieldDef(apiName: "shoutName", label: "Shout Name", type: .formula, formula: "UPPER(name)"),
        ]
    )

    private var person: ObjectSchema {
        ObjectSchema(
            apiName: "person", label: "Person", labelPlural: "People", nameField: "fullName",
            fields: [
                FieldDef(apiName: "firstName", label: "First Name", type: .text),
                FieldDef(apiName: "lastName", label: "Last Name", type: .text),
                FieldDef(apiName: "fullName", label: "Full Name", type: .formula,
                         formula: "TRIM(firstName & \" \" & lastName)"),
                FieldDef(apiName: "primaryGroup", label: "Primary Group", type: .reference, referenceTo: "group"),
            ]
        )
    }

    private var graph: [String: ObjectSchema] {
        ["group": group, "person": person]
    }

    // MARK: - Path extraction

    func testFindsRelationshipPaths() throws {
        let expr = try Parser.parse("IF(ISBLANK(primaryGroup.name), city, primaryGroup.name & \" — \" & $User.name)")
        XCTAssertEqual(FormulaPaths.relationshipPaths(in: expr), ["primaryGroup.name"])
    }

    func testContextVariablesAreNotPaths() throws {
        let expr = try Parser.parse("$User.email")
        XCTAssertTrue(FormulaPaths.relationshipPaths(in: expr).isEmpty)
    }

    // MARK: - Path resolution

    func testResolvesAPathToItsField() throws {
        let field = try FormulaPaths.resolve(path: "primaryGroup.name", from: person, schemas: graph)
        XCTAssertEqual(field.apiName, "name")
    }

    func testRejectsUnknownSegments() {
        XCTAssertThrowsError(try FormulaPaths.resolve(path: "primaryGroup.nope", from: person, schemas: graph))
        XCTAssertThrowsError(try FormulaPaths.resolve(path: "nope.name", from: person, schemas: graph))
    }

    func testRejectsTraversingANonLookup() {
        XCTAssertThrowsError(try FormulaPaths.resolve(path: "firstName.name", from: person, schemas: graph))
    }

    func testRejectsReadingARemoteFormula() {
        XCTAssertThrowsError(try FormulaPaths.resolve(path: "primaryGroup.shoutName", from: person, schemas: graph))
    }

    func testRejectsTooManyHops() {
        let deep = (0...FormulaPaths.maxHops).map { _ in "primaryGroup" }.joined(separator: ".") + ".name"
        XCTAssertThrowsError(try FormulaPaths.resolve(path: deep, from: person, schemas: graph))
    }

    // MARK: - Compiling whole expressions

    private func check(_ source: String, allowRelationships: Bool = true, excluding: String? = nil) throws {
        _ = try FormulaChecker.check(
            source, schema: person, schemas: graph,
            allowRelationships: allowRelationships, excluding: excluding,
            variables: ["$User.name": .string("sample")]
        )
    }

    func testFormulaMayReadThroughALookup() throws {
        XCTAssertNoThrow(try check("primaryGroup.name & \" (\" & primaryGroup.city & \")\""))
    }

    func testFormulaMayNotReadAnotherFormula() {
        XCTAssertThrowsError(try check("UPPER(fullName)", excluding: "someOtherField"))
    }

    func testFormulaMayNotReferenceItself() {
        XCTAssertThrowsError(try check("UPPER(fullName)", excluding: "fullName"))
    }

    func testValidationRulesMayNotReadThroughALookup() {
        XCTAssertThrowsError(try check("ISBLANK(primaryGroup.name)", allowRelationships: false))
    }

    func testValidationRulesStillAcceptOwnFields() {
        XCTAssertNoThrow(try check("ISBLANK(firstName)", allowRelationships: false))
    }
}

import XCTest
import Vapor
@testable import App

final class SchemaValidatorTests: XCTestCase {
    private func schema(fields: [FieldDef], rules: [ValidationRule] = [], nameField: String = "name") -> ObjectSchema {
        ObjectSchema(
            apiName: "grant",
            label: "Grant",
            labelPlural: "Grants",
            nameField: nameField,
            fields: fields,
            validationRules: rules
        )
    }

    private let nameField = FieldDef(apiName: "name", label: "Name", type: .text)

    func testAcceptsAMinimalSchema() throws {
        XCTAssertNoThrow(try SchemaValidator.validate(schema(fields: [nameField]), previous: nil, others: []))
    }

    func testRejectsReservedAndDuplicateFieldNames() {
        XCTAssertThrowsError(try SchemaValidator.validate(
            schema(fields: [nameField, FieldDef(apiName: "id", label: "Id", type: .text)]), previous: nil, others: []))
        XCTAssertThrowsError(try SchemaValidator.validate(
            schema(fields: [nameField, nameField]), previous: nil, others: []))
    }

    func testRejectsUnknownNameField() {
        XCTAssertThrowsError(try SchemaValidator.validate(
            schema(fields: [nameField], nameField: "missing"), previous: nil, others: []))
    }

    func testRejectsLookupToUnknownObject() {
        let lookup = FieldDef(apiName: "sponsor", label: "Sponsor", type: .reference, referenceTo: "nothing")
        XCTAssertThrowsError(try SchemaValidator.validate(
            schema(fields: [nameField, lookup]), previous: nil, others: []))
    }

    func testAllowsSelfReference() {
        let lookup = FieldDef(apiName: "parent", label: "Parent", type: .reference, referenceTo: "grant")
        XCTAssertNoThrow(try SchemaValidator.validate(
            schema(fields: [nameField, lookup]), previous: nil, others: []))
    }

    func testRejectsBrokenFormula() {
        let formula = FieldDef(apiName: "calc", label: "Calc", type: .formula, formula: "unknownField + 1")
        XCTAssertThrowsError(try SchemaValidator.validate(
            schema(fields: [nameField, formula]), previous: nil, others: []))
    }

    func testRejectsBrokenValidationRule() {
        let rule = ValidationRule(apiName: "bad", label: "Bad", condition: "name >", errorMessage: "no")
        XCTAssertThrowsError(try SchemaValidator.validate(
            schema(fields: [nameField], rules: [rule]), previous: nil, others: []))
    }

    func testRejectsFieldTypeChange() {
        let previous = schema(fields: [nameField])
        let changed = schema(fields: [FieldDef(apiName: "name", label: "Name", type: .number)])
        XCTAssertThrowsError(try SchemaValidator.validate(changed, previous: previous, others: []))
    }

    func testPicklistNeedsValues() {
        let picklist = FieldDef(apiName: "stage", label: "Stage", type: .picklist)
        XCTAssertThrowsError(try SchemaValidator.validate(
            schema(fields: [nameField, picklist]), previous: nil, others: []))
    }
}

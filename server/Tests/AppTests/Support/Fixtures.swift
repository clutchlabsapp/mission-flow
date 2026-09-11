import Foundation
@testable import App

/// A two-object schema exercising every field type the query layer has to
/// translate: text, number, checkbox, date, picklist, multi-select, lookup,
/// auto-number and formulas.
enum Fixture {
    static let org = ObjectSchema(
        apiName: "org", label: "Org", labelPlural: "Orgs", nameField: "name",
        sharingModel: .publicReadWrite,
        fields: [
            FieldDef(apiName: "name", label: "Name", type: .text, required: true, indexed: true, maxLength: 80),
            FieldDef(apiName: "city", label: "City", type: .text),
            FieldDef(apiName: "code", label: "Code", type: .text, unique: true),
        ]
    )

    static let deal = ObjectSchema(
        apiName: "deal", label: "Deal", labelPlural: "Deals", nameField: "title",
        sharingModel: .publicReadWrite,
        fields: [
            FieldDef(apiName: "number", label: "Number", type: .autoNumber, defaultValue: .string("D-{0}")),
            FieldDef(apiName: "title", label: "Title", type: .text, required: true),
            FieldDef(apiName: "amount", label: "Amount", type: .currency, scale: 2, minValue: 0),
            FieldDef(apiName: "closed", label: "Closed", type: .checkbox, defaultValue: .bool(false)),
            FieldDef(apiName: "closeDate", label: "Close Date", type: .date),
            FieldDef(apiName: "stage", label: "Stage", type: .picklist, defaultValue: .string("open"),
                     picklistValues: [
                        PicklistValue(value: "open", label: "Open"),
                        PicklistValue(value: "won", label: "Won"),
                        PicklistValue(value: "lost", label: "Lost"),
                     ]),
            FieldDef(apiName: "tags", label: "Tags", type: .multipicklist, indexed: true,
                     picklistValues: [
                        PicklistValue(value: "urgent", label: "Urgent"),
                        PicklistValue(value: "renewal", label: "Renewal"),
                        PicklistValue(value: "grant", label: "Grant"),
                     ]),
            FieldDef(apiName: "org", label: "Org", type: .reference,
                     referenceTo: "org", relationshipName: "deals", deleteConstraint: .restrict),
            FieldDef(apiName: "shoutTitle", label: "Shout Title", type: .formula, formula: "UPPER(title)"),
            FieldDef(apiName: "orgCity", label: "Org City", type: .formula, formula: "org.city"),
        ],
        validationRules: [
            ValidationRule(apiName: "positive", label: "Positive amount", condition: "amount < 0",
                           errorMessage: "Amount cannot be negative", errorField: "amount"),
        ]
    )

    /// A lookup whose children disappear with their parent.
    static let note = ObjectSchema(
        apiName: "note", label: "Note", labelPlural: "Notes", nameField: "body",
        sharingModel: .publicReadWrite,
        fields: [
            FieldDef(apiName: "body", label: "Body", type: .text, required: true),
            FieldDef(apiName: "deal", label: "Deal", type: .reference,
                     referenceTo: "deal", relationshipName: "notes", deleteConstraint: .cascade),
            FieldDef(apiName: "org", label: "Org", type: .reference,
                     referenceTo: "org", relationshipName: "notes", deleteConstraint: .setNull),
        ]
    )

    static var all: [ObjectSchema] { [org, deal, note] }
}

import Fluent
import Vapor

/// `swift run App seed` — creates the first admin, two profiles, and a starter
/// nonprofit schema (Organizations, Contacts, Donations). Safe to re-run.
struct SeedCommand: AsyncCommand {
    struct Signature: CommandSignature {
        @Option(name: "email", help: "Admin email (default admin@missionflow.local)")
        var email: String?
        @Option(name: "password", help: "Admin password (default from ADMIN_PASSWORD, else 'changeme123')")
        var password: String?
    }

    var help: String { "Seeds profiles, an admin user, and a starter object schema" }

    func run(using context: CommandContext, signature: Signature) async throws {
        let db = context.application.db
        let logger = context.application.logger

        for schema in SeedData.objects {
            if try await ObjectDefinition.query(on: db).filter(\.$apiName == schema.apiName).count() == 0 {
                try await ObjectDefinition(objectSchema: schema).save(on: db)
                logger.info("seeded object \(schema.apiName)")
            }
        }

        for (objectApiName, layout) in SeedData.layouts {
            if try await PageLayout.query(on: db).filter(\.$objectApiName == objectApiName).count() == 0 {
                try await PageLayout(objectApiName: objectApiName, name: "\(objectApiName) Layout", isDefault: true, definition: layout).save(on: db)
            }
        }

        var standardProfileID: UUID?
        for profile in SeedData.profiles {
            if let existing = try await Profile.query(on: db).filter(\.$name == profile.name).first() {
                if profile.name == "Standard User" { standardProfileID = existing.id }
                continue
            }
            try await profile.save(on: db)
            if profile.name == "Standard User" { standardProfileID = profile.id }
            logger.info("seeded profile \(profile.name)")
        }

        let email = signature.email ?? Environment.get("ADMIN_EMAIL") ?? "admin@missionflow.local"
        let password = signature.password ?? Environment.get("ADMIN_PASSWORD") ?? "changeme123"
        if try await User.query(on: db).filter(\.$email == email.lowercased()).count() == 0 {
            try await User(
                email: email,
                passwordHash: try Bcrypt.hash(password),
                name: "Administrator",
                isAdmin: true,
                profileID: standardProfileID
            ).save(on: db)
            logger.info("seeded admin \(email) (password: \(password))")
        } else {
            logger.info("admin \(email) already exists")
        }
    }
}

enum SeedData {
    static var profiles: [Profile] {
        var standard = PermissionSet()
        var readOnly = PermissionSet()
        for schema in objects {
            standard.objects[schema.apiName] = ObjectPermission(create: true, read: true, edit: true, delete: true)
            readOnly.objects[schema.apiName] = ObjectPermission(read: true, viewAll: true)
        }
        return [
            Profile(id: UUID(), name: "Standard User", description: "Create and edit records they own", permissions: standard),
            Profile(id: UUID(), name: "Read Only", description: "View records without editing", permissions: readOnly),
        ]
    }

    static var objects: [ObjectSchema] { [organization, contact, donation] }

    static let organization = ObjectSchema(
        apiName: "organization",
        label: "Organization",
        labelPlural: "Organizations",
        description: "Funders, partners and grantee organizations",
        nameField: "name",
        sharingModel: .publicReadWrite,
        fields: [
            FieldDef(apiName: "name", label: "Name", type: .text, required: true, maxLength: 120),
            FieldDef(apiName: "type", label: "Type", type: .picklist, picklistValues: [
                PicklistValue(value: "foundation", label: "Foundation"),
                PicklistValue(value: "nonprofit", label: "Nonprofit"),
                PicklistValue(value: "business", label: "Business"),
                PicklistValue(value: "government", label: "Government"),
            ]),
            FieldDef(apiName: "website", label: "Website", type: .url),
            FieldDef(apiName: "phone", label: "Phone", type: .phone),
            FieldDef(apiName: "city", label: "City", type: .text, maxLength: 80),
            FieldDef(apiName: "state", label: "State", type: .text, maxLength: 40),
            FieldDef(apiName: "notes", label: "Notes", type: .textarea),
        ]
    )

    static let contact = ObjectSchema(
        apiName: "contact",
        label: "Contact",
        labelPlural: "Contacts",
        description: "People connected to your mission",
        nameField: "fullName",
        sharingModel: .publicReadWrite,
        fields: [
            FieldDef(apiName: "firstName", label: "First Name", type: .text, required: true, maxLength: 60),
            FieldDef(apiName: "lastName", label: "Last Name", type: .text, required: true, maxLength: 60),
            FieldDef(apiName: "fullName", label: "Full Name", type: .formula, formula: "TRIM(firstName & \" \" & lastName)", formulaReturnType: .text),
            FieldDef(apiName: "email", label: "Email", type: .email, unique: true),
            FieldDef(apiName: "phone", label: "Phone", type: .phone),
            FieldDef(apiName: "organization", label: "Organization", type: .reference, referenceTo: "organization", relationshipName: "contacts", deleteConstraint: .setNull),
            FieldDef(apiName: "contactType", label: "Contact Type", type: .picklist, defaultValue: .string("donor"), picklistValues: [
                PicklistValue(value: "donor", label: "Donor"),
                PicklistValue(value: "volunteer", label: "Volunteer"),
                PicklistValue(value: "staff", label: "Staff"),
                PicklistValue(value: "board", label: "Board Member"),
            ]),
            FieldDef(apiName: "doNotContact", label: "Do Not Contact", type: .checkbox, defaultValue: .bool(false)),
            FieldDef(apiName: "notes", label: "Notes", type: .textarea),
        ],
        validationRules: [
            ValidationRule(
                apiName: "emailRequiredForDonors",
                label: "Donors need an email",
                condition: "contactType == \"donor\" AND ISBLANK(email) AND NOT(doNotContact)",
                errorMessage: "Donors need an email address unless they are marked Do Not Contact",
                errorField: "email"
            )
        ]
    )

    static let donation = ObjectSchema(
        apiName: "donation",
        label: "Donation",
        labelPlural: "Donations",
        description: "Gifts, grants and pledges",
        nameField: "name",
        sharingModel: .publicRead,
        fields: [
            FieldDef(apiName: "name", label: "Donation Name", type: .text, required: true, maxLength: 120),
            FieldDef(apiName: "contact", label: "Contact", type: .reference, referenceTo: "contact", relationshipName: "donations", deleteConstraint: .restrict),
            FieldDef(apiName: "organization", label: "Organization", type: .reference, referenceTo: "organization", relationshipName: "donations", deleteConstraint: .setNull),
            FieldDef(apiName: "amount", label: "Amount", type: .currency, required: true, scale: 2, minValue: 0),
            FieldDef(apiName: "closeDate", label: "Close Date", type: .date, required: true),
            FieldDef(apiName: "stage", label: "Stage", type: .picklist, required: true, defaultValue: .string("prospect"), picklistValues: [
                PicklistValue(value: "prospect", label: "Prospect"),
                PicklistValue(value: "asked", label: "Asked"),
                PicklistValue(value: "committed", label: "Committed"),
                PicklistValue(value: "received", label: "Received"),
                PicklistValue(value: "declined", label: "Declined"),
            ]),
            FieldDef(apiName: "isRecurring", label: "Recurring", type: .checkbox, defaultValue: .bool(false)),
            FieldDef(apiName: "restriction", label: "Restriction", type: .picklist, picklistValues: [
                PicklistValue(value: "unrestricted", label: "Unrestricted"),
                PicklistValue(value: "programRestricted", label: "Program Restricted"),
                PicklistValue(value: "capital", label: "Capital"),
            ]),
        ],
        validationRules: [
            ValidationRule(
                apiName: "positiveAmount",
                label: "Amount must be positive",
                condition: "amount <= 0",
                errorMessage: "Donation amount must be greater than zero",
                errorField: "amount"
            ),
            ValidationRule(
                apiName: "donorRequired",
                label: "Donor required",
                condition: "ISBLANK(contact) AND ISBLANK(organization)",
                errorMessage: "A donation needs either a contact or an organization",
                errorField: "contact"
            ),
        ]
    )

    static var layouts: [(String, LayoutDef)] {
        [
            ("organization", LayoutDef(
                sections: [
                    LayoutSection(label: "Organization", fields: [
                        LayoutFieldRef(fieldApiName: "name"),
                        LayoutFieldRef(fieldApiName: "type"),
                        LayoutFieldRef(fieldApiName: "website"),
                        LayoutFieldRef(fieldApiName: "phone"),
                    ]),
                    LayoutSection(label: "Address", fields: [
                        LayoutFieldRef(fieldApiName: "city"),
                        LayoutFieldRef(fieldApiName: "state"),
                    ]),
                    LayoutSection(label: "Notes", columns: 1, fields: [LayoutFieldRef(fieldApiName: "notes")]),
                ],
                relatedLists: [
                    RelatedList(label: "Contacts", childObject: "contact", viaField: "organization", columns: ["fullName", "email", "contactType"]),
                    RelatedList(label: "Donations", childObject: "donation", viaField: "organization", columns: ["name", "amount", "stage", "closeDate"]),
                ],
                listViewColumns: ["name", "type", "city", "state"]
            )),
            ("contact", LayoutDef(
                sections: [
                    LayoutSection(label: "Contact", fields: [
                        LayoutFieldRef(fieldApiName: "firstName"),
                        LayoutFieldRef(fieldApiName: "lastName"),
                        LayoutFieldRef(fieldApiName: "email"),
                        LayoutFieldRef(fieldApiName: "phone"),
                        LayoutFieldRef(fieldApiName: "organization"),
                        LayoutFieldRef(fieldApiName: "contactType"),
                        LayoutFieldRef(fieldApiName: "doNotContact"),
                    ]),
                    LayoutSection(label: "Notes", columns: 1, fields: [LayoutFieldRef(fieldApiName: "notes")]),
                ],
                relatedLists: [
                    RelatedList(label: "Donations", childObject: "donation", viaField: "contact", columns: ["name", "amount", "stage", "closeDate"]),
                ],
                listViewColumns: ["fullName", "email", "contactType", "organization"]
            )),
            ("donation", LayoutDef(
                sections: [
                    LayoutSection(label: "Donation", fields: [
                        LayoutFieldRef(fieldApiName: "name"),
                        LayoutFieldRef(fieldApiName: "amount"),
                        LayoutFieldRef(fieldApiName: "stage"),
                        LayoutFieldRef(fieldApiName: "closeDate"),
                        LayoutFieldRef(fieldApiName: "isRecurring"),
                        LayoutFieldRef(fieldApiName: "restriction"),
                    ]),
                    LayoutSection(label: "Donor", fields: [
                        LayoutFieldRef(fieldApiName: "contact"),
                        LayoutFieldRef(fieldApiName: "organization"),
                    ]),
                ],
                listViewColumns: ["name", "amount", "stage", "closeDate"]
            )),
        ]
    }
}

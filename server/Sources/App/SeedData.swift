import Fluent
import Vapor

/// The schema a fresh install ships with: a small, generic mission-org model
/// that admins are expected to extend rather than replace.
enum SeedData {
    static func pick(_ pairs: [(String, String)]) -> [PicklistValue] {
        pairs.map { PicklistValue(value: $0.0, label: $0.1) }
    }

    static var objects: [ObjectSchema] {
        [group, person, membership, initiative, participation, transaction, interaction, task]
    }

    static var profiles: [Profile] {
        var standard = PermissionSet()
        var readOnly = PermissionSet()
        for schema in objects {
            standard.objects[schema.apiName] = ObjectPermission(create: true, read: true, edit: true, delete: true)
            readOnly.objects[schema.apiName] = ObjectPermission(read: true, viewAll: true)
        }
        return [
            Profile(id: UUID(), name: "Standard User", description: "Create and edit records", permissions: standard),
            Profile(id: UUID(), name: "Read Only", description: "View records without editing", permissions: readOnly),
        ]
    }

    // MARK: - Group

    /// Families and organizations share one object: both are things people
    /// belong to, and both give, receive and hold relationships.
    static let group = ObjectSchema(
        apiName: "group",
        label: "Group",
        labelPlural: "Groups",
        description: "Families, households, companies, foundations and agencies",
        nameField: "name",
        sharingModel: .publicReadWrite,
        showInNavigation: true,
        displayOrder: 20,
        fields: [
            FieldDef(apiName: "name", label: "Name", type: .text, required: true, indexed: true, maxLength: 160),
            FieldDef(apiName: "type", label: "Type", type: .picklist, required: true,
                     helpText: "Families and organizations share this object because they behave the same way: people belong to them and money comes from them. Type is what separates them in list views and reports.",
                     picklistValues: pick([
                ("family", "Family"),
                ("household", "Household"),
                ("company", "Company"),
                ("foundation", "Foundation"),
                ("congregation", "Congregation"),
                ("school", "School"),
                ("government", "Government"),
                ("coalition", "Coalition"),
                ("other", "Other"),
            ])),
            FieldDef(apiName: "website", label: "Website", type: .url),
            FieldDef(apiName: "email", label: "Email", type: .email),
            FieldDef(apiName: "phone", label: "Phone", type: .phone),
            FieldDef(apiName: "street", label: "Street", type: .text, maxLength: 160),
            FieldDef(apiName: "city", label: "City", type: .text, maxLength: 80),
            FieldDef(apiName: "state", label: "State / Region", type: .text, maxLength: 60),
            FieldDef(apiName: "postalCode", label: "Postal Code", type: .text, maxLength: 20),
            FieldDef(apiName: "country", label: "Country", type: .text, maxLength: 60),
            FieldDef(apiName: "notes", label: "Notes", type: .textarea),
        ]
    )

    // MARK: - Person

    static let person = ObjectSchema(
        apiName: "person",
        label: "Person",
        labelPlural: "People",
        description: "Individuals your organization works with",
        nameField: "fullName",
        sharingModel: .publicReadWrite,
        showInNavigation: true,
        displayOrder: 10,
        fields: [
            FieldDef(apiName: "firstName", label: "First Name", type: .text, required: true, indexed: true, maxLength: 60),
            FieldDef(apiName: "lastName", label: "Last Name", type: .text, required: true, indexed: true, maxLength: 60),
            FieldDef(apiName: "fullName", label: "Full Name", type: .formula,
                     helpText: "Calculated from the first and last name, so it cannot be typed into. Searching People still matches email, phone and notes.",
                     formula: "TRIM(firstName & \" \" & lastName)", formulaReturnType: .text),
            FieldDef(apiName: "email", label: "Email", type: .email, unique: true, indexed: true),
            FieldDef(apiName: "phone", label: "Phone", type: .phone),
            FieldDef(apiName: "primaryGroup", label: "Primary Group", type: .reference,
                     helpText: "The family or organization this person is mainly associated with. For extra roles — a board seat elsewhere, a second household — add a Membership from the Group Memberships related list. [User guide](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/guide/people-and-groups.md)",
                     referenceTo: "group", relationshipName: "people", deleteConstraint: .setNull),
            FieldDef(apiName: "personType", label: "Type", type: .picklist, defaultValue: .string("supporter"),
                     picklistValues: pick([
                        ("supporter", "Supporter"),
                        ("volunteer", "Volunteer"),
                        ("staff", "Staff"),
                        ("board", "Board Member"),
                        ("participant", "Program Participant"),
                        ("other", "Other"),
                     ])),
            FieldDef(apiName: "doNotContact", label: "Do Not Contact", type: .checkbox,
                     helpText: "Records that this person asked not to be contacted. It also exempts them from needing an email or phone number.",
                     defaultValue: .bool(false)),
            FieldDef(apiName: "notes", label: "Notes", type: .textarea),
        ],
        validationRules: [
            ValidationRule(
                apiName: "reachablePerson",
                label: "People need a way to be reached",
                condition: "ISBLANK(email) AND ISBLANK(phone) AND NOT(doNotContact)",
                errorMessage: "Add an email or phone number, or mark this person Do Not Contact",
                errorField: "email"
            )
        ]
    )

    // MARK: - Membership

    /// Person ↔ Group. A junction, because the role and the dates are facts
    /// about the pair, not about either record.
    static let membership = ObjectSchema(
        apiName: "membership",
        label: "Membership",
        labelPlural: "Memberships",
        description: "How a person is connected to a group",
        nameField: "name",
        sharingModel: .publicReadWrite,
        showInNavigation: false,
        displayOrder: 70,
        fields: [
            FieldDef(apiName: "name", label: "Membership Number", type: .autoNumber, defaultValue: .string("MEM-{0}")),
            FieldDef(apiName: "person", label: "Person", type: .reference, required: true,
                     referenceTo: "person", relationshipName: "memberships", deleteConstraint: .cascade),
            FieldDef(apiName: "group", label: "Group", type: .reference, required: true,
                     referenceTo: "group", relationshipName: "memberships", deleteConstraint: .cascade),
            FieldDef(apiName: "role", label: "Role", type: .picklist,
                     helpText: "How this person relates to the group. When someone leaves, set an End Date rather than deleting the membership — a former board member is history worth keeping.",
                     defaultValue: .string("member"),
                     picklistValues: pick([
                        ("member", "Member"),
                        ("headOfHousehold", "Head of Household"),
                        ("spouse", "Spouse / Partner"),
                        ("child", "Child"),
                        ("employee", "Employee"),
                        ("boardMember", "Board Member"),
                        ("volunteer", "Volunteer"),
                        ("programOfficer", "Program Officer"),
                        ("other", "Other"),
                     ])),
            FieldDef(apiName: "isPrimary", label: "Primary", type: .checkbox,
                     helpText: "Marks this as the person's main group. Set the same group as their Primary Group so page headers and list views agree.",
                     defaultValue: .bool(false)),
            FieldDef(apiName: "startDate", label: "Start Date", type: .date),
            FieldDef(apiName: "endDate", label: "End Date", type: .date),
        ],
        validationRules: [
            ValidationRule(
                apiName: "endAfterStart",
                label: "End date must follow start date",
                condition: "NOT(ISBLANK(startDate)) AND NOT(ISBLANK(endDate)) AND endDate < startDate",
                errorMessage: "End date cannot be before the start date",
                errorField: "endDate"
            )
        ]
    )

    // MARK: - Initiative

    /// The thing results are attributed to: an appeal, an event, a drive, a
    /// grant cycle. Named Initiative rather than Program, which already means
    /// service delivery in most mission organizations.
    static let initiative = ObjectSchema(
        apiName: "initiative",
        label: "Initiative",
        labelPlural: "Initiatives",
        description: "A time-bound effort you attribute participation and money to",
        nameField: "name",
        sharingModel: .publicRead,
        showInNavigation: true,
        displayOrder: 30,
        fields: [
            FieldDef(apiName: "name", label: "Name", type: .text, required: true, maxLength: 160),
            FieldDef(apiName: "type", label: "Type", type: .picklist, required: true, defaultValue: .string("appeal"),
                     picklistValues: pick([
                        ("appeal", "Appeal"),
                        ("event", "Event"),
                        ("membershipDrive", "Membership Drive"),
                        ("grantCycle", "Grant Cycle"),
                        ("volunteerDrive", "Volunteer Drive"),
                        ("advocacy", "Advocacy"),
                        ("other", "Other"),
                     ])),
            FieldDef(apiName: "status", label: "Status", type: .picklist, required: true, defaultValue: .string("planned"),
                     picklistValues: pick([
                        ("planned", "Planned"),
                        ("active", "Active"),
                        ("completed", "Completed"),
                        ("cancelled", "Cancelled"),
                     ])),
            FieldDef(apiName: "startDate", label: "Start Date", type: .date),
            FieldDef(apiName: "endDate", label: "End Date", type: .date),
            FieldDef(apiName: "goalAmount", label: "Goal Amount", type: .currency,
                     helpText: "What you hope this initiative will raise. Compare it against progress with a report filtered to this initiative.",
                     scale: 2, minValue: 0),
            FieldDef(apiName: "parentInitiative", label: "Parent Initiative", type: .reference,
                     helpText: "Use this to nest an event inside a larger campaign",
                     referenceTo: "initiative", relationshipName: "childInitiatives", deleteConstraint: .setNull),
            FieldDef(apiName: "description", label: "Description", type: .textarea),
        ],
        validationRules: [
            ValidationRule(
                apiName: "endAfterStart",
                label: "End date must follow start date",
                condition: "NOT(ISBLANK(startDate)) AND NOT(ISBLANK(endDate)) AND endDate < startDate",
                errorMessage: "End date cannot be before the start date",
                errorField: "endDate"
            )
        ]
    )

    // MARK: - Participation

    /// Person ↔ Initiative. Records the fact that someone was invited and did
    /// not come, which belongs to neither record on its own.
    static let participation = ObjectSchema(
        apiName: "participation",
        label: "Participation",
        labelPlural: "Participations",
        description: "A person's involvement in an initiative",
        nameField: "name",
        sharingModel: .publicReadWrite,
        showInNavigation: false,
        displayOrder: 80,
        fields: [
            FieldDef(apiName: "name", label: "Participation Number", type: .autoNumber, defaultValue: .string("PAR-{0}")),
            FieldDef(apiName: "person", label: "Person", type: .reference, required: true,
                     referenceTo: "person", relationshipName: "participations", deleteConstraint: .cascade),
            FieldDef(apiName: "initiative", label: "Initiative", type: .reference, required: true,
                     referenceTo: "initiative", relationshipName: "participations", deleteConstraint: .cascade),
            FieldDef(apiName: "status", label: "Status", type: .picklist, required: true,
                     helpText: "Update this as things move: Invited, then Registered, then Attended. Keep Declined and No Show records — they make next year's invitation list better.",
                     defaultValue: .string("invited"),
                     picklistValues: pick([
                        ("invited", "Invited"),
                        ("registered", "Registered"),
                        ("attended", "Attended"),
                        ("declined", "Declined"),
                        ("noShow", "No Show"),
                     ])),
            FieldDef(apiName: "participationDate", label: "Date", type: .date),
            FieldDef(apiName: "notes", label: "Notes", type: .textarea),
        ]
    )

    // MARK: - Transaction

    /// Money in or out, at every stage from pledge to received.
    static let transaction = ObjectSchema(
        apiName: "transaction",
        label: "Transaction",
        labelPlural: "Transactions",
        description: "Gifts, grants, dues and payments, incoming or outgoing",
        nameField: "name",
        sharingModel: .publicRead,
        showInNavigation: true,
        displayOrder: 40,
        fields: [
            FieldDef(apiName: "name", label: "Transaction Number", type: .autoNumber, defaultValue: .string("TXN-{0}")),
            FieldDef(apiName: "direction", label: "Direction", type: .picklist, required: true,
                     helpText: "Incoming is money you receive. Outgoing covers grants you pay, stipends and refunds. Filter reports on this, or outgoing money is added to your income totals.",
                     defaultValue: .string("incoming"),
                     picklistValues: pick([("incoming", "Incoming"), ("outgoing", "Outgoing")])),
            FieldDef(apiName: "amount", label: "Amount", type: .currency, required: true, scale: 2, minValue: 0),
            FieldDef(apiName: "stage", label: "Stage", type: .picklist, required: true,
                     helpText: "Pledged is a verbal promise, Committed is firm, Received is money in hand. Move the same record along as things change rather than creating a second one, or the gift is counted twice. [Money](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/guide/money.md)",
                     defaultValue: .string("pledged"),
                     picklistValues: pick([
                        ("pledged", "Pledged"),
                        ("committed", "Committed"),
                        ("received", "Received"),
                        ("refunded", "Refunded"),
                        ("declined", "Declined"),
                     ])),
            FieldDef(apiName: "transactionDate", label: "Date", type: .date, required: true),
            FieldDef(apiName: "method", label: "Method", type: .picklist, picklistValues: pick([
                ("cash", "Cash"),
                ("check", "Check"),
                ("card", "Card"),
                ("bankTransfer", "Bank Transfer"),
                ("stock", "Stock"),
                ("inKind", "In Kind"),
                ("other", "Other"),
            ])),
            FieldDef(apiName: "person", label: "Person", type: .reference,
                     referenceTo: "person", relationshipName: "transactions", deleteConstraint: .restrict),
            FieldDef(apiName: "group", label: "Group", type: .reference,
                     referenceTo: "group", relationshipName: "transactions", deleteConstraint: .restrict),
            FieldDef(apiName: "initiative", label: "Initiative", type: .reference,
                     referenceTo: "initiative", relationshipName: "transactions", deleteConstraint: .setNull),
            FieldDef(apiName: "restriction", label: "Restriction", type: .picklist,
                     helpText: "Whether the donor limited how this money may be used. Unrestricted money can go anywhere; the rest is promised to something specific.",
                     defaultValue: .string("unrestricted"),
                     picklistValues: pick([
                        ("unrestricted", "Unrestricted"),
                        ("programRestricted", "Program Restricted"),
                        ("capital", "Capital"),
                        ("endowment", "Endowment"),
                     ])),
            FieldDef(apiName: "reference", label: "Reference", type: .text, helpText: "Check number, receipt or grant reference", maxLength: 80),
            FieldDef(apiName: "notes", label: "Notes", type: .textarea),
        ],
        validationRules: [
            ValidationRule(
                apiName: "positiveAmount",
                label: "Amount must be positive",
                condition: "amount <= 0",
                errorMessage: "Amount must be greater than zero",
                errorField: "amount"
            ),
            ValidationRule(
                apiName: "counterpartyRequired",
                label: "A transaction needs a counterparty",
                condition: "ISBLANK(person) AND ISBLANK(group)",
                errorMessage: "Link this transaction to a person or a group",
                errorField: "person"
            ),
        ]
    )

    // MARK: - Interaction

    /// Something that already happened. Tasks cover what has not.
    static let interaction = ObjectSchema(
        apiName: "interaction",
        label: "Interaction",
        labelPlural: "Interactions",
        description: "Calls, emails, meetings and notes that have happened",
        nameField: "subject",
        sharingModel: .publicReadWrite,
        showInNavigation: true,
        displayOrder: 50,
        fields: [
            FieldDef(apiName: "subject", label: "Subject", type: .text, required: true, maxLength: 160),
            FieldDef(apiName: "type", label: "Type", type: .picklist, required: true, defaultValue: .string("note"),
                     picklistValues: pick([
                        ("call", "Call"),
                        ("email", "Email"),
                        ("meeting", "Meeting"),
                        ("note", "Note"),
                        ("event", "Event"),
                     ])),
            FieldDef(apiName: "interactionDate", label: "Date", type: .date, required: true,
                     helpText: "The date this happened. Interactions are a record of the past — if it still needs doing, create a Task instead."),
            FieldDef(apiName: "person", label: "Person", type: .reference,
                     referenceTo: "person", relationshipName: "interactions", deleteConstraint: .cascade),
            FieldDef(apiName: "group", label: "Group", type: .reference,
                     referenceTo: "group", relationshipName: "interactions", deleteConstraint: .cascade),
            FieldDef(apiName: "initiative", label: "Initiative", type: .reference,
                     referenceTo: "initiative", relationshipName: "interactions", deleteConstraint: .setNull),
            FieldDef(apiName: "parentInteraction", label: "Parent Interaction", type: .reference,
                     helpText: "Optional. Use this to tie a follow-up — a reply, a second meeting — to the interaction it came from.",
                     referenceTo: "interaction", relationshipName: "childInteractions", deleteConstraint: .setNull),
            FieldDef(apiName: "summary", label: "Summary", type: .textarea),
        ]
    )

    // MARK: - Task

    /// Something that still needs doing. The record's owner is the assignee.
    static let task = ObjectSchema(
        apiName: "task",
        label: "Task",
        labelPlural: "Tasks",
        description: "Follow-ups and to-dos; the owner is the assignee",
        nameField: "subject",
        sharingModel: .publicRead,
        showInNavigation: true,
        displayOrder: 60,
        fields: [
            FieldDef(apiName: "subject", label: "Subject", type: .text, required: true, maxLength: 160),
            FieldDef(apiName: "status", label: "Status", type: .picklist, required: true,
                     helpText: "Open, In Progress and Waiting are live work; Done and Cancelled close it out. Mark tasks Done rather than deleting them — the record of what was handled is often the useful part.",
                     defaultValue: .string("open"),
                     picklistValues: pick([
                        ("open", "Open"),
                        ("inProgress", "In Progress"),
                        ("waiting", "Waiting"),
                        ("done", "Done"),
                        ("cancelled", "Cancelled"),
                     ])),
            FieldDef(apiName: "priority", label: "Priority", type: .picklist, defaultValue: .string("normal"),
                     picklistValues: pick([("low", "Low"), ("normal", "Normal"), ("high", "High")])),
            FieldDef(apiName: "dueDate", label: "Due Date", type: .date),
            FieldDef(apiName: "person", label: "Person", type: .reference,
                     referenceTo: "person", relationshipName: "tasks", deleteConstraint: .setNull),
            FieldDef(apiName: "group", label: "Group", type: .reference,
                     referenceTo: "group", relationshipName: "tasks", deleteConstraint: .setNull),
            FieldDef(apiName: "initiative", label: "Initiative", type: .reference,
                     referenceTo: "initiative", relationshipName: "tasks", deleteConstraint: .setNull),
            FieldDef(apiName: "notes", label: "Notes", type: .textarea),
        ]
    )
}

import Vapor

extension SeedData {
    static func f(_ apiName: String, readOnly: Bool = false) -> LayoutFieldRef {
        LayoutFieldRef(fieldApiName: apiName, readOnly: readOnly)
    }

    /// Default page layouts. Admins edit these in the layout builder; nothing
    /// here is required for an object to work.
    static var layouts: [(String, LayoutDef)] {
        [
            ("group", LayoutDef(
                sections: [
                    LayoutSection(label: "Group", fields: [f("name"), f("type"), f("website"), f("email"), f("phone")]),
                    LayoutSection(label: "Address", fields: [f("street"), f("city"), f("state"), f("postalCode"), f("country")]),
                    LayoutSection(label: "Notes", columns: 1, fields: [f("notes")]),
                ],
                relatedLists: [
                    RelatedList(label: "People", childObject: "membership", viaField: "group",
                                columns: ["person", "role", "isPrimary", "startDate"]),
                    RelatedList(label: "Transactions", childObject: "transaction", viaField: "group",
                                columns: ["name", "amount", "stage", "transactionDate"]),
                    RelatedList(label: "Interactions", childObject: "interaction", viaField: "group",
                                columns: ["subject", "type", "interactionDate"]),
                    RelatedList(label: "Tasks", childObject: "task", viaField: "group",
                                columns: ["subject", "status", "dueDate"]),
                ],
                listViewColumns: ["name", "type", "city", "phone"]
            )),

            ("person", LayoutDef(
                sections: [
                    LayoutSection(label: "Person", fields: [
                        f("firstName"), f("lastName"), f("email"), f("phone"),
                        f("primaryGroup"), f("personType"), f("doNotContact"),
                    ]),
                    LayoutSection(label: "Notes", columns: 1, fields: [f("notes")]),
                ],
                relatedLists: [
                    RelatedList(label: "Group Memberships", childObject: "membership", viaField: "person",
                                columns: ["group", "role", "isPrimary", "startDate"]),
                    RelatedList(label: "Transactions", childObject: "transaction", viaField: "person",
                                columns: ["name", "amount", "stage", "transactionDate"]),
                    RelatedList(label: "Initiatives", childObject: "participation", viaField: "person",
                                columns: ["initiative", "status", "participationDate"]),
                    RelatedList(label: "Interactions", childObject: "interaction", viaField: "person",
                                columns: ["subject", "type", "interactionDate"]),
                    RelatedList(label: "Tasks", childObject: "task", viaField: "person",
                                columns: ["subject", "status", "dueDate"]),
                ],
                listViewColumns: ["fullName", "email", "phone", "primaryGroup", "personType"]
            )),

            ("membership", LayoutDef(
                sections: [
                    LayoutSection(label: "Membership", fields: [
                        f("name", readOnly: true), f("person"), f("group"), f("role"),
                        f("isPrimary"), f("startDate"), f("endDate"),
                    ])
                ],
                listViewColumns: ["name", "person", "group", "role"]
            )),

            ("initiative", LayoutDef(
                sections: [
                    LayoutSection(label: "Initiative", fields: [
                        f("name"), f("type"), f("status"), f("startDate"), f("endDate"),
                        f("goalAmount"), f("parentInitiative"),
                    ]),
                    LayoutSection(label: "Description", columns: 1, fields: [f("description")]),
                ],
                relatedLists: [
                    RelatedList(label: "Participants", childObject: "participation", viaField: "initiative",
                                columns: ["person", "status", "participationDate"], rowLimit: 25),
                    RelatedList(label: "Transactions", childObject: "transaction", viaField: "initiative",
                                columns: ["name", "amount", "stage", "transactionDate"], rowLimit: 25),
                    RelatedList(label: "Interactions", childObject: "interaction", viaField: "initiative",
                                columns: ["subject", "type", "interactionDate"]),
                ],
                listViewColumns: ["name", "type", "status", "startDate", "goalAmount"]
            )),

            ("participation", LayoutDef(
                sections: [
                    LayoutSection(label: "Participation", fields: [
                        f("name", readOnly: true), f("person"), f("initiative"), f("status"), f("participationDate"),
                    ]),
                    LayoutSection(label: "Notes", columns: 1, fields: [f("notes")]),
                ],
                listViewColumns: ["name", "person", "initiative", "status"]
            )),

            ("transaction", LayoutDef(
                sections: [
                    LayoutSection(label: "Transaction", fields: [
                        f("name", readOnly: true), f("direction"), f("amount"), f("stage"),
                        f("transactionDate"), f("method"), f("reference"),
                    ]),
                    LayoutSection(label: "Attribution", fields: [f("person"), f("group"), f("initiative"), f("restriction")]),
                    LayoutSection(label: "Notes", columns: 1, fields: [f("notes")]),
                ],
                listViewColumns: ["name", "amount", "stage", "transactionDate", "person"]
            )),

            ("interaction", LayoutDef(
                sections: [
                    LayoutSection(label: "Interaction", fields: [f("subject"), f("type"), f("interactionDate")]),
                    LayoutSection(label: "Related To", fields: [f("person"), f("group"), f("initiative"), f("parentInteraction")]),
                    LayoutSection(label: "Summary", columns: 1, fields: [f("summary")]),
                ],
                relatedLists: [
                    RelatedList(label: "Follow-up Interactions", childObject: "interaction", viaField: "parentInteraction",
                                columns: ["subject", "type", "interactionDate"]),
                ],
                listViewColumns: ["subject", "type", "interactionDate", "person"]
            )),

            ("task", LayoutDef(
                sections: [
                    LayoutSection(label: "Task", fields: [f("subject"), f("status"), f("priority"), f("dueDate")]),
                    LayoutSection(label: "Related To", fields: [f("person"), f("group"), f("initiative"), f("parentInteraction")]),
                    LayoutSection(label: "Notes", columns: 1, fields: [f("notes")]),
                ],
                listViewColumns: ["subject", "status", "priority", "dueDate", "person"]
            )),
        ]
    }
}

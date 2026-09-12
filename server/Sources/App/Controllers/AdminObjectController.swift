import Fluent
import Vapor

/// Admin CRUD over object metadata. Saving here is what "creating an object"
/// means — no DDL runs, the definition simply changes.
struct AdminObjectController: RouteCollection {
    func boot(routes: RoutesBuilder) throws {
        let objects = routes.grouped("objects")
        objects.get(use: index)
        objects.post(use: create)
        objects.get(":object", use: show)
        objects.put(":object", use: update)
        objects.delete(":object", use: delete)
        objects.post("validate-formula", use: validateFormula)
        objects.post(":object", "reindex", use: reindex)
    }

    struct ObjectRow: Content {
        let apiName: String
        let label: String
        let labelPlural: String
        let fieldCount: Int
        let recordCount: Int
        let isActive: Bool
    }

    func index(req: Request) async throws -> [ObjectRow] {
        let definitions = try await ObjectDefinition.query(on: req.db).sort(\.$apiName).all()
        var rows: [ObjectRow] = []
        for definition in definitions {
            let count = try await RecordRow.query(on: req.db)
                .filter(\.$objectApiName == definition.apiName)
                .count()
            rows.append(ObjectRow(
                apiName: definition.apiName,
                label: definition.objectSchema.label,
                labelPlural: definition.objectSchema.labelPlural,
                fieldCount: definition.objectSchema.fields.count,
                recordCount: count,
                isActive: definition.isActive
            ))
        }
        return rows
    }

    func show(req: Request) async throws -> ObjectSchema {
        try await find(req: req).objectSchema
    }

    func create(req: Request) async throws -> ObjectSchema {
        let schema = try req.content.decode(ObjectSchema.self)
        let existing = try await MetadataService(db: req.db).allSchemas()
        try SchemaValidator.validate(schema, previous: nil, others: existing)
        guard try await ObjectDefinition.query(on: req.db).filter(\.$apiName == schema.apiName).count() == 0 else {
            throw Abort(.conflict, reason: "An object named '\(schema.apiName)' already exists")
        }
        let definition = ObjectDefinition(objectSchema: schema)
        try await definition.save(on: req.db)
        try await RecordIndexService(db: req.db, logger: req.logger).sync(schema: schema)
        try await SearchIndexService(db: req.db, logger: req.logger).rebuild(schema: schema)
        try await DefaultViewService.ensure(for: schema, on: req.db)
        await req.audit(
            AuditAction.objectCreated,
            target: "object",
            targetID: schema.apiName,
            detail: ["label": .string(schema.label)]
        )
        return schema
    }

    func update(req: Request) async throws -> ObjectSchema {
        let definition = try await find(req: req)
        let schema = try req.content.decode(ObjectSchema.self)
        guard schema.apiName == definition.apiName else {
            throw Abort(.badRequest, reason: "An object's API name cannot be changed")
        }
        let others = try await MetadataService(db: req.db).allSchemas().filter { $0.apiName != schema.apiName }
        let previous = definition.objectSchema
        try SchemaValidator.validate(schema, previous: previous, others: others)
        definition.objectSchema = schema
        try await definition.save(on: req.db)
        try await RecordIndexService(db: req.db, logger: req.logger).sync(schema: schema)
        // Which fields are searchable may have changed with the save.
        try await SearchIndexService(db: req.db, logger: req.logger).rebuild(schema: schema)
        await req.audit(
            AuditAction.objectUpdated,
            target: "object",
            targetID: schema.apiName,
            detail: SchemaDiff.detail(from: previous, to: schema)
        )
        return schema
    }

    /// Deactivates rather than dropping, so records stay recoverable.
    func delete(req: Request) async throws -> HTTPStatus {
        let definition = try await find(req: req)
        let dependents = try await MetadataService(db: req.db).allSchemas().filter { other in
            other.apiName != definition.apiName && other.referenceFields.contains { $0.referenceTo == definition.apiName }
        }
        guard dependents.isEmpty else {
            throw Abort(.conflict, reason: "\(dependents.map { $0.label }.joined(separator: ", ")) still reference this object")
        }
        definition.isActive = false
        try await definition.save(on: req.db)
        // A deactivated object stops being queried, so its indexes are dead weight.
        try await RecordIndexService(db: req.db, logger: req.logger)
            .sync(schema: definition.objectSchema, isActive: false)
        await req.audit(AuditAction.objectDeleted, target: "object", targetID: definition.apiName)
        return .noContent
    }

    struct FormulaCheck: Content {
        let expression: String
        let objectApiName: String
        /// Formula fields may read through lookups; validation rules may not.
        let allowRelationships: Bool?
        /// Set when checking a formula field, so it cannot reference itself.
        let fieldApiName: String?
    }

    struct FormulaCheckResult: Content {
        let valid: Bool
        let error: String?
        let sample: JSONValue?
    }

    /// Compiles an expression against the object's fields so the admin UI can
    /// show errors before the rule is saved.
    func validateFormula(req: Request) async throws -> FormulaCheckResult {
        let ctx = try req.requireAuth()
        let check = try req.content.decode(FormulaCheck.self)
        let schema = try await req.metadata.schema(check.objectApiName)
        let others = try await req.metadata.allSchemas().filter { $0.apiName != schema.apiName }
        do {
            let value = try FormulaChecker.check(
                check.expression,
                schema: schema,
                schemas: SchemaValidator.schemaGraph(schema, others: others),
                allowRelationships: check.allowRelationships ?? false,
                excluding: check.fieldApiName,
                variables: FormulaSupport.userVariables(ctx)
            )
            return FormulaCheckResult(valid: true, error: nil, sample: value)
        } catch let abort as AbortError {
            return FormulaCheckResult(valid: false, error: abort.reason, sample: nil)
        } catch let error as FormulaError {
            return FormulaCheckResult(valid: false, error: error.description, sample: nil)
        } catch {
            return FormulaCheckResult(valid: false, error: "\(error)", sample: nil)
        }
    }

    /// Rebuilds this object's indexes. Useful after a restore, or if a build
    /// failed while the schema was being saved.
    func reindex(req: Request) async throws -> RecordIndexService.Report {
        let definition = try await find(req: req)
        return try await RecordIndexService(db: req.db, logger: req.logger)
            .sync(schema: definition.objectSchema, isActive: definition.isActive)
    }

    private func find(req: Request) async throws -> ObjectDefinition {
        let apiName = try req.parameters.require("object")
        guard let definition = try await ObjectDefinition.query(on: req.db).filter(\.$apiName == apiName).first() else {
            throw Abort(.notFound, reason: "Unknown object '\(apiName)'")
        }
        return definition
    }
}

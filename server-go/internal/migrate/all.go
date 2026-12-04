package migrate

import "context"

// All is every migration, in the order the Swift server ran them.
//
// ensureDefaultViews gives each existing object its default view; only
// CreateViews calls it, for databases made before views existed.
func All(ensureDefaultViews func(context.Context, *Tx) error) []Migration {
	return []Migration{
		createSchema,
		addRecordIndexes,
		addSupportingIndexes,
		createRecordCounters,
		createSearchIndex,
		createBranding,
		createViews(ensureDefaultViews),
		createDashboards,
		addEventLog,
		addAPITokens,
		addFieldHistory,
		addAuditLog,
		addAttachments,
		addDeleteBatches,
		addRecordComments,
		addEncryptionCheck,
	}
}

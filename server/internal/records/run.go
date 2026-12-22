package records

import (
	"context"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// Run answers a view: its rows, its groups, or both. A view showing only
// its groups never reads a record.
func (s *Service) Run(ctx context.Context, schema meta.ObjectSchema, query ListQuery, definition meta.ViewDef) (Page, *Summary, error) {
	if NeedsWorkingOut(schema, query, definition) {
		page, summary, err := s.workedOut(ctx, schema, query, definition, !definition.IsSummarized() || definition.ShowRows)
		if err == nil {
			err = s.FillColumns(ctx, page.Records, definition.Columns, schema)
		}
		return page, summary, err
	}
	var page Page
	var err error
	if !definition.IsSummarized() || definition.ShowRows {
		page, err = s.List(ctx, schema, query)
	} else {
		page.Total, err = s.Count(ctx, schema, query)
		page.Records, page.Page, page.PageSize = []Record{}, 1, query.PageSize
	}
	if err != nil {
		return Page{}, nil, err
	}
	if err := s.FillColumns(ctx, page.Records, definition.Columns, schema); err != nil {
		return Page{}, nil, err
	}
	if !definition.HasTotals() {
		return page, nil, nil
	}
	where := must.Get(s.Where(schema, query)) // the page above was read with it
	summary, err := s.Summarizer(schema).Run(ctx, s.DB.Read, definition, where)
	if err != nil {
		return Page{}, nil, err
	}
	if definition.IsSummarized() && definition.ShowRows {
		summary.Groups = Bucket(page.Records, summary.Groups, definition, schema)
	}
	return page, &summary, nil
}

// Readable is the view as the caller may run it: totals of fields hidden
// from them are left out, as their columns are. Grouping by a hidden field
// is still refused, since the groups themselves would show its values.
func (s *Service) Readable(schema meta.ObjectSchema, definition meta.ViewDef) meta.ViewDef {
	kept := make([]meta.ViewAggregate, 0, len(definition.Aggregates))
	for _, aggregate := range definition.Aggregates {
		if aggregate.Field == nil || s.Caller.FieldAccess(schema.APIName, *aggregate.Field) != meta.FieldHidden {
			kept = append(kept, aggregate)
		}
	}
	definition.Aggregates = kept
	return definition
}

// Summarizer is the summarizer for the object, as the caller.
func (s *Service) Summarizer(schema meta.ObjectSchema) Summarizer {
	return Summarizer{Schema: schema, Caller: s.Caller, Query: Query{Schema: schema, Dialect: s.dialect()}}
}

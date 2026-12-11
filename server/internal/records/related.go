package records

import (
	"context"
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Resolver reads values through lookups for formulas such as
// account.owner.name.
//
// Every record's paths advance one hop together, so a page of 50 records
// costs one query per referenced object per hop, not one per record. Access
// is checked at every hop: a record the caller cannot see, or a field their
// profile hides, gives null, so a formula is never a way around permissions.
type Resolver struct {
	DB      sqlq.Querier
	Flavor  db.Flavor
	Cipher  *cipher.Cipher
	Caller  *auth.Context
	Schemas map[string]meta.ObjectSchema
	// Viewer, when set, is the person the values are worked out for while
	// Caller reads with more access. Each path that passed through a record
	// Viewer may not see is added to Unseen.
	Viewer *auth.Context
	Unseen map[string]bool
}

type step struct {
	recordID, path string
	segments       []string
	index          int
	object         string
	data           meta.Data
}

// Resolve gives, for each record id, the value at each path. A path that
// could not be followed is absent, which formulas read as null. data must
// already be opened.
func (r Resolver) Resolve(ctx context.Context, paths []string, schema meta.ObjectSchema, records []Stored) (map[string]map[string]any, error) {
	results := map[string]map[string]any{}
	if len(paths) == 0 || len(records) == 0 {
		return results, nil
	}
	var frontier []step
	for _, record := range records {
		for _, path := range paths {
			frontier = append(frontier, step{recordID: record.ID, path: path,
				segments: strings.Split(path, "."), object: schema.APIName, data: record.Data})
		}
	}

	for hop := 0; len(frontier) > 0 && hop <= formula.MaxHops; hop++ {
		type staged struct {
			step       step
			object, id string
		}
		var waiting []staged
		needed := map[string]map[string]bool{}

		for _, s := range frontier {
			current, ok := r.Schemas[s.object]
			if !ok {
				continue
			}
			segment := s.segments[s.index]
			field, ok := current.Field(segment)
			if !ok || r.Caller.FieldAccess(current.APIName, segment) == meta.FieldHidden {
				continue
			}
			if s.index == len(s.segments)-1 {
				if results[s.recordID] == nil {
					results[s.recordID] = map[string]any{}
				}
				results[s.recordID][s.path] = s.data[segment]
				continue
			}
			if field.Type != meta.TypeReference || field.ReferenceTo == nil {
				continue
			}
			target := *field.ReferenceTo
			id, _ := s.data[segment].(string)
			if _, known := r.Schemas[target]; !known || id == "" || !r.Caller.Object(target).Read {
				continue
			}
			id = strings.ToUpper(id)
			if needed[target] == nil {
				needed[target] = map[string]bool{}
			}
			needed[target][id] = true
			waiting = append(waiting, staged{s, target, id})
		}
		if len(waiting) == 0 {
			break
		}

		fetched := map[string]map[string]Stored{}
		for object, idSet := range needed {
			ids := make([]string, 0, len(idSet))
			for id := range idSet {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			rows, err := liveByIDs(ctx, r.DB, r.Flavor, object, ids)
			if err != nil {
				return nil, err
			}
			fetched[object] = map[string]Stored{}
			for _, row := range rows {
				fetched[object][row.ID] = row
			}
		}

		var next []step
		for _, w := range waiting {
			row, ok := fetched[w.object][w.id]
			target := r.Schemas[w.object]
			if !ok || !Visible(r.Caller, target, row.OwnerID) {
				continue
			}
			if r.Viewer != nil && r.Unseen != nil && !Visible(r.Viewer, target, row.OwnerID) {
				r.Unseen[w.step.path] = true
			}
			s := w.step
			s.index++
			s.object = w.object
			s.data = r.Cipher.OpenRecord(row.Data, target)
			next = append(next, s)
		}
		frontier = next
	}
	return results, nil
}

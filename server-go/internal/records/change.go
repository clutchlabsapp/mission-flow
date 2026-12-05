package records

import (
	"reflect"
	"sort"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

// ChangeKind is what happened to a record.
type ChangeKind string

const (
	Created ChangeKind = "created"
	Updated ChangeKind = "updated"
	Deleted ChangeKind = "deleted"
)

// Change is one record write, worked out once and written to every log in
// the record's own transaction, so the event feed and the audit trail can
// never disagree.
type Change struct {
	Kind     ChangeKind
	Object   string
	RecordID string
	Actor    auth.Actor
	// OwnerID is the owner at the time, so a feed consumer on a private
	// object can be held to the same visibility as a user.
	OwnerID *string
	// OwnerMoved is true when an update reassigned the record, from
	// PriorOwnerID to OwnerID.
	OwnerMoved   bool
	PriorOwnerID *string
	// Data is the record after the write; for a delete, its final state.
	Data meta.Data
	// Prior holds the old values of the fields that changed, on updates.
	Prior meta.Data
}

// NewUpdate is the change an update made, or nil when it changed nothing,
// so a save that alters nothing logs nothing. A reassignment counts even
// when no field moved.
func NewUpdate(object, recordID string, actor auth.Actor, ownerID, priorOwnerID *string, before, after meta.Data) *Change {
	changed := ChangedKeys(before, after)
	moved := !sameID(ownerID, priorOwnerID)
	if len(changed) == 0 && !moved {
		return nil
	}
	prior := meta.Data{}
	for _, key := range changed {
		prior[key] = before[key]
	}
	return &Change{Kind: Updated, Object: object, RecordID: recordID, Actor: actor,
		OwnerID: ownerID, OwnerMoved: moved, PriorOwnerID: priorOwnerID, Data: after, Prior: prior}
}

// ChangedKeys are the keys whose value differs, sorted. A missing key and
// a null both mean "no value", so they are the same.
func ChangedKeys(before, after meta.Data) []string {
	var keys []string
	seen := map[string]bool{}
	for _, data := range []meta.Data{before, after} {
		for key := range data {
			if !seen[key] {
				seen[key] = true
				if !reflect.DeepEqual(before[key], after[key]) {
					keys = append(keys, key)
				}
			}
		}
	}
	sort.Strings(keys)
	return keys
}

func sameID(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

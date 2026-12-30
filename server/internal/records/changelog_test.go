package records

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestChangedKeysTreatsMissingAsNull(t *testing.T) {
	got := ChangedKeys(meta.Data{"a": 1.0, "b": nil, "c": []any{"x"}}, meta.Data{"a": 2.0, "c": []any{"x"}, "d": "new"})
	if !reflect.DeepEqual(got, []string{"a", "d"}) {
		t.Errorf("changed = %v", got)
	}
}

func TestNewUpdateIsNilWhenNothingChanged(t *testing.T) {
	a, b := "A", "B"
	actor := auth.Actor{Kind: auth.ActorUser, ID: &a}
	if NewUpdate("o", "R", actor, &a, &a, meta.Data{"x": 1.0}, meta.Data{"x": 1.0}) != nil {
		t.Error("a save that changed nothing produced a change")
	}
	change := NewUpdate("o", "R", actor, &b, &a, meta.Data{"x": 1.0}, meta.Data{"x": 1.0})
	if change == nil || !change.OwnerMoved || len(change.Prior) != 0 {
		t.Errorf("reassignment = %+v", change)
	}
	if change := NewUpdate("o", "R", actor, &a, nil, nil, nil); change == nil || !change.OwnerMoved {
		t.Error("gaining an owner is a move")
	}
}

var logged = meta.ObjectSchema{APIName: "note", Fields: []meta.FieldDef{
	{APIName: "title", Type: meta.TypeText},
	{APIName: "pin", Type: meta.TypeText, Encrypted: true},
	{APIName: "scratch", Type: meta.TypeText, TrackHistory: ptr(false)},
}}

type historyRow struct {
	Type  string
	Field *string
	Delta map[string]any
	Kind  string
	Actor *string
}

func readHistory(t *testing.T, d *db.DB) []historyRow {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(),
		`SELECT change_type, field_api_name, delta, actor_kind, actor_id FROM field_history ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []historyRow
	for rows.Next() {
		var r historyRow
		var raw []byte
		var actor db.NullID
		if err := rows.Scan(&r.Type, &r.Field, &raw, &r.Kind, &actor); err != nil {
			t.Fatal(err)
		}
		r.Actor = actor.Ptr()
		json.Unmarshal(raw, &r.Delta)
		out = append(out, r)
	}
	return out
}

func TestChangeLogWritesTheFeedAndTheHistory(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	log := ChangeLog{DB: d.Write, Flavor: d.Flavor, Cipher: testCipher, Schema: logged}
	user, other := "0F8FAD5B-D9CB-469F-A165-70867728950E", "7C9E6679-7425-40DE-944B-E07FC1F90AE7"
	actor := auth.Actor{Kind: auth.ActorUser, ID: &user}
	record := db.NewID()

	steps := []*Change{
		{Kind: Created, Object: "note", RecordID: record, Actor: actor, OwnerID: &user,
			Data: meta.Data{"title": "Hi", "pin": "1234", "scratch": "s", "blank": ""}},
		NewUpdate("note", record, actor, &other, &user,
			meta.Data{"title": "Hi", "pin": "1234", "scratch": "s"},
			meta.Data{"title": "Bye", "pin": "1234", "scratch": "t"}),
		nil,
		{Kind: Deleted, Object: "note", RecordID: record, Actor: auth.Actor{Kind: auth.ActorSystem}, Data: meta.Data{"title": "Bye"}},
	}
	for _, change := range steps {
		if err := log.Record(ctx, change); err != nil {
			t.Fatal(err)
		}
	}

	var events int
	var data string
	d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM events`).Scan(&events)
	d.Read.QueryRowContext(ctx, `SELECT data FROM events WHERE type = 'created'`).Scan(&data)
	if events != 3 {
		t.Errorf("events = %d", events)
	}
	if strings.Contains(data, "1234") || !strings.Contains(data, cipher.Prefix) {
		t.Errorf("event data was not sealed: %s", data)
	}

	history := readHistory(t, d)
	if len(history) != 4 {
		t.Fatalf("history = %+v", history)
	}
	created := history[0]
	if created.Type != "created" || created.Kind != "user" || *created.Actor != user {
		t.Errorf("created = %+v", created)
	}
	snapshot := created.Delta["new"].(map[string]any)
	if snapshot["title"] != "Hi" || snapshot["scratch"] != nil || snapshot["blank"] != nil ||
		!strings.HasPrefix(snapshot["pin"].(string), cipher.Prefix) {
		t.Errorf("snapshot = %v", snapshot)
	}
	if u := history[1]; u.Type != "updated" || *u.Field != "title" || u.Delta["old"] != "Hi" || u.Delta["new"] != "Bye" {
		t.Errorf("update = %+v", u)
	}
	if o := history[2]; o.Type != "ownerChanged" || o.Delta["old"] != user || o.Delta["new"] != other {
		t.Errorf("owner = %+v", o)
	}
	if del := history[3]; del.Type != "deleted" || del.Kind != "system" || del.Actor != nil {
		t.Errorf("delete = %+v", del)
	}
}

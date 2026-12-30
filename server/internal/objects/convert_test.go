package objects

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

var testKey = &cipher.Cipher{Current: cipher.Derive("a key that is long enough to be used")}

var everyType = []meta.FieldType{meta.TypeText, meta.TypeTextarea, meta.TypeEmail, meta.TypePhone, meta.TypeURL,
	meta.TypeNumber, meta.TypeCurrency, meta.TypePercent, meta.TypeCheckbox, meta.TypeDate, meta.TypeDatetime,
	meta.TypePicklist, meta.TypeMultipicklist, meta.TypeReference, meta.TypeFormula, meta.TypeAutoNumber,
	meta.TypeRepeat, meta.TypeRollup}

// allowed is every conversion there is. Anything else is refused.
var allowed = map[meta.FieldType][]meta.FieldType{
	meta.TypeNumber:   {meta.TypeText, meta.TypeTextarea},
	meta.TypeCurrency: {meta.TypeText, meta.TypeTextarea},
	meta.TypePercent:  {meta.TypeText, meta.TypeTextarea},
	meta.TypeDate:     {meta.TypeText, meta.TypeTextarea},
	meta.TypeDatetime: {meta.TypeText, meta.TypeTextarea},
	meta.TypeText: {meta.TypeTextarea, meta.TypeNumber, meta.TypeCurrency, meta.TypePercent, meta.TypeDate,
		meta.TypeDatetime, meta.TypePicklist},
}

// field is a field of a type that an object can be saved with.
func fieldOf(kind meta.FieldType) meta.FieldDef {
	f := meta.FieldDef{APIName: "value", Label: "Value", Type: kind}
	switch kind {
	case meta.TypePicklist, meta.TypeMultipicklist:
		f.PicklistValues = []meta.PicklistValue{{Value: "7", Label: "Seven", Active: true}, {Value: "old", Label: "Old"}}
	case meta.TypeReference:
		f.ReferenceTo = ptr("thing")
	case meta.TypeFormula:
		f.Formula = ptr("1 + 1")
	case meta.TypeRepeat:
		f.Fields = []meta.FieldDef{{APIName: "a", Label: "A", Type: meta.TypeText}}
	case meta.TypeRollup:
		f.Rollup = &meta.RollupDef{Object: "thing", Via: "parent", Function: meta.AggCount}
	}
	return f
}

func thing(value ...meta.FieldDef) meta.ObjectSchema {
	return meta.ObjectSchema{APIName: "thing", Label: "Thing", LabelPlural: "Things", NameField: "name", SharingModel: meta.SharingPublicRead,
		Fields: append([]meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText},
			{APIName: "parent", Label: "Parent", Type: meta.TypeReference, ReferenceTo: ptr("thing")}}, value...)}
}

// put stores a record as is, whatever its values, as years of use can
// leave them, with an event and history holding the same value.
func put(t *testing.T, d *db.DB, name string, value any, deleted bool) string {
	t.Helper()
	id := db.NewID()
	data := map[string]any{"name": name}
	if value != nil {
		data["value"] = value
	}
	raw, _ := json.Marshal(data)
	delta, _ := json.Marshal(map[string]any{"old": nil, "new": value})
	snapshot, _ := json.Marshal(map[string]any{"new": data})
	now := d.Time(time.Now())
	var gone any
	if deleted {
		gone = now
	}
	run := func(query string, args ...any) {
		t.Helper()
		if _, err := d.Write.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	run(`INSERT INTO records (id, object_api_name, data, created_at, updated_at, deleted_at) VALUES ($1, 'thing', $2, $3, $3, $4)`,
		d.ID(id), string(raw), now, gone)
	run(`INSERT INTO events (occurred_at, object_api_name, type, record_id, actor_kind, data, prior) VALUES ($1, 'thing', 'updated', $2, 'user', $3, $3)`,
		now, d.ID(id), string(raw))
	run(`INSERT INTO field_history (changed_at, object_api_name, record_id, change_type, field_api_name, delta, actor_kind) VALUES ($1, 'thing', $2, 'updated', 'value', $3, 'user')`,
		now, d.ID(id), string(delta))
	run(`INSERT INTO field_history (changed_at, object_api_name, record_id, change_type, delta, actor_kind) VALUES ($1, 'thing', $2, 'created', $3, 'user')`,
		now, d.ID(id), string(snapshot))
	return id
}

// copies is every place the record's value is kept, by where it is.
func copies(t *testing.T, d *db.DB, id string) map[string]any {
	t.Helper()
	read := func(query string) map[string]any {
		var raw []byte
		if err := d.Read.QueryRow(query, d.ID(id)).Scan(&raw); err != nil {
			t.Fatal(query, err)
		}
		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	snapshot, _ := read(`SELECT delta FROM field_history WHERE record_id = $1 AND field_api_name IS NULL`)["new"].(map[string]any)
	return map[string]any{
		"record":   read(`SELECT data FROM records WHERE id = $1`)["value"],
		"event":    read(`SELECT data FROM events WHERE record_id = $1`)["value"],
		"prior":    read(`SELECT prior FROM events WHERE record_id = $1`)["value"],
		"history":  read(`SELECT delta FROM field_history WHERE record_id = $1 AND field_api_name IS NOT NULL`)["new"],
		"snapshot": snapshot["value"],
	}
}

func thingAdmin(t *testing.T, value ...meta.FieldDef) (Admin, *db.DB) {
	t.Helper()
	d := migrated(t)
	a := Admin{DB: d, Cipher: testKey, Log: quiet}
	if err := a.Create(context.Background(), thing(value...)); err != nil {
		t.Fatal(err)
	}
	return a, d
}

func engine(a Admin) Encryption {
	return Encryption{DB: a.DB.Read, Flavor: a.DB.Flavor, Cipher: a.Cipher}
}

// Every pair of types either converts or is refused, as listed, and a
// refusal leaves the object and its values as they were.
func TestEveryPairOfTypesConvertsOrIsRefused(t *testing.T) {
	ctx := context.Background()
	for _, from := range everyType {
		for _, to := range everyType {
			if from == to {
				continue
			}
			want := false
			for _, kind := range allowed[from] {
				want = want || kind == to
			}
			if Convertible(from, to) != want {
				t.Errorf("%s to %s: Convertible says %v", from, to, !want)
			}
		}
	}
	for _, from := range everyType {
		t.Run(string(from), func(t *testing.T) {
			a, d := thingAdmin(t, fieldOf(from))
			for _, to := range everyType {
				if from == to || Convertible(from, to) {
					continue
				}
				before := dump(t, d)
				if _, err := a.UpdateFromPlugin(ctx, thing(fieldOf(to))); err == nil {
					t.Errorf("%s became %s", from, to)
				}
				if dump(t, d) != before {
					t.Errorf("%s to %s was refused, but changed something", from, to)
				}
			}
			// The builder never converts, not even what an update can.
			for _, to := range allowed[from] {
				if _, err := a.Update(ctx, thing(fieldOf(to))); api.StatusOf(err) != 400 {
					t.Errorf("an administrator turned %s into %s: %v", from, to, err)
				}
			}
		})
	}
}

// dump is everything a refused change must leave alone.
func dump(t *testing.T, d *db.DB) string {
	t.Helper()
	var out strings.Builder
	for _, query := range []string{`SELECT data FROM records ORDER BY id`, `SELECT data FROM events ORDER BY id`, `SELECT prior FROM events ORDER BY id`,
		`SELECT delta FROM field_history ORDER BY id`, `SELECT schema FROM object_definitions ORDER BY api_name`,
		`SELECT definition FROM views ORDER BY id`, `SELECT definition FROM page_layouts ORDER BY id`, `SELECT definition FROM forms ORDER BY id`,
		`SELECT permissions FROM profiles ORDER BY id`, `SELECT tiles FROM dashboards ORDER BY id`} {
		rows, err := d.Read.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var raw []byte
			if err := rows.Scan(&raw); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&out, "%s\n", raw)
		}
		rows.Close()
	}
	return out.String()
}

// refused marks a value that must stop the conversion.
type refused struct{}

func TestValuesConvertExactlyOrNotAtAll(t *testing.T) {
	no := refused{}
	short := fieldOf(meta.TypeText)
	short.MaxLength = ptr(3)
	ranged := fieldOf(meta.TypeNumber)
	ranged.MinValue, ranged.MaxValue, ranged.Scale = ptr(0.0), ptr(100.0), ptr(1)
	open := fieldOf(meta.TypePicklist)
	open.RestrictedPicklist = ptr(false)
	text, long := fieldOf(meta.TypeText), fieldOf(meta.TypeTextarea)
	number, date, moment, picklist := fieldOf(meta.TypeNumber), fieldOf(meta.TypeDate), fieldOf(meta.TypeDatetime), fieldOf(meta.TypePicklist)
	type cases []struct{ value, want any }
	for _, group := range []struct {
		name  string
		to    meta.FieldDef
		cases cases
	}{
		{"to text", text, cases{{nil, nil}, {"", nil}, {7.0, "7"}, {0.0, "0"}, {-2.5, "-2.5"}, {0.1, "0.1"}, {1234567.89, "1234567.89"}, {1e15, "1000000000000000"},
			{"2026-12-22", "2026-12-22"}, {"2026-12-22T10:00:00Z", "2026-12-22T10:00:00Z"}, {true, no}, {[]any{"a"}, no}, {map[string]any{"a": 1.0}, no}}},
		{"to long text", long, cases{{"  kept as it is\n ", "  kept as it is\n "}, {"é🎁", "é🎁"}, {"", nil}, {3.0, "3"}}},
		{"to short text", short, cases{{123.0, "123"}, {1234.0, no}, {"éé🎁", "éé🎁"}}},
		{"to a number", number, cases{{nil, nil}, {"", nil}, {"   ", nil}, {"7", 7.0}, {" 7 ", 7.0}, {"-7.25", -7.25}, {"0", 0.0}, {"-0", 0.0}, {"0.50", 0.5}, {"1.10", 1.1},
			{"100000000000000000", 1e17}, {"123456789012345", 123456789012345.0}, {"1234567890123456", no}, {"0.12345678901234567", no}, {"007", no}, {"-01", no},
			{"1,000", no}, {"$5", no}, {"5%", no}, {"1e5", no}, {"0x1F", no}, {"NaN", no}, {"Infinity", no}, {"1.", no}, {".5", no}, {"+5", no}, {"1 2", no},
			{"seven", no}, {"٣", no}, {"--1", no}, {true, no}}},
		{"to a number with limits", ranged, cases{{"0", 0.0}, {"100", 100.0}, {"100.1", no}, {"-1", no}, {"5.5", 5.5}, {"5.55", no}, {"5.50", 5.5}}},
		{"to a currency", fieldOf(meta.TypeCurrency), cases{{"19.99", 19.99}, {"£5", no}}},
		{"to a percent", fieldOf(meta.TypePercent), cases{{"12.5", 12.5}, {"12.5%", no}}},
		{"to a date", date, cases{{nil, nil}, {" ", nil}, {"2026-12-22", "2026-12-22"}, {" 2026-12-22 ", "2026-12-22"}, {"2024-02-29", "2024-02-29"}, {"2026-02-29", no},
			{"2026-12-22 at noon", no}, {"2026-12-22T10:00:00Z", no}, {"12/22/2026", no}, {"2026-1-2", no}, {"soon", no}, {7.0, no}}},
		{"to a date and time", moment, cases{{"", nil}, {"2026-12-22T10:00:00Z", "2026-12-22T10:00:00Z"}, {"tomorrow", no}, {"2026-13-01T00:00:00Z", no}}},
		{"to a picklist", picklist, cases{{nil, nil}, {"", nil}, {"  ", nil}, {"7", "7"}, {"old", "old"}, {"Seven", no}, {" 7", no}, {"8", no}}},
		{"to an open picklist", open, cases{{"anything", "anything"}}},
		{"to something else", fieldOf(meta.TypeCheckbox), cases{{"true", no}}},
	} {
		for _, c := range group.cases {
			got, fits := convertValue(c.value, group.to)
			if c.want == (any)(no) {
				if fits {
					t.Errorf("%s: %#v became %#v", group.name, c.value, got)
				}
			} else if !fits || !reflect.DeepEqual(got, c.want) {
				t.Errorf("%s: %#v became %#v (%v), not %#v", group.name, c.value, got, fits, c.want)
			}
		}
	}
}

// Each conversion, end to end: every copy of the value changes with the
// object, in records and in the recycle bin, and nothing else does.
func TestConversionsReachEveryCopy(t *testing.T) {
	ctx := context.Background()
	samples := map[meta.FieldType]any{meta.TypeNumber: 12.5, meta.TypeCurrency: 12.5, meta.TypePercent: 12.5, meta.TypeDate: "2026-12-22",
		meta.TypeDatetime: "2026-12-22T10:00:00Z"}
	fromText := map[meta.FieldType]string{meta.TypeTextarea: "words", meta.TypeNumber: "7", meta.TypeCurrency: "7", meta.TypePercent: "7",
		meta.TypeDate: "2026-12-22", meta.TypeDatetime: "2026-12-22T10:00:00Z", meta.TypePicklist: "7"}
	for from, targets := range allowed {
		for _, to := range targets {
			t.Run(fmt.Sprintf("%s to %s", from, to), func(t *testing.T) {
				a, d := thingAdmin(t, fieldOf(from))
				value := samples[from]
				if from == meta.TypeText {
					value = fromText[to]
				}
				live, binned, blank := put(t, d, "Live", value, false), put(t, d, "Binned", value, true), put(t, d, "Blank", nil, false)
				var changedAt any
				d.Read.QueryRow(`SELECT updated_at FROM records WHERE id = $1`, d.ID(live)).Scan(&changedAt)
				next := fieldOf(to)
				if found, count, err := engine(a).misfits(ctx, thing(fieldOf(from)), fieldOf(from), next); err != nil || count != 0 {
					t.Fatalf("misfits = %+v, %v", found, err)
				}
				if _, err := a.UpdateFromPlugin(ctx, thing(next)); err != nil {
					t.Fatal(err)
				}
				want, _ := convertValue(value, next)
				for _, id := range []string{live, binned} {
					for where, got := range copies(t, d, id) {
						if !reflect.DeepEqual(got, want) {
							t.Errorf("%s: %#v, not %#v", where, got, want)
						}
					}
				}
				if got := copies(t, d, blank)["record"]; got != nil {
					t.Errorf("blank became %#v", got)
				}
				var changedAfter any
				d.Read.QueryRow(`SELECT updated_at FROM records WHERE id = $1`, d.ID(live)).Scan(&changedAfter)
				if !reflect.DeepEqual(changedAt, changedAfter) {
					t.Error("the record reads as changed by someone")
				}
				// It works as the new type from here on.
				s := &records.Service{DB: d, Cipher: testKey, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}
				page, err := s.List(ctx, thing(next), records.ListQuery{Filters: []meta.ViewFilter{{Field: "value", Op: meta.OpNotNull}}})
				if err != nil || page.Total != 1 {
					t.Errorf("listed %d, %v", page.Total, err)
				}
				if _, err := s.Update(ctx, thing(next), live, meta.Data{"name": "Still saves"}, nil); err != nil {
					t.Errorf("saving after: %v", err)
				}
			})
		}
	}
}

// One value that doesn't fit stops it all, and is named, wherever it is.
func TestAValueThatDoesNotFitStopsTheConversion(t *testing.T) {
	ctx := context.Background()
	for _, deleted := range []bool{false, true} {
		a, d := thingAdmin(t, fieldOf(meta.TypeText))
		put(t, d, "Good", "5", false)
		bad := put(t, d, "Bad", "five", deleted)
		found, count, err := engine(a).misfits(ctx, thing(fieldOf(meta.TypeText)), fieldOf(meta.TypeText), fieldOf(meta.TypeNumber))
		if err != nil || count != 1 || !reflect.DeepEqual(found, []Misfit{{RecordID: strings.ToUpper(bad), Name: "Bad", Value: "five", Deleted: deleted}}) {
			t.Errorf("misfits = %+v, %v", found, err)
		}
		before := dump(t, d)
		if _, err := a.UpdateFromPlugin(ctx, thing(fieldOf(meta.TypeNumber))); api.StatusOf(err) != 409 {
			t.Errorf("converted anyway: %v", err)
		}
		if dump(t, d) != before {
			t.Error("a refused conversion changed something")
		}
	}
}

// What a record once said can't be fixed, so it doesn't stop anything.
func TestOldValuesInHistoryDoNotStopAConversion(t *testing.T) {
	ctx := context.Background()
	a, d := thingAdmin(t, fieldOf(meta.TypeText))
	id := put(t, d, "Fixed since", "five", false)
	if _, err := d.Write.Exec(`UPDATE records SET data = '{"name": "Fixed since", "value": "5"}'`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.UpdateFromPlugin(ctx, thing(fieldOf(meta.TypeNumber))); err != nil {
		t.Fatal(err)
	}
	got := copies(t, d, id)
	if got["record"] != 5.0 || got["event"] != "five" || got["prior"] != "five" || got["history"] != "five" || got["snapshot"] != "five" {
		t.Errorf("copies = %+v", got)
	}
}

func TestConvertingAUniqueFieldFindsNewRepeats(t *testing.T) {
	ctx := context.Background()
	a, d := thingAdmin(t, fieldOf(meta.TypeText))
	put(t, d, "One", "1", false)
	put(t, d, "One again", "1.0", false)
	put(t, d, "In the bin", "1.00", true)
	put(t, d, "Blank", "", false)
	put(t, d, "Blank too", " ", false)
	unique := fieldOf(meta.TypeNumber)
	unique.Unique = true
	found, count, err := engine(a).misfits(ctx, thing(fieldOf(meta.TypeText)), fieldOf(meta.TypeText), unique)
	if err != nil || count != 1 || !found[0].Repeated {
		t.Errorf("misfits = %+v, %v", found, err)
	}
}

func TestEncryptedValuesConvert(t *testing.T) {
	ctx := context.Background()
	sealed := fieldOf(meta.TypeText)
	sealed.Encrypted = true
	seal := func(value any) any {
		out, err := testKey.Seal(value, "thing", "value")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	sealedLong := fieldOf(meta.TypeTextarea)
	sealedLong.Encrypted = true
	for _, c := range []struct {
		name        string
		from, to    meta.FieldDef
		value, want any
	}{
		{"sealed text to a number", sealed, fieldOf(meta.TypeNumber), seal("42"), 42.0},
		{"sealed text to long text", sealed, fieldOf(meta.TypeTextarea), seal("words"), "words"},
		{"sealed text to sealed long text", sealed, sealedLong, seal("words"), "words"},
		{"a number to sealed text", fieldOf(meta.TypeNumber), sealed, 42.0, "42"},
	} {
		a, d := thingAdmin(t, c.from)
		id := put(t, d, "A", c.value, false)
		if _, err := a.UpdateFromPlugin(ctx, thing(c.to)); err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		for where, got := range copies(t, d, id) {
			if c.to.Encrypted != (cipher.KeyID(got) != "") {
				t.Errorf("%s: %s is %v", c.name, where, got)
			}
			if opened := testKey.Open(got, "thing", "value"); opened != c.want {
				t.Errorf("%s: %s reads %#v", c.name, where, opened)
			}
		}
	}

	// A sealed value is never shown, and one no key opens stops it.
	a, d := thingAdmin(t, sealed)
	put(t, d, "Secret", seal("not a number"), false)
	found, _, err := engine(a).misfits(ctx, thing(sealed), sealed, fieldOf(meta.TypeNumber))
	if err != nil || len(found) != 1 || found[0].Value != "" || found[0].Name != "Secret" {
		t.Errorf("misfits = %+v, %v", found, err)
	}
	other := &cipher.Cipher{Current: cipher.Derive("another key, also long enough to use")}
	lost, _ := other.Seal("42", "thing", "value")
	a, d = thingAdmin(t, sealed)
	put(t, d, "Lost", lost, false)
	if _, count, err := engine(a).misfits(ctx, thing(sealed), sealed, fieldOf(meta.TypeNumber)); err != nil || count != 1 {
		t.Errorf("a value under another key: %d, %v", count, err)
	}
	before := dump(t, d)
	if _, err := a.UpdateFromPlugin(ctx, thing(fieldOf(meta.TypeNumber))); api.StatusOf(err) != 409 || dump(t, d) != before {
		t.Errorf("converted a value it can't read: %v", err)
	}
	if _, err := d.Write.Exec(`UPDATE records SET data = '{"name": "Lost"}'`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.UpdateFromPlugin(ctx, thing(fieldOf(meta.TypeNumber))); err != nil {
		t.Errorf("a value under another key in history: %v", err)
	}
}

// Tables are read a batch at a time: none are missed or done twice at the
// joins, and only so many misfits are listed.
func TestLargeTablesConvertInBatches(t *testing.T) {
	ctx := context.Background()
	for _, count := range []int{batchSize - 1, batchSize, batchSize + 1, 2*batchSize + 7} {
		a, d := thingAdmin(t, fieldOf(meta.TypeText))
		if err := d.InTx(ctx, func(d *db.DB) error {
			for i := range count {
				put(t, d, fmt.Sprint("N", i), fmt.Sprint(i+1), i%5 == 0)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := a.UpdateFromPlugin(ctx, thing(fieldOf(meta.TypeNumber))); err != nil {
			t.Fatal(err)
		}
		sum := 0.0
		rows, err := d.Read.Query(`SELECT data FROM records`)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var raw []byte
			var data map[string]any
			rows.Scan(&raw)
			json.Unmarshal(raw, &data)
			n, ok := data["value"].(float64)
			if !ok {
				t.Fatalf("missed %s", raw)
			}
			sum += n
		}
		rows.Close()
		if want := float64(count*(count+1)) / 2; sum != want {
			t.Errorf("%d records add up to %v, not %v", count, sum, want)
		}
	}
	a, d := thingAdmin(t, fieldOf(meta.TypeText))
	for i := range MisfitsShown + 5 {
		put(t, d, fmt.Sprint("N", i), "words", false)
	}
	found, count, err := engine(a).misfits(ctx, thing(fieldOf(meta.TypeText)), fieldOf(meta.TypeText), fieldOf(meta.TypeDate))
	if err != nil || len(found) != MisfitsShown || count != MisfitsShown+5 {
		t.Errorf("listed %d of %d, %v", len(found), count, err)
	}
}

// Whatever call to the database fails, partway or not, nothing is kept.
func TestReshapingIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	extra := meta.FieldDef{APIName: "extra", Label: "Extra", Type: meta.TypeText}
	a, d := thingAdmin(t, fieldOf(meta.TypeText), extra)
	for i := range 3 {
		put(t, d, fmt.Sprint("N", i), fmt.Sprint(i), i == 1)
	}
	snapshot := dbtest.Take(t, d)
	for name, work := range map[string]func(a Admin) error{
		"converting": func(a Admin) error {
			_, err := a.UpdateFromPlugin(ctx, thing(fieldOf(meta.TypeNumber), extra))
			return err
		},
		"deleting": func(a Admin) error { _, err := a.DeleteField(ctx, "thing", "value"); return err },
		"renaming": func(a Admin) error { return a.RenameField(ctx, "thing", "value", "worth") },
		"finding misfits": func(a Admin) error {
			_, _, err := engine(a).misfits(ctx, thing(fieldOf(meta.TypeText)), fieldOf(meta.TypeText), fieldOf(meta.TypeNumber))
			return err
		},
	} {
		snapshot.SweepNew(t, dbtest.SweepOptions{Name: name, MaySwallow: []string{"CREATE INDEX", "DROP INDEX", "sqlite_master"}},
			func(d *db.DB) dbtest.Outcome {
				return dbtest.Outcome{Failed: work(Admin{DB: d, Cipher: a.Cipher, Log: a.Log}) != nil}
			})
	}
}

package records

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// rollupFixture is a food bank: private shifts, each with signups people
// can add without being able to edit the shift, and each signup with the
// hours logged against it.
type rollupFixture struct {
	*fixture
	shift, signup, hours meta.ObjectSchema
}

func newRollupFixture(t *testing.T) rollupFixture {
	t.Helper()
	f := newFixture(t)
	r := rollupFixture{fixture: f}
	r.hours = f.define(t, `{"apiName":"hours","label":"Hours","labelPlural":"Hours","nameField":"note","sharingModel":"publicReadWrite","fields":[
		{"apiName":"note","label":"Note","type":"text"},
		{"apiName":"signup","label":"Signup","type":"reference","referenceTo":"signup","deleteConstraint":"cascade"},
		{"apiName":"spent","label":"Spent","type":"number"}]}`)
	r.signup = f.define(t, `{"apiName":"signup","label":"Signup","labelPlural":"Signups","nameField":"name","sharingModel":"publicReadWrite","fields":[
		{"apiName":"name","label":"Name","type":"text"},
		{"apiName":"shift","label":"Shift","type":"reference","referenceTo":"shift","deleteConstraint":"cascade"},
		{"apiName":"status","label":"Status","type":"text"},
		{"apiName":"gift","label":"Gift","type":"currency"},
		{"apiName":"on","label":"On","type":"date"},
		{"apiName":"logged","label":"Logged","type":"rollup","rollup":{"object":"hours","via":"signup","function":"sum","field":"spent","resultType":"number"}}]}`)
	r.shift = f.define(t, `{"apiName":"shift","label":"Shift","labelPlural":"Shifts","nameField":"name","sharingModel":"private","fields":[
		{"apiName":"name","label":"Name","type":"text"},
		{"apiName":"slots","label":"Slots","type":"number"},
		{"apiName":"signups","label":"Signups","type":"rollup","rollup":{"object":"signup","via":"shift","function":"count",
			"filters":[{"field":"status","op":"eq","value":"confirmed"}],"resultType":"number"}},
		{"apiName":"gifts","label":"Gifts","type":"rollup","rollup":{"object":"signup","via":"shift","function":"sum","field":"gift","resultType":"currency"}},
		{"apiName":"first","label":"First","type":"rollup","rollup":{"object":"signup","via":"shift","function":"first","field":"on","orderBy":"on","resultType":"date"}},
		{"apiName":"latest","label":"Latest","type":"rollup","rollup":{"object":"signup","via":"shift","function":"last","field":"name","orderBy":"on","resultType":"text"}},
		{"apiName":"average","label":"Average","type":"rollup","rollup":{"object":"signup","via":"shift","function":"avg","field":"gift","resultType":"currency"}},
		{"apiName":"hours","label":"Hours","type":"rollup","rollup":{"object":"signup","via":"shift","function":"sum","field":"logged","resultType":"number"}},
		{"apiName":"thisYear","label":"This year","type":"rollup","rollup":{"object":"signup","via":"shift","function":"count",
			"filters":[{"field":"on","op":"thisYear"}],"resultType":"number"}}],
		"validationRules":[{"apiName":"full","label":"Full","condition":"signups > slots","errorMessage":"The shift is full","active":true}]}`)
	return r
}

// volunteer may add and edit signups and hours but can't edit shifts, and
// can see only their own.
func (r rollupFixture) volunteer() *Service {
	full := meta.ObjectPermission{Create: true, Read: true, Edit: true, Delete: true}
	s := r.as(otherID, map[string]meta.ObjectPermission{"signup": full, "hours": full, "shift": {Read: true}})
	s.Now = func() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) }
	return s
}

func (r rollupFixture) shiftData(t *testing.T, id string) meta.Data {
	t.Helper()
	record, err := r.as(meID, map[string]meta.ObjectPermission{"shift": {Read: true}}).Get(context.Background(), r.shift, id)
	if err != nil {
		t.Fatal(err)
	}
	return record.Data
}

func (r rollupFixture) wantShift(t *testing.T, id string, want meta.Data) {
	t.Helper()
	got := r.shiftData(t, id)
	for key, value := range want {
		if meta.DisplayString(got[key]) != meta.DisplayString(value) {
			t.Errorf("%s = %v, want %v (all: %v)", key, got[key], value, got)
		}
	}
}

func TestRollupsFollowEveryChange(t *testing.T) {
	r := newRollupFixture(t)
	ctx := context.Background()
	morning := r.insert(t, "shift", meID, meta.Data{"name": "Morning", "slots": 5.0}, 10)
	evening := r.insert(t, "shift", meID, meta.Data{"name": "Evening", "slots": 5.0}, 11)
	v := r.volunteer()

	ann, err := v.Create(ctx, r.signup, meta.Data{"name": "Ann", "shift": morning, "status": "confirmed", "gift": 0.1, "on": "2026-03-02"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.Create(ctx, r.signup, meta.Data{"name": "Bob", "shift": morning, "status": "maybe", "gift": 0.2, "on": "2025-12-30"}, nil); err != nil {
		t.Fatal(err)
	}
	r.wantShift(t, morning, meta.Data{"signups": 1.0, "gifts": 0.3, "first": "2025-12-30", "average": 0.15, "thisYear": 1.0})

	// Moving Ann recounts both shifts.
	if _, err := v.Update(ctx, r.signup, ann.ID, meta.Data{"shift": evening}, nil); err != nil {
		t.Fatal(err)
	}
	r.wantShift(t, morning, meta.Data{"signups": 0.0, "gifts": 0.2, "first": "2025-12-30"})
	r.wantShift(t, evening, meta.Data{"signups": 1.0, "gifts": 0.1, "first": "2026-03-02"})

	// Hours roll up to the signup, and from there to the shift.
	if _, err := v.Create(ctx, r.hours, meta.Data{"note": "Sorting", "signup": ann.ID, "spent": 3.0}, nil); err != nil {
		t.Fatal(err)
	}
	r.wantShift(t, evening, meta.Data{"hours": 3.0})

	// Deleting Ann takes her hours too, and both come back on restore.
	if err := v.Delete(ctx, r.signup, ann.ID); err != nil {
		t.Fatal(err)
	}
	r.wantShift(t, evening, meta.Data{"signups": 0.0, "hours": 0.0, "first": nil})
	admin := r.as(meID, nil)
	admin.Caller.IsAdmin = true
	if _, err := admin.Restore(ctx, ann.ID); err != nil {
		t.Fatal(err)
	}
	r.wantShift(t, evening, meta.Data{"signups": 1.0, "hours": 3.0, "first": "2026-03-02"})
}

// The shift's rule sees the new count, and stops the signup that breaks it.
func TestAParentsRuleCanStopAChildsSave(t *testing.T) {
	r := newRollupFixture(t)
	ctx := context.Background()
	shift := r.insert(t, "shift", meID, meta.Data{"name": "Small", "slots": 1.0}, 10)
	v := r.volunteer()
	if _, err := v.Create(ctx, r.signup, meta.Data{"name": "Ann", "shift": shift, "status": "confirmed"}, nil); err != nil {
		t.Fatal(err)
	}
	_, err := v.Create(ctx, r.signup, meta.Data{"name": "Bob", "shift": shift, "status": "confirmed"}, nil)
	// The volunteer can't see someone else's private shift, so it isn't named.
	if err == nil || !strings.Contains(err.Error(), "the totals on a related Shift") || !strings.Contains(err.Error(), "The shift is full") {
		t.Fatalf("err = %v", err)
	}
	r.wantShift(t, shift, meta.Data{"signups": 1.0})
}

// An edit that touches nothing a roll-up reads leaves the parent alone,
// and one that does is logged as the system's.
func TestRollupChangesAreTheSystems(t *testing.T) {
	r := newRollupFixture(t)
	ctx := context.Background()
	shift := r.insert(t, "shift", meID, meta.Data{"name": "Morning", "slots": 5.0}, 10)
	v := r.volunteer()
	ann, err := v.Create(ctx, r.signup, meta.Data{"name": "Ann", "shift": shift, "status": "confirmed"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := func() (system, any int) {
		row := r.d.Read.QueryRow(`SELECT COUNT(*), SUM(CASE WHEN actor_kind = 'system' THEN 1 ELSE 0 END) FROM events
			WHERE object_api_name = 'shift' AND type = 'updated'`)
		if err := row.Scan(&any, &system); err != nil {
			t.Fatal(err)
		}
		return system, any
	}
	if system, all := count(); system != 1 || all != 1 {
		t.Fatalf("shift updates = %d by the system of %d", system, all)
	}
	if _, err := v.Update(ctx, r.signup, ann.ID, meta.Data{"name": "Annie"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, all := count(); all != 1 {
		t.Errorf("a rename updated the shift: %d updates", all)
	}
}

func (r rollupFixture) worker(now time.Time) RollupWorker {
	return RollupWorker{DB: r.d, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Batch: 2,
		Now: func() time.Time { return now },
		Service: func() *Service {
			s := &Service{DB: r.d, Cipher: testCipher, Caller: &auth.Context{Name: "MissionFlow", IsAdmin: true}}
			s.Now = func() time.Time { return now }
			return s
		}}
}

// A new roll-up is worked out for every record in the background, a few
// at a time, and a record whose rule refuses its value is reported and
// keeps the old one.
func TestTheWorkerFillsInEveryRecord(t *testing.T) {
	r := newRollupFixture(t)
	ctx := context.Background()
	var shifts []string
	for i, slots := range []float64{5, 5, 0, 5, 5} {
		id := r.insert(t, "shift", meID, meta.Data{"name": fmt.Sprintf("Shift %d", i), "slots": slots}, 10+i)
		r.insert(t, "signup", otherID, meta.Data{"name": "Ann", "shift": id, "status": "confirmed", "on": "2026-05-01"}, 20+i)
		shifts = append(shifts, id)
	}
	w := r.worker(time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC))
	if err := QueueRecount(ctx, r.d, "shift", []string{"signups"}); err != nil {
		t.Fatal(err)
	}
	// The nightly job queues the dated roll-up too.
	if err := w.Nightly(ctx); err != nil {
		t.Fatal(err)
	}
	if err := w.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	state, err := ReadRollupState(ctx, r.d)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Pending) != 0 {
		t.Fatalf("pending = %+v", state.Pending)
	}
	if len(state.Problems) != 1 || state.Problems[0].Name != "Shift 2" || !strings.Contains(state.Problems[0].Message, "The shift is full") {
		t.Fatalf("problems = %+v", state.Problems)
	}
	for i, id := range shifts {
		data := r.shiftData(t, id)
		want := 1.0
		if i == 2 {
			if data["signups"] != nil {
				t.Errorf("the full shift was saved anyway: %v", data)
			}
			continue
		}
		if data["signups"] != want || data["thisYear"] != want {
			t.Errorf("shift %d = %v", i, data)
		}
	}

	// Raising the slots and recalculating clears the problem.
	exec(t, r.d, `UPDATE records SET data = $1 WHERE id = $2`, `{"name":"Shift 2","slots":3}`, shifts[2])
	if err := QueueRecount(ctx, r.d, "shift", []string{"signups"}); err != nil {
		t.Fatal(err)
	}
	if err := w.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if state, _ := ReadRollupState(ctx, r.d); len(state.Problems) != 0 || len(state.Pending) != 0 {
		t.Errorf("state = %+v", state)
	}
	r.wantShift(t, shifts[2], meta.Data{"signups": 1.0})

	// Next year, the nightly recount takes this year's signups off.
	next := r.worker(time.Date(2027, 1, 1, 0, 5, 0, 0, time.UTC))
	if err := next.Nightly(ctx); err != nil {
		t.Fatal(err)
	}
	if err := next.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	r.wantShift(t, shifts[0], meta.Data{"thisYear": 0.0, "signups": 1.0})
}

// A new record has nothing to count, so its counts and totals read 0 and
// its average and lowest stay blank.
func TestANewRecordsCountsStartAtZero(t *testing.T) {
	r := newRollupFixture(t)
	admin := r.as(meID, nil)
	admin.Caller.IsAdmin = true
	shift, err := admin.Create(context.Background(), r.shift, meta.Data{"name": "Night", "slots": 2.0}, nil)
	if err != nil {
		t.Fatal(err)
	}
	r.wantShift(t, shift.ID, meta.Data{"signups": 0.0, "gifts": 0.0, "hours": 0.0, "thisYear": 0.0, "first": nil, "average": nil})
}

// First and last take a field from the child with the earliest or latest
// date, pass over children with none, and follow edits and deletes.
func TestFirstAndLastFollowTheDates(t *testing.T) {
	r := newRollupFixture(t)
	ctx := context.Background()
	shift := r.insert(t, "shift", meID, meta.Data{"name": "Morning", "slots": 9.0}, 10)
	v := r.volunteer()
	add := func(name, on string) string {
		data := meta.Data{"name": name, "shift": shift, "status": "confirmed"}
		if on != "" {
			data["on"] = on
		}
		record, err := v.Create(ctx, r.signup, data, nil)
		if err != nil {
			t.Fatal(err)
		}
		return record.ID
	}
	add("Ann", "2026-03-02")
	bob := add("Bob", "2026-05-20")
	add("Cy", "")
	r.wantShift(t, shift, meta.Data{"first": "2026-03-02", "latest": "Bob"})

	if _, err := v.Update(ctx, r.signup, bob, meta.Data{"on": "2026-01-15"}, nil); err != nil {
		t.Fatal(err)
	}
	r.wantShift(t, shift, meta.Data{"first": "2026-01-15", "latest": "Ann"})

	if err := v.Delete(ctx, r.signup, bob); err != nil {
		t.Fatal(err)
	}
	r.wantShift(t, shift, meta.Data{"first": "2026-03-02", "latest": "Ann"})
}

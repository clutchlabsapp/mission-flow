package records

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Whatever call to the database fails, an action on records says so and
// changes nothing.
func TestActionsOnRecordsAreAllOrNothing(t *testing.T) {
	r := newRollupFixture(t)
	ctx := context.Background()
	ticket := r.define(t, `{"apiName":"ticket","label":"Ticket","labelPlural":"Tickets","nameField":"number","sharingModel":"private","fields":[
		{"apiName":"number","label":"Number","type":"autoNumber","defaultValue":"T-{0}"},
		{"apiName":"code","label":"Code","type":"text","unique":true},
		{"apiName":"secret","label":"Secret","type":"text","encrypted":true},
		{"apiName":"account","label":"Account","type":"reference","referenceTo":"account","deleteConstraint":"setNull"},
		{"apiName":"accountName","label":"Account name","type":"formula","formula":"account.name","formulaReturnType":"text"}],
		"validationRules":[{"apiName":"no","label":"No","condition":"account.tier == \"closed\"","errorMessage":"Closed","active":true}],
		"accessRules":[{"apiName":"open","label":"Open","groups":["`+otherID+`"],"access":"read","filters":[{"field":"code","op":"notNull"}],"active":true}]}`)
	r.define(t, `{"apiName":"shiftNote","label":"Shift note","labelPlural":"Shift notes","nameField":"text","sharingModel":"publicReadWrite","fields":[
		{"apiName":"text","label":"Text","type":"text"},
		{"apiName":"shift","label":"Shift","type":"reference","referenceTo":"shift"}]}`)
	visit := r.define(t, `{"apiName":"visit","label":"Visit","labelPlural":"Visits","nameField":"note","sharingModel":"publicReadWrite","fields":[
		{"apiName":"note","label":"Note","type":"text"},{"apiName":"on","label":"On","type":"date"},
		{"apiName":"place","label":"Place","type":"reference","referenceTo":"place","deleteConstraint":"setNull"},
		{"apiName":"contact","label":"Contact","type":"reference","referenceTo":"contact"},
		{"apiName":"guide","label":"Guide","type":"reference","referenceTo":"place"}]}`)
	place := r.define(t, `{"apiName":"place","label":"Place","labelPlural":"Places","nameField":"name","sharingModel":"publicReadWrite","fields":[
		{"apiName":"name","label":"Name","type":"text"},{"apiName":"account","label":"Account","type":"reference","referenceTo":"account"},
		{"apiName":"latest","label":"Latest","type":"rollup","rollup":{"object":"visit","via":"guide","function":"max","field":"on",
			"filters":[{"field":"place","op":"notNull"}],"resultType":"date"}}],
		"validationRules":[{"apiName":"no","label":"No","condition":"account.name == \"closed\"","errorMessage":"Closed","active":true}]}`)
	memo := r.define(t, `{"apiName":"memo","label":"Memo","labelPlural":"Memos","nameField":"text","sharingModel":"publicReadWrite","fields":[
		{"apiName":"text","label":"Text","type":"text"}]}`)
	note := r.insert(t, "memo", meID, meta.Data{"text": "Read me"}, 7)
	account, contact := r.schemas["account"], r.schemas["contact"]
	park := r.insert(t, "place", meID, meta.Data{"name": "Park", "account": r.theirs}, 8)
	guided := r.insert(t, "place", meID, meta.Data{"name": "Trail", "account": r.theirs}, 8)
	r.insert(t, "visit", meID, meta.Data{"note": "v", "on": "2026-02-03", "place": park, "guide": guided, "contact": r.toMine}, 9)
	shift := r.insert(t, "shift", meID, meta.Data{"name": "Morning", "slots": 5.0}, 10)
	signup := r.insert(t, "signup", meID, meta.Data{"name": "Ann", "shift": shift, "status": "confirmed", "gift": 5.0, "on": "2026-05-01"}, 11)
	r.insert(t, "hours", meID, meta.Data{"note": "x", "signup": signup, "spent": 2.0}, 12)
	held := r.insert(t, "ticket", meID, meta.Data{"number": "T-0", "code": "a", "secret": "s", "account": r.mine}, 13)
	r.insert(t, "shiftNote", meID, meta.Data{"text": "Bring gloves", "shift": shift}, 14)

	admin := func(d *db.DB) *Service {
		return &Service{DB: d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, Name: "Me", IsAdmin: true}}
	}
	user := func(d *db.DB) *Service {
		full := meta.ObjectPermission{Create: true, Read: true, Edit: true, Delete: true}
		return &Service{DB: d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, Name: "Me", Permissions: meta.PermissionSet{
			Objects: map[string]meta.ObjectPermission{"account": full, "contact": full, "ticket": full, "signup": full, "shift": full}}}}
	}
	s := admin(r.d)
	for _, object := range []meta.ObjectSchema{account, contact, ticket} {
		if err := (SearchIndex{Flavor: r.d.Flavor}).Rebuild(ctx, r.d.Write, object); err != nil {
			t.Fatal(err)
		}
	}
	mention := "See @[x](contact/" + r.toMine + ") and @[y](ticket/" + held + ")"
	for _, body := range []string{mention, "plain"} {
		if _, err := s.PostComment(ctx, account, r.mine, body); err != nil {
			t.Fatal(err)
		}
	}
	posted, err := s.PostComment(ctx, contact, r.toMine, "See @[x](memo/"+note+")")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(ctx, ticket, held, meta.Data{"code": "a2", "account": r.theirs}, ptr(otherID)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(ctx, ticket, held, meta.Data{"code": "a", "account": r.mine}, ptr(meID)); err != nil {
		t.Fatal(err)
	}
	file, err := s.Attach(ctx, account, r.mine, pdf("report"))
	if err != nil {
		t.Fatal(err)
	}
	binned := func(object meta.ObjectSchema, id string) string {
		t.Helper()
		if err := s.Delete(ctx, object, id); err != nil {
			t.Fatal(err)
		}
		var batch db.NullID
		if err := r.d.Read.QueryRow(`SELECT delete_batch FROM records WHERE id = $1`, r.d.ID(id)).Scan(&batch); err != nil {
			t.Fatal(err)
		}
		return batch.ID
	}
	goneShift := r.insert(t, "shift", meID, meta.Data{"name": "Evening", "slots": 5.0}, 20)
	r.insert(t, "signup", meID, meta.Data{"name": "Bob", "shift": goneShift, "status": "confirmed", "on": "2026-05-01"}, 21)
	goneSignup := r.insert(t, "signup", meID, meta.Data{"name": "Cat", "shift": shift, "status": "confirmed", "on": "2026-05-02"}, 22)
	goneTicket := r.insert(t, "ticket", meID, meta.Data{"number": "T-9", "code": "gone"}, 23)
	goneAccount := r.insert(t, "account", meID, meta.Data{"name": "Gone"}, 24)
	if _, err := s.Attach(ctx, account, goneAccount, pdf("gone")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PostComment(ctx, account, goneAccount, mention); err != nil {
		t.Fatal(err)
	}
	batches := map[string]string{"a shift": binned(r.shift, goneShift), "a signup": binned(r.signup, goneSignup),
		"a ticket": binned(ticket, goneTicket), "an account": binned(account, goneAccount)}

	work := map[string]func(d *db.DB) error{
		"creating with roll-ups and an owner": func(d *db.DB) error {
			_, err := admin(d).Create(ctx, r.signup, meta.Data{"name": "Dan", "shift": shift, "status": "confirmed", "gift": 1.0, "on": "2026-05-03"}, ptr(otherID))
			return err
		},
		"creating with a rule that reads a lookup": func(d *db.DB) error {
			_, err := user(d).Create(ctx, ticket, meta.Data{"code": "b", "secret": "s", "account": r.mine}, nil)
			return err
		},
		"moving to another parent": func(d *db.DB) error {
			_, err := admin(d).Update(ctx, r.signup, signup, meta.Data{"shift": nil, "gift": 9.0}, ptr(otherID))
			return err
		},
		"updating with a rule that reads a lookup": func(d *db.DB) error {
			_, err := user(d).Update(ctx, ticket, held, meta.Data{"code": "c"}, nil)
			return err
		},
		"deleting with what hangs off it": func(d *db.DB) error { return admin(d).Delete(ctx, account, r.mine) },
		"deleting a counted record":       func(d *db.DB) error { return admin(d).Delete(ctx, r.signup, signup) },
		"deleting a parent":               func(d *db.DB) error { return admin(d).Delete(ctx, r.shift, shift) },
		"erasing an object": func(d *db.DB) error {
			return d.InTx(ctx, func(d *db.DB) error {
				_, err := EraseObject(ctx, d.Write, d.Flavor, "account")
				return err
			})
		},
		"rebuilding the search index": func(d *db.DB) error {
			return d.InTx(ctx, func(d *db.DB) error { return SearchIndex{Flavor: d.Flavor}.Rebuild(ctx, d.Write, account) })
		},
		"commenting": func(d *db.DB) error {
			_, err := user(d).PostComment(ctx, account, r.mine, mention)
			return err
		},
		"reading comments": func(d *db.DB) error {
			if _, err := user(d).Comments(ctx, contact, r.toMine); err != nil {
				return err
			}
			_, err := user(d).Comments(ctx, account, r.mine)
			return err
		},
		"reading comments that mention a record": func(d *db.DB) error { _, err := admin(d).Comments(ctx, memo, note); return err },
		"deleting a comment":                     func(d *db.DB) error { return admin(d).DeleteComment(ctx, contact, r.toMine, posted.ID) },
		"attaching": func(d *db.DB) error {
			_, err := user(d).Attach(ctx, account, r.mine, pdf("another"))
			return err
		},
		"detaching": func(d *db.DB) error {
			_, err := user(d).Detach(ctx, account, r.mine, file.Attachment.ID)
			return err
		},
		"reading files": func(d *db.DB) error {
			if _, err := user(d).Attachments(ctx, account, r.mine); err != nil {
				return err
			}
			_, err := user(d).File(ctx, file.Attachment.FileID)
			return err
		},
		"searching everything": func(d *db.DB) error {
			if _, err := user(d).SearchAll(ctx, "Acme"); err != nil {
				return err
			}
			_, err := user(d).SearchAll(ctx, held)
			return err
		},
		"clearing a lookup something counts by": func(d *db.DB) error { return admin(d).Delete(ctx, place, park) },
		"counting a new date": func(d *db.DB) error {
			_, err := admin(d).Create(ctx, visit, meta.Data{"note": "w", "on": "2026-03-03", "place": park, "guide": guided}, nil)
			return err
		},
		"a list naming records with formulas": func(d *db.DB) error {
			_, err := admin(d).List(ctx, visit, ListQuery{})
			return err
		},
		"history":                 func(d *db.DB) error { _, err := user(d).History(ctx, ticket, held, 1, 50); return err },
		"searching for a contact": func(d *db.DB) error { _, err := user(d).SearchAll(ctx, "Ann"); return err },
		"the recycle bin":         func(d *db.DB) error { _, err := admin(d).RecycleBin(ctx, "", 1, 50); return err },
		"a list": func(d *db.DB) error {
			_, _, err := user(d).Run(ctx, ticket, ListQuery{}, meta.ViewDef{Columns: []string{"code", "account.name", "account.parent.name"}})
			if err == nil {
				err = user(d).FillColumns(ctx, []Record{{ID: held, Data: meta.Data{"account": r.mine}}}, []string{"account.name"}, ticket)
			}
			return err
		},
		"totals": func(d *db.DB) error {
			_, summary, err := user(d).Run(ctx, contact, ListQuery{}, meta.ViewDef{SummarizeBy: []string{"account"},
				Aggregates: []meta.ViewAggregate{{Function: meta.AggCount}}, ShowRows: true})
			if err == nil {
				_, err = user(d).GroupLabels(ctx, contact, []string{"account"}, summary)
			}
			return err
		},
		"totals without rows": func(d *db.DB) error {
			_, _, err := user(d).Run(ctx, contact, ListQuery{}, meta.ViewDef{SummarizeBy: []string{"account"}, Aggregates: []meta.ViewAggregate{{Function: meta.AggCount}}})
			return err
		},
		"a list filtered by a formula": func(d *db.DB) error {
			_, _, err := user(d).Run(ctx, contact, ListQuery{Filters: []meta.ViewFilter{{Field: "accountName", Op: meta.OpEq, Value: "Acme"},
				{Field: "name", Op: meta.OpNotNull}}, FilterLogic: "1 OR 2"}, meta.ViewDef{SummarizeBy: []string{"accountName"}, Aggregates: []meta.ViewAggregate{{Function: meta.AggCount}}, ShowRows: true})
			return err
		},
	}
	for name, batch := range batches {
		work["restoring "+name] = func(d *db.DB) error { _, err := admin(d).Restore(ctx, batch); return err }
		work["purging "+name] = func(d *db.DB) error { _, err := admin(d).Purge(ctx, batch); return err }
	}
	snapshot := dbtest.Take(t, r.d)
	for name, do := range work {
		snapshot.SweepNew(t, dbtest.SweepOptions{Name: name}, func(d *db.DB) dbtest.Outcome {
			return dbtest.Outcome{Failed: do(d) != nil}
		})
	}
}

// Without the key, a record with an encrypted field can't be saved, by an
// edit, a delete, or a total from another record.
func TestWithoutTheKeyNothingEncryptedIsWritten(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	box := f.define(t, `{"apiName":"box","label":"Box","labelPlural":"Boxes","nameField":"name","sharingModel":"publicReadWrite","fields":[
		{"apiName":"name","label":"Name","type":"text"},{"apiName":"code","label":"Code","type":"text","encrypted":true},
		{"apiName":"items","label":"Items","type":"rollup","rollup":{"object":"item","via":"box","function":"count","resultType":"number"}}]}`)
	item := f.define(t, `{"apiName":"item","label":"Item","labelPlural":"Items","nameField":"name","sharingModel":"publicReadWrite","fields":[
		{"apiName":"name","label":"Name","type":"text"},{"apiName":"box","label":"Box","type":"reference","referenceTo":"box"}]}`)
	// Saved in the open, as it would be before the field was encrypted.
	id := db.NewID()
	exec(t, f.d, `INSERT INTO records (id, object_api_name, data, owner_id, created_at, updated_at) VALUES ($1, 'box', '{"name":"A","code":"1"}', $2, $3, $3)`,
		id, meID, f.d.Time(time.Now()))
	s := &Service{DB: f.d, Cipher: &cipher.Cipher{}, Caller: &auth.Context{UserID: meID, IsAdmin: true}}
	before := countRows(t, f, `SELECT COUNT(*) FROM events`)
	for name, do := range map[string]func() error{
		"creating": func() error { _, err := s.Create(ctx, box, meta.Data{"name": "B", "code": "2"}, nil); return err },
		"editing":  func() error { _, err := s.Update(ctx, box, id, meta.Data{"name": "B"}, nil); return err },
		"deleting": func() error { return s.Delete(ctx, box, id) },
		"counting": func() error { _, err := s.Create(ctx, item, meta.Data{"name": "x", "box": id}, nil); return err },
		"logging": func() error {
			return s.log(f.d.Write, box).Record(ctx, &Change{Kind: Updated, Object: "box", RecordID: id, Data: meta.Data{}, Prior: meta.Data{"code": "1"}})
		},
	} {
		if err := do(); api.StatusOf(err) != http.StatusServiceUnavailable {
			t.Errorf("%s: %v", name, err)
		}
	}
	if after := countRows(t, f, `SELECT COUNT(*) FROM events`); after != before {
		t.Errorf("%d changes were logged", after-before)
	}
}

// Field names go into SQL as they are, so one that isn't a plain name, which
// only a damaged object could have, is refused by everything that reads it.
func TestAFieldNameThatIsNotOneNeverReachesSQL(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	const bad = `na'me`
	raw := `{"apiName":"odd","label":"Odd","labelPlural":"Odds","nameField":"na'me","sharingModel":"private","fields":[
		{"apiName":"na'me","label":"Name","type":"text","unique":true},
		{"apiName":"tags'","label":"Tags","type":"multipicklist"},
		{"apiName":"on'","label":"On","type":"date"},
		{"apiName":"n'","label":"N","type":"number"},
		{"apiName":"yes'","label":"Yes","type":"checkbox"},
		{"apiName":"f","label":"F","type":"formula","formula":"1","formulaReturnType":"number"},
		{"apiName":"acc'ount","label":"Account","type":"reference","referenceTo":"account"}],
		"accessRules":[{"apiName":"r","label":"R","groups":["` + otherID + `"],"access":"read","filters":[{"field":"na'me","op":"eq","value":"x"}],"active":true}]}`
	odd := f.define(t, raw)
	s := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, IsAdmin: true}}
	list := func(query ListQuery) func() error {
		return func() error { _, err := s.List(ctx, odd, query); return err }
	}
	filter := func(field string, op meta.FilterOperator, value any) func() error {
		return list(ListQuery{Filters: []meta.ViewFilter{{Field: field, Op: op, Value: value}}})
	}
	formulaAnd := func(query ListQuery) func() error {
		query.Filters = append(query.Filters, meta.ViewFilter{Field: "f", Op: meta.OpEq, Value: 1.0})
		return func() error { _, _, err := s.Run(ctx, odd, query, meta.ViewDef{}); return err }
	}
	summary := func(view meta.ViewDef) func() error {
		return func() error { _, _, err := s.Run(ctx, odd, ListQuery{}, view); return err }
	}
	rollup := func(def meta.RollupDef) func() error {
		return func() error {
			_, err := s.rollupValue(ctx, f.d.Read, meta.FieldDef{APIName: "r", Type: meta.TypeRollup, Rollup: &def}, odd, f.mine)
			return err
		}
	}
	count := meta.RollupDef{Object: "odd", Via: "account", Function: meta.AggCount}
	withFilter, badVia, sum, first := count, count, count, count
	withFilter.Filters = []meta.ViewFilter{{Field: bad, Op: meta.OpEq, Value: "x"}}
	badVia.Via = "acc'ount"
	sum.Function, sum.Field = meta.AggSum, ptr("n'")
	first.Function, first.Field, first.OrderBy = meta.AggFirst, ptr(bad), ptr("on'")
	shared := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, Groups: []string{otherID},
		Permissions: meta.PermissionSet{Objects: map[string]meta.ObjectPermission{"odd": {Read: true}}}}}

	for name, do := range map[string]func() error{
		"equal":                  filter(bad, meta.OpEq, "x"),
		"blank":                  filter(bad, meta.OpIsNull, nil),
		"contains":               filter(bad, meta.OpContains, "x"),
		"one of":                 filter(bad, meta.OpIncludes, "x"),
		"has a tag":              filter("tags'", meta.OpIncludes, "x"),
		"a day":                  filter("on'", meta.OpToday, nil),
		"a number":               filter("n'", meta.OpEq, 1.0),
		"a checkbox":             filter("yes'", meta.OpEq, true),
		"an unknown id":          filter("ownerId", meta.OpIncludes, "x"),
		"sorting":                list(ListQuery{Sorts: []meta.ViewSort{{Field: bad, Direction: meta.Asc}}}),
		"beside a formula":       formulaAnd(ListQuery{Filters: []meta.ViewFilter{{Field: bad, Op: meta.OpEq, Value: "x"}}}),
		"in formula logic":       formulaAnd(ListQuery{Filters: []meta.ViewFilter{{Field: bad, Op: meta.OpEq, Value: "x"}}, FilterLogic: "1 OR 2"}),
		"sorting a formula":      formulaAnd(ListQuery{Sorts: []meta.ViewSort{{Field: bad, Direction: meta.Asc}}}),
		"a group":                summary(meta.ViewDef{SummarizeBy: []string{bad}}),
		"a total":                summary(meta.ViewDef{Aggregates: []meta.ViewAggregate{{Function: meta.AggSum, Field: ptr("n'")}}}),
		"unique":                 func() error { _, err := s.Create(ctx, odd, meta.Data{bad: "x"}, nil); return err },
		"deleting its target":    func() error { return s.Delete(ctx, f.schemas["account"], f.mine) },
		"a roll-up's lookup":     rollup(badVia),
		"a roll-up's filter":     rollup(withFilter),
		"a roll-up's field":      rollup(sum),
		"a roll-up's order":      rollup(first),
		"an access rule":         func() error { _, err := shared.List(ctx, odd, ListQuery{}); return err },
		"an access rule's count": func() error { _, err := shared.Count(ctx, odd, ListQuery{}); return err },
		"searching everything":   func() error { _, err := shared.SearchAll(ctx, "Acme"); return err },
		"clearing it":            func() error { _, err := s.dialect().WithoutKey(bad); return err },
	} {
		if err := do(); api.StatusOf(err) != http.StatusBadRequest {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A line of history that isn't what MissionFlow writes.
	exec(t, f.d, `INSERT INTO field_history (changed_at, object_api_name, record_id, change_type, delta, actor_kind) VALUES ($1, 'account', $2, 'created', '7', 'user')`,
		f.d.Time(time.Now()), f.d.ID(f.mine))
	if _, err := s.History(ctx, f.schemas["account"], f.mine, 1, 50); err == nil {
		t.Error("read a damaged line of history")
	}
	// Search leaves such a field out, and finds what else there is.
	if _, err := s.SearchAll(ctx, "Acme"); err != nil {
		t.Error(err)
	}
	if rank := s.nameRank(odd, "x"); !rank.IsEmpty() {
		t.Error("ranked by a field that can't be read")
	}
	if _, err := s.List(ctx, odd, ListQuery{Search: "ab"}); err != nil {
		t.Error(err)
	}
	if err := (SearchIndex{Flavor: f.d.Flavor}).Rebuild(ctx, f.d.Write, odd); err != nil {
		t.Error(err)
	}
}

func TestQuestionsThatMakeNoSenseAreRefused(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	account, contact := f.schemas["account"], f.schemas["contact"]
	hidden := *s
	hidden.Caller = &auth.Context{UserID: meID, Permissions: meta.PermissionSet{Objects: s.Caller.Permissions.Objects,
		Fields: map[string]meta.FieldAccess{"contact.name": meta.FieldHidden}}}
	byFormula := meta.ViewFilter{Field: "accountName", Op: meta.OpEq, Value: "Acme"}
	run := func(s *Service, query ListQuery, view meta.ViewDef) error {
		query.Filters = append(query.Filters, byFormula)
		_, _, err := s.Run(ctx, contact, query, view)
		return err
	}
	for name, err := range map[string]error{
		"no access":                 run(f.as(meID, map[string]meta.ObjectPermission{}), ListQuery{}, meta.ViewDef{}),
		"a total of text":           run(s, ListQuery{}, meta.ViewDef{Aggregates: []meta.ViewAggregate{{Function: meta.AggSum, Field: ptr("name")}}}),
		"logic with a gap":          run(s, ListQuery{FilterLogic: "1 AND 7"}, meta.ViewDef{}),
		"logic left open":           run(s, ListQuery{FilterLogic: "("}, meta.ViewDef{}),
		"a hidden filter":           run(&hidden, ListQuery{Filters: []meta.ViewFilter{{Field: "name", Op: meta.OpNotNull}}}, meta.ViewDef{}),
		"a hidden sort":             run(&hidden, ListQuery{Sorts: []meta.ViewSort{{Field: "name", Direction: meta.Asc}}}, meta.ViewDef{}),
		"a formula that isn't days": run(s, ListQuery{Filters: []meta.ViewFilter{{Field: "accountName", Op: meta.OpToday}}}, meta.ViewDef{}),
		"listing without access":    second(f.as(meID, map[string]meta.ObjectPermission{}).List(ctx, contact, ListQuery{})),
		"counting without access":   second(f.as(meID, map[string]meta.ObjectPermission{}).Count(ctx, contact, ListQuery{})),
		"listing a hidden filter":   second(hidden.List(ctx, contact, ListQuery{Filters: []meta.ViewFilter{{Field: "name", Op: meta.OpNotNull}}})),
		"listing a hidden sort":     second(hidden.List(ctx, contact, ListQuery{Sorts: []meta.ViewSort{{Field: "name", Direction: meta.Asc}}})),
		"listing with bad logic":    second(s.List(ctx, contact, ListQuery{Filters: []meta.ViewFilter{{Field: "name", Op: meta.OpNotNull}}, FilterLogic: "1 OR"})),
		"totalling text":            second(s.Summarizer(contact).Run(ctx, f.d.Read, meta.ViewDef{Aggregates: []meta.ViewAggregate{{Function: meta.AggSum, Field: ptr("name")}}}, sqlq.Text("1 = 1"))),
		"restoring":                 second(s.Restore(ctx, db.NewID())),
		"purging":                   second(s.Purge(ctx, db.NewID())),
	} {
		if err == nil {
			t.Errorf("%s was allowed", name)
		}
	}
	if _, wrong := Coerce("https://%zz", meta.FieldDef{Label: "Site", Type: meta.TypeURL}); wrong == nil {
		t.Error("took a broken address")
	}
	if found := Mentions("@[x](account/------------------------------------)"); len(found) != 0 {
		t.Errorf("found %v", found)
	}
	// A rule that can't be read counts as reading something hidden.
	broken := account
	broken.ValidationRules = []meta.ValidationRule{{APIName: "r", Label: "R", Condition: "(((", ErrorMessage: "no", Active: true}}
	v := Validator{Schema: broken, Dialect: s.dialect(), DB: f.d.Read, Cipher: testCipher, Caller: s.Caller}
	if errs, err := v.runRules(ctx, meta.Data{}, formula.User{}); err != nil || len(errs) != 1 || errs[0].Message != HiddenRuleMessage {
		t.Errorf("a broken rule: %v, %v", errs, err)
	}
	broken.ValidationRules[0].Condition = `parent.name == "x"`
	v.Schema = broken
	if _, err := v.Validate(ctx, meta.Data{"name": "A"}, nil, "", formula.User{}); err == nil {
		t.Error("checked a rule through a lookup without the other objects")
	}
}

func second[T any](_ T, err error) error { return err }

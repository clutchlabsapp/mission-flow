package records

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
)

func TestMentionsAreFoundOnce(t *testing.T) {
	id := "0f8fad5b-d9cb-469f-a165-70867728950e"
	got := Mentions("@[A](account/" + id + ") and @[B](account/" + strings.ToUpper(id) + ") @[C](1bad/" + id + ") @[](x/" + id + ")")
	if len(got) != 1 || got[0] != (Mention{"account", strings.ToUpper(id)}) {
		t.Errorf("mentions = %+v", got)
	}
	body := relabel("hi @[Fake](account/"+id+")!", got[0], "Acme ]Corp\n")
	if body != "hi @[Acme )Corp ](account/"+strings.ToUpper(id)+")!" {
		t.Errorf("relabel = %q", body)
	}
}

func TestCommentsAndMentions(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	me := f.as(meID, nil)
	other := f.as(otherID, nil)

	posted, err := me.PostComment(ctx, f.schemas["account"], f.mine, "  Called them, see @[Whoever](contact/"+strings.ToLower(f.toMine)+")  ")
	if err != nil {
		t.Fatal(err)
	}
	if posted.Body != "Called them, see @[Ann](contact/"+f.toMine+")" || *posted.AuthorName != "Me" || !posted.CanDelete || posted.MentionsThis {
		t.Errorf("posted = %+v", posted)
	}
	// The contact's feed shows the mention to someone who can see the
	// account, and hides it from someone who cannot.
	feed, err := me.Comments(ctx, f.schemas["contact"], f.toMine)
	if err != nil || len(feed) != 1 || !feed[0].MentionsThis || *feed[0].RecordLabel != "Acme" || feed[0].RecordID != f.mine {
		t.Errorf("my contact feed = %+v, %v", feed, err)
	}
	if feed, err := other.Comments(ctx, f.schemas["contact"], f.toMine); err != nil || len(feed) != 0 {
		t.Errorf("their contact feed = %+v, %v", feed, err)
	}
	own, _ := other.PostComment(ctx, f.schemas["contact"], f.toMine, "Mine")
	feed, _ = me.Comments(ctx, f.schemas["contact"], f.toMine)
	if len(feed) != 2 || feed[0].ID != own.ID || feed[0].CanDelete || feed[1].ID != posted.ID {
		t.Errorf("newest first = %+v", feed)
	}

	for name, c := range map[string]struct {
		s      *Service
		object string
		id     string
		body   string
		want   int
	}{
		"blank":          {me, "account", f.mine, " \n ", http.StatusBadRequest},
		"too long":       {me, "account", f.mine, strings.Repeat("é", MaxCommentLength+1), http.StatusBadRequest},
		"hidden mention": {me, "account", f.mine, "@[X](account/" + f.theirs + ")", http.StatusBadRequest},
		"unknown object": {me, "account", f.mine, "@[X](nothing/" + f.theirs + ")", http.StatusBadRequest},
		"hidden record":  {other, "account", f.mine, "hi", http.StatusForbidden},
		"no record":      {me, "account", otherID, "hi", http.StatusNotFound},
	} {
		if _, err := c.s.PostComment(ctx, f.schemas[c.object], c.id, c.body); api.StatusOf(err) != c.want {
			t.Errorf("%s: %v", name, err)
		}
	}

	if err := other.DeleteComment(ctx, f.schemas["account"], f.mine, posted.ID); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("not the author: %v", err)
	}
	if err := me.DeleteComment(ctx, f.schemas["contact"], f.toMine, posted.ID); api.StatusOf(err) != http.StatusNotFound {
		t.Errorf("wrong record: %v", err)
	}
	admin := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: otherID, IsAdmin: true}}
	if err := admin.DeleteComment(ctx, f.schemas["account"], f.mine, posted.ID); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM comment_mentions`); n != 0 {
		t.Errorf("mentions left = %d", n)
	}
	if feed, _ := me.Comments(ctx, f.schemas["account"], f.mine); len(feed) != 0 {
		t.Errorf("after delete = %+v", feed)
	}
	if _, err := me.Comments(ctx, f.schemas["account"], f.theirs); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("hidden record's feed: %v", err)
	}
}

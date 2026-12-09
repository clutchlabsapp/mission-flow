package app

import (
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// People send from the accounts their profile is allowed, and everyone who
// can read the record sees what was sent about it.
func TestEmailsAreSentFromRecords(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	profile := profileID
	ada := &auth.Context{UserID: adaID, ProfileID: &profile, Permissions: standardUser.Permissions}

	var open, closed emailAccountView
	callAs(t, a, admin, "POST", "/api/admin/email/accounts", `{"name":"Team","fromAddress":"team@example.org",
		"provider":"sendgrid","secret":"SG.key","allowedProfiles":["`+profileID+`"]}`, &open)
	callAs(t, a, admin, "POST", "/api/admin/email/accounts", `{"name":"Director","fromAddress":"director@example.org",
		"provider":"sendgrid","secret":"SG.key"}`, &closed)
	var grace records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Grace"}}`, &grace)

	var mine []senderAccount
	callAs(t, a, ada, "GET", "/api/email/accounts", "", &mine)
	if len(mine) != 1 || mine[0].Name != "Team" {
		t.Errorf("ada's accounts = %+v", mine)
	}
	path := "/api/records/person/" + grace.ID + "/emails"
	send := func(accountID string) *http.Response {
		return callAs(t, a, ada, "POST", path, `{"accountId":"`+accountID+`","to":"grace@example.org",
			"subject":"Hello","body":"Hi Grace"}`, nil).Result()
	}
	if got := send(closed.ID); got.StatusCode != http.StatusForbidden {
		t.Errorf("another profile's account = %d", got.StatusCode)
	}
	if got := send(open.ID); got.StatusCode != http.StatusOK {
		t.Fatalf("send = %d", got.StatusCode)
	}
	if w := callAs(t, a, ada, "POST", path, `{"accountId":"`+open.ID+`","to":"grace","subject":"Hi","body":"x"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("a bad address = %d", w.Code)
	}
	var sent []emailMessageView
	callAs(t, a, ada, "GET", path, "", &sent)
	if len(sent) != 1 || sent[0].AccountName != "Team" || sent[0].ToAddress != "grace@example.org" || *sent[0].CreatedBy != adaID {
		t.Errorf("sent = %+v", sent)
	}
	nobody := &auth.Context{UserID: adaID, ProfileID: &profile}
	if w := callAs(t, a, nobody, "GET", path, "", nil); w.Code != http.StatusForbidden {
		t.Errorf("someone who cannot read people = %d", w.Code)
	}
}

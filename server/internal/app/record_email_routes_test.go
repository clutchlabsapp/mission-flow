package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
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

// A person picks a From from the list their profile may use, or themselves
// through an account that may send as them, and sends one message to
// several people with copies, written in markdown.
func TestEmailsGoFromChosenAddressesToSeveralPeople(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	profile := profileID
	perms := meta.PermissionSet{Objects: map[string]meta.ObjectPermission{"person": {Read: true}},
		Fields: map[string]meta.FieldAccess{"person.secret": meta.FieldHidden}}
	ada := &auth.Context{UserID: adaID, ProfileID: &profile, Permissions: perms}
	if w := callAs(t, a, admin, "PUT", "/api/admin/objects/person?deleteFields=salary,greeting", `{"apiName":"person","label":"Person","labelPlural":"People",
		"nameField":"fullName","fields":[
			{"apiName":"name","label":"Name","type":"text"},
			{"apiName":"fullName","label":"Full Name","type":"formula","formula":"TRIM(firstName & \" \" & lastName)","formulaReturnType":"text"},
			{"apiName":"firstName","label":"First Name","type":"text"},
			{"apiName":"lastName","label":"Last Name","type":"text"},
			{"apiName":"email","label":"Email","type":"email"},
			{"apiName":"alternateEmail","label":"Alternate Email","type":"email"},
			{"apiName":"secret","label":"Secret","type":"email"}]}`, nil); w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body.String())
	}

	var sender emailAccountView
	callAs(t, a, admin, "POST", "/api/admin/email/accounts", `{"name":"Sender","fromAddress":"sender@example.org",
		"provider":"sendgrid","secret":"SG.key","sendAsUsers":true,"sendAsProfiles":["`+profileID+`"]}`, &sender)
	if !sender.SendAsUsers || len(sender.SendAsProfiles) != 1 {
		t.Fatalf("send as = %+v", sender)
	}
	var support, director email.Address
	callAs(t, a, admin, "POST", "/api/admin/email/addresses", `{"address":"support@example.org","name":"Support",
		"accountId":"`+sender.ID+`","allowedProfiles":["`+profileID+`"]}`, &support)
	callAs(t, a, admin, "POST", "/api/admin/email/addresses", `{"address":"director@example.org","accountId":"`+sender.ID+`"}`, &director)
	if w := callAs(t, a, admin, "POST", "/api/admin/email/addresses", `{"address":"Support@example.org","accountId":"`+sender.ID+`"}`, nil); w.Code != http.StatusConflict {
		t.Errorf("support@ twice = %d", w.Code)
	}
	var listed []email.Address
	callAs(t, a, admin, "GET", "/api/admin/email/addresses", "", &listed)
	// The account's own address was listed when it was made, for nobody.
	if len(listed) != 3 {
		t.Fatalf("addresses = %+v", listed)
	}

	var choices []fromChoice
	callAs(t, a, ada, "GET", "/api/email/from", "", &choices)
	ids := []string{}
	for _, c := range choices {
		ids = append(ids, c.ID+"="+c.Address)
	}
	if got := strings.Join(ids, " "); got != "address:"+support.ID+"=support@example.org me:"+sender.ID+"=ada@example.com" {
		t.Errorf("ada's froms = %s", got)
	}

	var grace records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"firstName":"Grace","lastName":"Hopper","email":"grace@example.org",
		"alternateEmail":"amazing.grace@example.org","secret":"hidden@example.org"}}`, &grace)
	var found []recipient
	callAs(t, a, ada, "GET", "/api/email/recipients?q=amazing", "", &found)
	if len(found) != 2 || found[0].Address != "grace@example.org" || found[1].Field != "Alternate Email" || found[1].PersonID != grace.ID {
		t.Errorf("found = %+v", found)
	}
	// By name, though the name is worked out from two fields.
	callAs(t, a, ada, "GET", "/api/email/recipients?q=Hopper", "", &found)
	if len(found) != 2 || found[0].Name != "Grace Hopper" {
		t.Errorf("found by name = %+v", found)
	}
	callAs(t, a, ada, "GET", "/api/email/recipients?q=hidden", "", &found)
	if len(found) != 0 {
		t.Errorf("found by a hidden field = %+v", found)
	}

	path := "/api/records/person/" + grace.ID + "/emails"
	if w := callAs(t, a, ada, "POST", path, `{"from":"address:`+director.ID+`","to":["grace@example.org"],"subject":"Hi","body":"x"}`, nil); w.Code != http.StatusForbidden {
		t.Errorf("another profile's address = %d", w.Code)
	}
	var sent emailMessageView
	callAs(t, a, ada, "POST", path, `{"from":"me:`+sender.ID+`","to":["grace@example.org","amazing.grace@example.org"],
		"cc":["bo@example.org"],"bcc":["cy@example.org"],"subject":"Hello","body":"**Hi** Grace","format":"markdown"}`, &sent)
	if sent.FromAddress != "ada@example.com" || sent.ToAddress != "grace@example.org, amazing.grace@example.org" ||
		len(sent.Cc) != 1 || len(sent.Bcc) != 1 || sent.BodyFormat != email.Markdown || sent.AccountName != "Sender" {
		t.Errorf("sent = %+v", sent)
	}
	// The list shows a markdown body as it was sent, and plain text as it is.
	var listed2 []emailMessageView
	callAs(t, a, ada, "GET", path, "", &listed2)
	if len(listed2) != 1 || !strings.Contains(listed2[0].HTML, "<strong>Hi</strong>") {
		t.Errorf("listed = %+v", listed2)
	}
	callAs(t, a, ada, "POST", path, `{"from":"address:`+support.ID+`","to":"grace@example.org","subject":"Hello","body":"Hi"}`, &sent)
	// Each is read into a fresh list: decoding over an old one keeps fields.
	var listed3 []emailMessageView
	callAs(t, a, ada, "GET", path, "", &listed3)
	if len(listed3) != 2 || listed3[0].HTML != "" && listed3[1].HTML != "" {
		t.Errorf("plain text was rendered: %+v", listed3)
	}
	if sent.FromAddress != "support@example.org" || sent.FromName != "Support" {
		t.Errorf("sent from support = %+v", sent)
	}
	if w := callAs(t, a, ada, "POST", path, `{"from":"address:`+support.ID+`","to":["grace@example.org"],"cc":["nope"],"subject":"Hi","body":"x"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("a bad Cc = %d", w.Code)
	}
	var preview map[string]string
	callAs(t, a, ada, "POST", "/api/email/preview", `{"body":"**Hi** <script>x</script>"}`, &preview)
	if !strings.Contains(preview["html"], "<strong>Hi</strong>") || strings.Contains(preview["html"], "<script") {
		t.Errorf("preview = %q", preview["html"])
	}
}

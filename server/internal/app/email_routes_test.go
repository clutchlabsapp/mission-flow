package app

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/oauth2"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
)

type emailAccountList struct {
	Accounts    []emailAccountView `json:"accounts"`
	RedirectURL string             `json:"redirectUrl"`
	LogOnly     bool               `json:"logOnly"`
}

func TestEmailAccountRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Email: "ada@example.com", IsAdmin: true}
	profile := profileID
	ada := &auth.Context{UserID: adaID, ProfileID: &profile}

	if w := callAs(t, a, ada, "GET", "/api/admin/email/accounts", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	body := `{"name":"Office","fromAddress":"hello@example.org","provider":"smtp",
		"settings":{"host":"mail.example.org","username":"hello"},"secret":"pa55word","allowedProfiles":["` + profileID + `"]}`
	var created emailAccountView
	if w := callAs(t, a, admin, "POST", "/api/admin/email/accounts", body, &created); w.Code != http.StatusOK {
		t.Fatalf("create = %d %s", w.Code, w.Body)
	}
	if !created.HasSecret || !created.IsReady || !created.IsActive || len(created.AllowedProfiles) != 1 {
		t.Errorf("created = %+v", created)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/email/accounts", strings.Replace(body, profileID, adaID, 1), nil); w.Code != http.StatusBadRequest {
		t.Errorf("an unknown profile = %d", w.Code)
	}

	var list emailAccountList
	w := callAs(t, a, admin, "GET", "/api/admin/email/accounts", "", &list)
	if len(list.Accounts) != 1 || !strings.HasSuffix(list.RedirectURL, emailSignInPath) || strings.Contains(w.Body.String(), "pa55word") {
		t.Errorf("list = %s", w.Body)
	}

	// An update without a secret keeps the one saved.
	update := `{"name":"Front desk","fromAddress":"hello@example.org","provider":"smtp","settings":{"host":"mail.example.org"},"isActive":false}`
	var updated emailAccountView
	callAs(t, a, admin, "PATCH", "/api/admin/email/accounts/"+created.ID, update, &updated)
	if updated.Name != "Front desk" || !updated.HasSecret || updated.IsActive || len(updated.AllowedProfiles) != 0 {
		t.Errorf("updated = %+v", updated)
	}

	var test email.Message
	if w := callAs(t, a, admin, "POST", "/api/admin/email/accounts/"+created.ID+"/test", `{}`, &test); w.Code != http.StatusOK {
		t.Fatalf("test = %d %s", w.Code, w.Body)
	}
	if test.ToAddress != "ada@example.com" || test.Status != email.Queued {
		t.Errorf("test = %+v", test)
	}
	var log struct {
		Messages []emailMessageView `json:"messages"`
	}
	callAs(t, a, admin, "GET", "/api/admin/email/messages?status=queued", "", &log)
	if len(log.Messages) != 1 || log.Messages[0].AccountName != "Front desk" {
		t.Errorf("log = %+v", log)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/email/messages/"+test.ID+"/retry", "", nil); w.Code != http.StatusConflict {
		t.Errorf("retrying a queued message = %d", w.Code)
	}

	if w := callAs(t, a, admin, "DELETE", "/api/admin/email/accounts/"+created.ID, "", nil); w.Code != http.StatusNoContent {
		t.Errorf("delete = %d", w.Code)
	}
	if m, _ := a.outbox().Message(t.Context(), test.ID); m == nil || m.AccountID != nil {
		t.Errorf("the message outlives its account: %+v", m)
	}
}

// Signing in to Office 365 sends the administrator to Microsoft and keeps
// the refresh token they come back with.
func TestEmailSignIn(t *testing.T) {
	claims := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"team@example.org"}`))
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("code") != "the-code" || r.Form.Get("client_secret") != "client-secret" {
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"access_token":"a","token_type":"Bearer","expires_in":3600,"refresh_token":"r","id_token":"h.%s.s"}`, claims)
	}))
	defer tokens.Close()

	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	a.SignIns = &email.SignIns{Store: a.emailStore(), Endpoint: &oauth2.Endpoint{TokenURL: tokens.URL, AuthStyle: oauth2.AuthStyleInParams}}
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	var account emailAccountView
	callAs(t, a, admin, "POST", "/api/admin/email/accounts", `{"name":"Microsoft","fromAddress":"team@example.org",
		"provider":"office365","settings":{"clientId":"client","tenantId":"contoso"},"secret":"client-secret"}`, &account)
	if account.IsReady || account.IsConnected {
		t.Fatalf("ready before signing in: %+v", account)
	}
	var begun struct {
		URL string `json:"url"`
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/email/accounts/"+account.ID+"/sign-in", "", &begun); w.Code != http.StatusOK {
		t.Fatalf("sign-in = %d %s", w.Code, w.Body)
	}
	sent, _ := url.Parse(begun.URL)
	if !strings.HasPrefix(begun.URL, "https://login.microsoftonline.com/contoso/oauth2/v2.0/authorize") ||
		!strings.Contains(sent.Query().Get("scope"), "SMTP.Send") || sent.Query().Get("state") == "" {
		t.Errorf("sent to %s", begun.URL)
	}
	state := sent.Query().Get("state")

	// Someone else's state is refused, and spent.
	other := &auth.Context{UserID: "0F8FAD5B-D9CB-469F-A165-70867728950E", IsAdmin: true}
	w := callAs(t, a, other, "GET", emailSignInPath+"?state="+state+"&code=the-code", "", nil)
	if w.Code != http.StatusFound || !strings.Contains(w.Header().Get("Location"), "signInError") {
		t.Errorf("another admin's return = %d %s", w.Code, w.Header().Get("Location"))
	}
	callAs(t, a, admin, "POST", "/api/admin/email/accounts/"+account.ID+"/sign-in", "", &begun)
	sent, _ = url.Parse(begun.URL)
	w = callAs(t, a, admin, "GET", emailSignInPath+"?state="+sent.Query().Get("state")+"&code=the-code", "", nil)
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/admin/email?connected="+account.ID {
		t.Fatalf("return = %d %s", w.Code, w.Header().Get("Location"))
	}
	saved, _ := a.emailStore().Account(t.Context(), account.ID)
	if saved.RefreshToken != "r" || saved.ConnectedAs != "team@example.org" || !saved.IsReady() {
		t.Errorf("saved = %+v", saved)
	}

	// Pointing the account at another app drops the sign-in.
	var changed emailAccountView
	callAs(t, a, admin, "PATCH", "/api/admin/email/accounts/"+account.ID, `{"name":"Microsoft","fromAddress":"team@example.org",
		"provider":"office365","settings":{"clientId":"another","tenantId":"contoso"}}`, &changed)
	if changed.IsConnected || !changed.HasSecret {
		t.Errorf("after changing app: %+v", changed)
	}
}

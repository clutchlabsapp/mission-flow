package app

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

const shopPaymentLogic = `import { http } from "mission-flow"
const call = (path, options) => http.fetch("https://example.com" + path, { connection: "pay", ...options }).json()
export const verify = { pay() { return call("/me") } }
export const payments = {
  start(p) {
    const order = call("/orders", { method: "POST", body: JSON.stringify(p) })
    return { externalId: order.id, redirectUrl: "https://example.com/approve/" + order.id }
  },
  check(p) {
    const o = call("/orders/" + p.externalId)
    return { status: o.status, externalId: o.id, amount: o.amount, currency: "USD" }
  },
  refund(p) { return call("/orders/" + p.externalId + "/refund", { method: "POST" }) },
}
`

// shop is a pretend processor whose orders are paid when the test says.
type shop struct {
	mu     sync.Mutex
	orders map[string]map[string]string
}

func (s *shop) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer k-1" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/orders/")
	switch {
	case r.URL.Path == "/me":
		w.Write([]byte(`{"id":"ACC1","name":"Arts Center"}`))
	case r.URL.Path == "/orders":
		var asked map[string]string
		json.NewDecoder(r.Body).Decode(&asked)
		id := "ORDER-" + string(rune('A'+len(s.orders)))
		s.orders[id] = map[string]string{"id": id, "status": "pending", "amount": asked["amount"]}
		json.NewEncoder(w).Encode(s.orders[id])
	case strings.HasSuffix(path, "/refund"):
		s.orders[strings.TrimSuffix(path, "/refund")]["status"] = "refunded"
		w.Write([]byte(`{"status":"refunded"}`))
	default:
		json.NewEncoder(w).Encode(s.orders[path])
	}
}

// remember makes replays leave the shop's orders as they were.
func (s *shop) remember(t *testing.T) {
	aroundReplays = func() func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		before := map[string]map[string]string{}
		for id, order := range s.orders {
			before[id] = maps.Clone(order)
		}
		return func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.orders = before
		}
	}
	t.Cleanup(func() { aroundReplays = nil })
}

func (s *shop) pay(id, amount string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orders[id]["status"], s.orders[id]["amount"] = "completed", amount
}

func TestAFormTakesAPaymentBeforeItConfirms(t *testing.T) {
	ctx := context.Background()
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	processor := &shop{orders: map[string]map[string]string{}}
	processor.remember(t)
	installShop(t, a, shopPaymentLogic, processor)
	c, _ := connections.Candidate(shopManifest.Connections[0], "shop", nil, map[string]string{"key": "k-1", "mode": "sandbox"})
	c.AccountID = "ACC1"
	if err := a.Plugins.Connections().Save(ctx, c, adaID); err != nil {
		t.Fatal(err)
	}
	var account emailAccountView
	callAs(t, a, admin, "POST", "/api/admin/email/accounts", `{"name":"Office","fromAddress":"hello@example.org",
		"provider":"sendgrid","secret":"SG.key"}`, &account)

	form := func(payment string) string {
		return `{"name":"Gala","slug":"gala","definition":{"title":"Gala","successMessage":"See you there.","sections":[{"fields":[
			{"apiName":"email","label":"Email","type":"email"},
			{"apiName":"gift","label":"Gift","type":"currency"}]}],
			"confirmationEmail":{"accountId":"` + account.ID + `","toQuestion":"email","subject":"Thanks","body":"See you there."},
			"payment":` + payment + `}}`
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", form(`{"pluginId":"shop","currency":"EUR","amount":"25","description":"Ticket"}`), nil); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "doesn't take EUR") {
		t.Fatalf("a currency the plugin doesn't take: %d %s", w.Code, w.Body)
	}
	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms",
		form(`{"pluginId":"shop","currency":"USD","amountQuestion":"gift","minimum":"10","description":"Gala gift"}`), &made); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, nil, "GET", "/api/forms/gala", "", nil); !strings.Contains(w.Body.String(), `"amountQuestion":"gift"`) ||
		strings.Contains(w.Body.String(), "shop") {
		t.Errorf("the public form: %s", w.Body)
	}

	// With the plugin turned off, nobody can send an entry they can't pay for.
	if w := callAs(t, a, admin, "PUT", "/api/admin/plugins/shop/enabled", `{"enabled":false}`, nil); w.Code != 200 {
		t.Fatalf("turning off: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, nil, "POST", "/api/forms/gala/submit", `{"values":{"email":"bo@example.org","gift":40}}`, nil); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("paying through a plugin that's off: %d %s", w.Code, w.Body)
	}
	var entries int
	if err := a.DB.Read.QueryRow(`SELECT COUNT(*) FROM form_entries`).Scan(&entries); err != nil || entries != 0 {
		t.Fatalf("an entry was saved anyway: %d %v", entries, err)
	}
	if w := callAs(t, a, admin, "PUT", "/api/admin/plugins/shop/enabled", `{"enabled":true}`, nil); w.Code != 200 ||
		!strings.Contains(w.Body.String(), `"enabled":true`) {
		t.Fatalf("turning on: %d %s", w.Code, w.Body)
	}

	if w := callAs(t, a, nil, "POST", "/api/forms/gala/submit", `{"values":{"email":"bo@example.org","gift":5}}`, nil); w.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(w.Body.String(), "least you can pay is 10") {
		t.Fatalf("under the minimum: %d %s", w.Code, w.Body)
	}
	var started struct {
		Payment paymentLink `json:"payment"`
	}
	if w := callAs(t, a, nil, "POST", "/api/forms/gala/submit", `{"values":{"email":"bo@example.org","gift":40,"amount":"0.01"}}`, &started); w.Code != 200 ||
		started.Payment.RedirectURL != "https://example.com/approve/ORDER-A" {
		t.Fatalf("submit: %d %s", w.Code, w.Body)
	}
	if queued(t, a) != 0 {
		t.Fatal("confirmed before paying")
	}

	// Coming back before paying shows the payment still waiting.
	back := "/api/forms/gala/payments/" + started.Payment.ID
	w := callAs(t, a, nil, "GET", back+"/return?cancelled=1", "", nil)
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/f/gala?cancelled=1&payment="+started.Payment.ID {
		t.Fatalf("return: %d %s", w.Code, w.Header())
	}
	var status paymentStatus
	callAs(t, a, nil, "GET", back, "", &status)
	if status.Status != actions.Pending || status.Amount != "40.00" || status.RedirectURL == "" {
		t.Fatalf("waiting: %+v", status)
	}

	processor.pay("ORDER-A", "40.00")
	callAs(t, a, nil, "GET", back+"/return", "", nil)
	status = paymentStatus{}
	callAs(t, a, nil, "GET", back, "", &status)
	if status.Status != actions.Completed || status.Message != "See you there." || status.RedirectURL != "" {
		t.Fatalf("paid: %+v", status)
	}
	if queued(t, a) != 1 {
		t.Fatalf("confirmations queued = %d", queued(t, a))
	}

	// Staff see the payment on the entry; only those allowed refund it.
	var entryID string
	a.DB.Read.QueryRow(`SELECT id FROM form_entries`).Scan(&entryID)
	entryPath := "/api/entry-forms/" + made.ID + "/entries/" + entryID
	groupID := "1B4E28BA-2FA1-11D2-883F-0016D3CCA427"
	staff := &auth.Context{UserID: adaID, Groups: []string{groupID}}
	a.DB.Write.Exec(`UPDATE forms SET access_rules = $1`,
		`[{"apiName":"staff","label":"Staff","groups":["`+groupID+`"],"access":"read"}]`)
	var entry entryWithPayments
	if w := callAs(t, a, staff, "GET", entryPath, "", &entry); w.Code != 200 || len(entry.Payments) != 1 ||
		entry.Payments[0].Status != actions.Completed || entry.Payments[0].CanRefund {
		t.Fatalf("staff see: %d %s", w.Code, w.Body)
	}
	refund := entryPath + "/payments/" + started.Payment.ID + "/refund"
	if w := callAs(t, a, staff, "POST", refund, "", nil); w.Code != http.StatusForbidden {
		t.Errorf("refund without the permission: %d", w.Code)
	}
	staff.Permissions = meta.PermissionSet{RefundPayments: true}
	var after []entryPayment
	if w := callAs(t, a, staff, "POST", refund, "", &after); w.Code != 200 || after[0].Status != actions.Refunded {
		t.Fatalf("refund: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, staff, "POST", refund, "", nil); w.Code != http.StatusConflict {
		t.Errorf("a second refund: %d", w.Code)
	}
}

func TestAPaymentThatDoesntMatchTellsTheAdministrators(t *testing.T) {
	ctx := context.Background()
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	a.DB.Write.Exec(`UPDATE users SET is_admin = $1`, true)
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	processor := &shop{orders: map[string]map[string]string{}}
	processor.remember(t)
	installShop(t, a, shopPaymentLogic, processor)
	c, _ := connections.Candidate(shopManifest.Connections[0], "shop", nil, map[string]string{"key": "k-1", "mode": "sandbox"})
	c.AccountID = "ACC1"
	a.Plugins.Connections().Save(ctx, c, adaID)
	sendingAccount(t, a)
	callAs(t, a, admin, "POST", "/api/admin/forms", `{"name":"Fee","slug":"fee","definition":{"title":"Fee",
		"sections":[{"fields":[{"apiName":"name","label":"Name","type":"text"}]}],
		"payment":{"pluginId":"shop","currency":"USD","amount":"25","description":"Fee"}}}`, nil)
	var started struct {
		Payment paymentLink `json:"payment"`
	}
	callAs(t, a, nil, "POST", "/api/forms/fee/submit", `{"values":{"name":"Bo"}}`, &started)
	processor.pay("ORDER-A", "1.00")
	callAs(t, a, nil, "GET", "/api/forms/fee/payments/"+started.Payment.ID+"/return", "", nil)

	var status paymentStatus
	callAs(t, a, nil, "GET", "/api/forms/fee/payments/"+started.Payment.ID, "", &status)
	if status.Status != actions.Mismatch {
		t.Fatalf("status %s", status.Status)
	}
	var subject string
	a.DB.Read.QueryRow(`SELECT subject FROM email_messages`).Scan(&subject)
	if subject != "A payment on Fee needs a look" {
		t.Errorf("admins told: %q", subject)
	}
	if w := callAs(t, a, nil, "GET", "/api/forms/other/payments/"+started.Payment.ID, "", nil); w.Code != http.StatusNotFound {
		t.Errorf("through another form: %d", w.Code)
	}
}

func TestACalculatedTotalIsChargedAndZeroIsFree(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	processor := &shop{orders: map[string]map[string]string{}}
	processor.remember(t)
	installShop(t, a, shopPaymentLogic, processor)
	c, _ := connections.Candidate(shopManifest.Connections[0], "shop", nil, map[string]string{"key": "k-1", "mode": "sandbox"})
	c.AccountID = "ACC1"
	if err := a.Plugins.Connections().Save(t.Context(), c, adaID); err != nil {
		t.Fatal(err)
	}
	var account emailAccountView
	callAs(t, a, admin, "POST", "/api/admin/email/accounts", `{"name":"Office","fromAddress":"hello@example.org",
		"provider":"sendgrid","secret":"SG.key"}`, &account)
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", `{"name":"Fee","slug":"fee","definition":{"title":"Fee","successMessage":"See you there.",
		"sections":[{"fields":[{"apiName":"email","label":"Email","type":"email"},
			{"apiName":"member","label":"Member","type":"checkbox"},
			{"apiName":"total","label":"Total","type":"formula","formula":"IF(member, 0, 25)","formulaReturnType":"currency"}]}],
		"confirmationEmail":{"accountId":"`+account.ID+`","toQuestion":"email","subject":"Thanks","body":"See you there."},
		"payment":{"pluginId":"shop","currency":"USD","amountQuestion":"total","description":"Fee"}}}`, nil); w.Code != http.StatusOK {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	type reply struct {
		Message string       `json:"message"`
		Payment *paymentLink `json:"payment"`
	}
	confirmations := func() (n int) {
		a.DB.Read.QueryRow(`SELECT COUNT(*) FROM email_messages`).Scan(&n)
		return n
	}

	// A total sent with the form is ignored: the server's own is charged.
	var pays reply
	callAs(t, a, nil, "POST", "/api/forms/fee/submit", `{"values":{"email":"bo@example.org","member":false,"total":0}}`, &pays)
	if pays.Payment == nil || processor.orders["ORDER-A"]["amount"] != "25.00" || confirmations() != 0 {
		t.Fatalf("someone who pays: %+v, orders %v, %d emails", pays, processor.orders, confirmations())
	}
	var free reply
	callAs(t, a, nil, "POST", "/api/forms/fee/submit", `{"values":{"email":"cy@example.org","member":true}}`, &free)
	if free.Payment != nil || free.Message != "See you there." || len(processor.orders) != 1 || confirmations() != 1 {
		t.Errorf("a member: %+v, orders %v, %d emails", free, processor.orders, confirmations())
	}
}

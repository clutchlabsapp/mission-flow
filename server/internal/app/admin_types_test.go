package app

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// holding is someone whose profile holds only these admin permission types.
func holding(types ...meta.AdminType) *auth.Context {
	return &auth.Context{UserID: adaID, Name: "Ada", Email: "ada@example.com",
		Permissions: meta.PermissionSet{Objects: map[string]meta.ObjectPermission{}, AdminTypes: types}}
}

const (
	pf = meta.AdminProfiles
	pl = meta.AdminPlugins
	us = meta.AdminUsers
	da = meta.AdminData
	em = meta.AdminEmail
	fo = meta.AdminForms
	op = meta.AdminOperations
	lo = meta.AdminLook
	ov = meta.AdminOversight
)

// adminRoutes is every Setup route and the admin permission types that open
// it. None means only the Admin profile.
var adminRoutes = map[string][]meta.AdminType{
	"POST /api/admin/plugins/{id}/connections/{connection}/replace-address": {pl},

	"GET /api/admin/languages":             {lo},
	"PUT /api/admin/languages":             {lo},
	"GET /api/admin/translations/{code}":   {lo},
	"PATCH /api/admin/translations/{code}": {lo},
	"GET /api/admin/users":                 {us, pf},
	"POST /api/admin/users":                {us},
	"PATCH /api/admin/users/{id}":          {us, pf},
	"POST /api/admin/users/{id}/reset-mfa": {us},
	"GET /api/admin/profiles":              {pf, us, lo, em, pl, ov},
	"POST /api/admin/profiles":             {pf},
	"GET /api/admin/profiles/{id}":         {pf},
	"PUT /api/admin/profiles/{id}":         {pf},
	"DELETE /api/admin/profiles/{id}":      {pf},
	"GET /api/admin/groups":                {us, da, fo},
	"POST /api/admin/groups":               {us},
	"GET /api/admin/groups/{id}":           {us},
	"PUT /api/admin/groups/{id}":           {us},
	"DELETE /api/admin/groups/{id}":        {us},
	"GET /api/admin/tokens":                {us},
	"POST /api/admin/tokens":               {us},
	"PATCH /api/admin/tokens/{id}":         {us},
	"DELETE /api/admin/tokens/{id}":        {us},
	"PUT /api/admin/site-address":          {},

	"GET /api/admin/plugins":                                  {pl, ov},
	"GET /api/admin/plugin-catalog":                           {pl},
	"GET /api/admin/plugin-updates":                           {pl, ov},
	"POST /api/admin/plugins/check-updates":                   {pl},
	"POST /api/admin/plugins/releases":                        {pl},
	"POST /api/admin/plugins/preview":                         {pl},
	"POST /api/admin/plugins/install":                         {pl},
	"DELETE /api/admin/plugins/{id}":                          {pl},
	"PUT /api/admin/plugins/{id}/enabled":                     {pl},
	"GET /api/admin/plugins/{id}/sources":                     {pl, ov},
	"GET /api/admin/plugins/{id}/logs":                        {pl, ov},
	"GET /api/admin/plugins/{id}/screens":                     {pl, ov},
	"PUT /api/admin/plugins/{id}/screens/{screen}":            {pl},
	"GET /api/admin/plugins/{id}/access":                      {pl, ov},
	"PUT /api/admin/plugins/{id}/access":                      {pl},
	"GET /api/admin/plugins/{id}/endpoints":                   {pl, ov},
	"PUT /api/admin/plugins/{id}/endpoints/{endpoint}":        {pl},
	"GET /api/admin/plugins/{id}/pages":                       {pl, ov},
	"PUT /api/admin/plugins/{id}/pages/{page}":                {pl},
	"GET /api/admin/plugins/{id}/connections":                 {pl, ov},
	"PUT /api/admin/plugins/{id}/connections/{connection}":    {pl},
	"DELETE /api/admin/plugins/{id}/connections/{connection}": {pl},
	"GET /api/admin/plugins/_sso/connections":                 {us, ov},
	"PUT /api/admin/plugins/_sso/connections/{connection}":    {us},
	"DELETE /api/admin/plugins/_sso/connections/{connection}": {us},
	"PUT /api/admin/file-limit":                               {op},
	"GET /api/admin/file-store":                               {pf, pl, us, da, em, fo, op, lo, ov},
	"PUT /api/admin/file-store":                               {pl},
	"GET /api/admin/objects":                                  {da, pf, fo},
	"POST /api/admin/objects":                                 {da},
	"GET /api/admin/objects/{object}":                         {da, pf, fo},
	"PUT /api/admin/objects/{object}":                         {da},
	"DELETE /api/admin/objects/{object}":                      {da},
	"GET /api/admin/objects/{object}/plugin":                  {da},
	"DELETE /api/admin/objects/{object}/fields/{field}":       {da},
	"POST /api/admin/objects/{object}/fields/{field}/rename":  {da},
	"POST /api/admin/objects/validate-formula":                {da},
	"POST /api/admin/objects/{object}/reindex":                {da},
	"POST /api/admin/objects/{object}/fields/{field}/recount": {da},
	"GET /api/admin/encryption":                               {da, fo},
	"GET /api/admin/layouts":                                  {da},
	"GET /api/admin/layouts/{object}":                         {da},
	"PUT /api/admin/layouts/{object}":                         {da},
	"POST /api/admin/import/{object}/preview":                 {da},
	"POST /api/admin/import/{object}/run":                     {da},
	"GET /api/admin/recycle-bin":                              {da},
	"POST /api/admin/recycle-bin/{id}/restore":                {da},
	"DELETE /api/admin/recycle-bin/{id}":                      {da},
	"GET /api/admin/email/accounts":                           {em, ov, fo},
	"POST /api/admin/email/accounts":                          {em},
	"PATCH /api/admin/email/accounts/{id}":                    {em},
	"DELETE /api/admin/email/accounts/{id}":                   {em},
	"GET /api/admin/email/addresses":                          {em, ov},
	"POST /api/admin/email/addresses":                         {em},
	"PATCH /api/admin/email/addresses/{id}":                   {em},
	"DELETE /api/admin/email/addresses/{id}":                  {em},
	"POST /api/admin/email/accounts/{id}/test":                {em},
	"POST /api/admin/email/accounts/{id}/sign-in":             {em},
	"PUT /api/admin/email/password-sender":                    {em},
	"GET /api/admin/email/messages":                           {em, ov},
	"POST /api/admin/email/messages/{id}/retry":               {em},
	"GET /api/admin/forms":                                    {fo, lo},
	"POST /api/admin/forms":                                   {fo},
	"GET /api/admin/forms/{id}":                               {fo},
	"PUT /api/admin/forms/{id}":                               {fo},
	"DELETE /api/admin/forms/{id}":                            {fo},
	"POST /api/admin/forms/lookup":                            {fo},
	"GET /api/admin/payment-plugins":                          {fo},
	"GET /api/admin/jobs":                                     {op},
	"PUT /api/admin/jobs/{id}":                                {op},
	"POST /api/admin/jobs/{id}/run":                           {op},
	"GET /api/admin/time-zone":                                {op},
	"PUT /api/admin/time-zone":                                {op},
	"GET /api/admin/overview":                                 {pf, pl, us, da, em, fo, op, lo, ov},
	"GET /api/admin/support-details":                          {op},
	"PUT /api/admin/branding":                                 {lo},
	"POST /api/admin/branding/logo":                           {lo},
	"DELETE /api/admin/branding/logo":                         {lo},
	"GET /api/admin/home-pages":                               {lo},
	"POST /api/admin/home-pages":                              {lo},
	"GET /api/admin/home-pages/{id}":                          {lo},
	"PATCH /api/admin/home-pages/{id}":                        {lo},
	"DELETE /api/admin/home-pages/{id}":                       {lo},
	"GET /api/admin/sidebars":                                 {lo},
	"POST /api/admin/sidebars":                                {lo},
	"GET /api/admin/sidebars/{id}":                            {lo},
	"PATCH /api/admin/sidebars/{id}":                          {lo},
	"DELETE /api/admin/sidebars/{id}":                         {lo},
	"GET /api/admin/sidebar-options":                          {lo},
	"GET /api/admin/audit":                                    {ov},
	"GET /api/admin/audit/actions":                            {ov},
	"POST /api/admin/help":                                    {},
	"POST /api/admin/help/images":                             {},
	"POST /api/admin/help/preview":                            {},
	"PUT /api/admin/help/{id}":                                {},
	"DELETE /api/admin/help/{id}":                             {},
	"POST /api/admin/help/{id}/move":                          {},
	"POST /api/admin/help/{id}/reset":                         {},
}

// A route added without deciding who it is for fails here.
func TestEverySetupRouteNamesItsAdminTypes(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	route := regexp.MustCompile(`"((?:GET|POST|PUT|PATCH|DELETE) /api/admin/[^"]+)"`)
	found := map[string]bool{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range route.FindAllStringSubmatch(string(source), -1) {
			found[match[1]] = true
			if _, ok := adminRoutes[match[1]]; !ok {
				t.Errorf("%s is not in adminRoutes", match[1])
			}
		}
	}
	for r := range adminRoutes {
		if !found[r] {
			t.Errorf("%s is in adminRoutes but not a route", r)
		}
	}
}

func TestEachAdminTypeOpensOnlyItsRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	fill := regexp.MustCompile(`\{[^}]+\}`)
	const nobody = "00000000-0000-0000-0000-0000000000AA"
	for route, allowed := range adminRoutes {
		method, path, _ := strings.Cut(route, " ")
		path = fill.ReplaceAllString(path, nobody)
		if w := callAs(t, a, nil, method, path, "{}", nil); w.Code != http.StatusUnauthorized {
			t.Errorf("%s signed out = %d", route, w.Code)
		}
		if w := callAs(t, a, standardUser, method, path, "{}", nil); w.Code != http.StatusForbidden {
			t.Errorf("%s with no type = %d", route, w.Code)
		}
		for _, held := range meta.AdminTypes() {
			w := callAs(t, a, holding(held), method, path, "{}", nil)
			if want := slices.Contains(allowed, held); want == (w.Code == http.StatusForbidden) {
				t.Errorf("%s with %s = %d %s", route, held, w.Code, w.Body)
			}
		}
		if w := callAs(t, a, &auth.Context{UserID: adaID, IsAdmin: true}, method, path, "{}", nil); w.Code == http.StatusForbidden {
			t.Errorf("%s as Admin = %d", route, w.Code)
		}
	}
}

func makeProfile(t *testing.T, a *App, name string, types ...meta.AdminType) store.Profile {
	t.Helper()
	p := store.Profile{Name: name, Permissions: meta.PermissionSet{AdminTypes: types}}
	if err := store.SaveProfile(t.Context(), a.DB, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func makeUser(t *testing.T, a *App, email string, profile *string) store.User {
	t.Helper()
	u := store.User{Email: email, Name: email, PasswordHash: "x", IsActive: true, ProfileID: profile}
	if err := store.CreateUser(t.Context(), a.DB, &u); err != nil {
		t.Fatal(err)
	}
	return u
}

func TestProfilesHoldAdminTypes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	editor := holding(pf)

	var p store.Profile
	if w := callAs(t, a, editor, "POST", "/api/admin/profiles",
		`{"name":"Helpdesk","permissions":{"objects":{},"fields":{},"adminTypes":["oversight","users","users"]}}`, &p); w.Code != http.StatusOK {
		t.Fatalf("create = %d %s", w.Code, w.Body)
	}
	if !slices.Equal(p.Permissions.AdminTypes, []meta.AdminType{us, ov}) {
		t.Errorf("types = %v", p.Permissions.AdminTypes)
	}
	if w := callAs(t, a, editor, "POST", "/api/admin/profiles",
		`{"name":"X","permissions":{"objects":{},"fields":{},"adminTypes":["root"]}}`, nil); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "There is no admin permission type 'root'") {
		t.Errorf("unknown type = %d %s", w.Code, w.Body)
	}
	// Whoever is on it holds the types, and nothing over records.
	u := makeUser(t, a, "help@example.com", &p.ID)
	user, err := store.UserByID(t.Context(), a.DB, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	caller, err := a.callerFor(t.Context(), user)
	if err != nil || !caller.Can(us) || caller.Can(pf) || !caller.HoldsAdmin() || caller.IsAdmin || caller.Object("person").Read {
		t.Errorf("caller = %+v, %v", caller, err)
	}
	var cleared store.Profile
	callAs(t, a, editor, "PUT", "/api/admin/profiles/"+p.ID, `{"name":"Helpdesk","permissions":{"objects":{},"fields":{},"adminTypes":[]}}`, &cleared)
	if cleared.ID == "" || cleared.Permissions.HoldsAdmin() {
		t.Errorf("cleared = %+v", cleared)
	}

	// The Admin profile always has all nine.
	adminID, _ := store.AdminProfileID(t.Context(), a.DB)
	var admin store.Profile
	callAs(t, a, editor, "GET", "/api/admin/profiles/"+adminID, "", &admin)
	if !slices.Equal(admin.Permissions.AdminTypes, meta.AdminTypes()) || len(admin.Permissions.AdminTypes) != 9 {
		t.Errorf("Admin holds %v", admin.Permissions.AdminTypes)
	}
	for _, types := range []string{`[]`, `["users"]`} {
		if w := callAs(t, a, editor, "PUT", "/api/admin/profiles/"+adminID,
			`{"name":"Admin","permissions":{"objects":{},"fields":{},"adminTypes":`+types+`}}`, nil); w.Code != http.StatusBadRequest {
			t.Errorf("Admin with %s = %d", types, w.Code)
		}
	}
	admin = store.Profile{}
	callAs(t, a, editor, "PUT", "/api/admin/profiles/"+adminID, `{"name":"Admin","permissions":{"objects":{},"fields":{}},"requireMfa":true}`, &admin)
	if len(admin.Permissions.AdminTypes) != 9 {
		t.Errorf("saved Admin holds %v", admin.Permissions.AdminTypes)
	}

	// Others that name profiles get names, not permissions.
	w := callAs(t, a, holding(lo), "GET", "/api/admin/profiles", "", nil)
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "permissions") || !strings.Contains(w.Body.String(), "Helpdesk") {
		t.Errorf("choices = %d %s", w.Code, w.Body)
	}
}

func TestUsersAndAccessCannotTouchAdmins(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	helpdesk := holding(us)
	helpdesk.UserID = "00000000-0000-0000-0000-000000000001"
	forms := makeProfile(t, a, "Form builders", fo)
	builder := makeUser(t, a, "builder@example.com", &forms.ID)
	adminID, _ := store.AdminProfileID(t.Context(), a.DB)
	boss := makeUser(t, a, "boss@example.com", &adminID)

	// An ordinary person: everything.
	var changed store.PublicUser
	if w := callAs(t, a, helpdesk, "PATCH", "/api/admin/users/"+adaID, `{"password":"another long one","isActive":true,"profileId":null}`, &changed); w.Code != http.StatusOK || changed.ProfileID != nil {
		t.Errorf("ordinary person = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, helpdesk, "POST", "/api/admin/users/"+adaID+"/reset-mfa", "", nil); w.Code != http.StatusOK {
		t.Errorf("reset two-step = %d %s", w.Code, w.Body)
	}
	var made map[string]any
	if w := callAs(t, a, helpdesk, "POST", "/api/admin/tokens", `{"name":"Sync","userId":"`+adaID+`"}`, &made); w.Code != http.StatusOK {
		t.Errorf("token = %d %s", w.Code, w.Body)
	}

	// Anyone holding a type, however small: nothing.
	for _, target := range []string{builder.ID, boss.ID} {
		for _, body := range []string{`{"password":"another long one"}`, `{"name":"Z"}`, `{"isActive":false}`, `{"profileId":null}`, `{"isAdmin":false}`} {
			if w := callAs(t, a, helpdesk, "PATCH", "/api/admin/users/"+target, body, nil); w.Code != http.StatusForbidden {
				t.Errorf("%s = %d %s", body, w.Code, w.Body)
			}
		}
		if w := callAs(t, a, helpdesk, "POST", "/api/admin/users/"+target+"/reset-mfa", "", nil); w.Code != http.StatusForbidden {
			t.Errorf("reset two-step = %d", w.Code)
		}
		if w := callAs(t, a, helpdesk, "POST", "/api/admin/tokens", `{"name":"Mine","userId":"`+target+`"}`, nil); w.Code != http.StatusForbidden {
			t.Errorf("token = %d", w.Code)
		}
		token := store.APIToken{Name: "Theirs", Prefix: "mf_x", UserID: target}
		if err := store.CreateToken(t.Context(), a.DB, &token, "hash-"+target); err != nil {
			t.Fatal(err)
		}
		if w := callAs(t, a, helpdesk, "PATCH", "/api/admin/tokens/"+token.ID, `{"isActive":false}`, nil); w.Code != http.StatusForbidden {
			t.Errorf("change token = %d", w.Code)
		}
		if w := callAs(t, a, helpdesk, "DELETE", "/api/admin/tokens/"+token.ID, "", nil); w.Code != http.StatusForbidden {
			t.Errorf("revoke token = %d", w.Code)
		}
	}
	// Nor can they make someone an administrator of any kind.
	for _, body := range []string{`{"isAdmin":true}`, `{"profileId":"` + adminID + `"}`, `{"profileId":"` + forms.ID + `"}`} {
		if w := callAs(t, a, helpdesk, "PATCH", "/api/admin/users/"+adaID, body, nil); w.Code != http.StatusForbidden {
			t.Errorf("%s = %d %s", body, w.Code, w.Body)
		}
		create := `{"email":"new@example.com","name":"N","password":"long enough pw",` + body[1:]
		if w := callAs(t, a, helpdesk, "POST", "/api/admin/users", create, nil); w.Code != http.StatusForbidden {
			t.Errorf("%s = %d %s", create, w.Code, w.Body)
		}
	}
	after, _ := store.UserByID(t.Context(), a.DB, builder.ID)
	if after.PasswordHash != "x" || !after.IsActive || after.ProfileID == nil {
		t.Errorf("builder changed: %+v", after)
	}

	// With Profiles as well, they can.
	if w := callAs(t, a, holding(us, pf), "PATCH", "/api/admin/users/"+builder.ID, `{"password":"another long one"}`, nil); w.Code != http.StatusOK {
		t.Errorf("both types = %d %s", w.Code, w.Body)
	}
}

func TestProfilesGivesProfilesAndNothingElse(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	editor := holding(pf)
	editor.UserID = "00000000-0000-0000-0000-000000000001"
	adminID, _ := store.AdminProfileID(t.Context(), a.DB)
	var ada store.PublicUser
	if w := callAs(t, a, editor, "PATCH", "/api/admin/users/"+adaID, `{"profileId":"`+adminID+`"}`, &ada); w.Code != http.StatusOK || !ada.IsAdmin || !ada.HoldsAdmin {
		t.Fatalf("give Admin = %d %s", w.Code, w.Body)
	}
	for _, body := range []string{`{"password":"another long one"}`, `{"name":"Z"}`, `{"isActive":false}`} {
		if w := callAs(t, a, editor, "PATCH", "/api/admin/users/"+adaID, body, nil); w.Code != http.StatusForbidden {
			t.Errorf("%s = %d", body, w.Code)
		}
	}
	// The last administrator stays one.
	if w := callAs(t, a, editor, "PATCH", "/api/admin/users/"+adaID, `{"profileId":null}`, nil); w.Code != http.StatusConflict {
		t.Errorf("last admin = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, holding(pf, us), "PATCH", "/api/admin/users/"+adaID, `{"isActive":false}`, nil); w.Code == http.StatusOK {
		t.Error("the last administrator was turned off")
	}
	makeUser(t, a, "second@example.com", &adminID)
	if w := callAs(t, a, editor, "PATCH", "/api/admin/users/"+adaID, `{"profileId":null}`, &ada); w.Code != http.StatusOK || ada.IsAdmin {
		t.Errorf("one of two = %d %s", w.Code, w.Body)
	}
}

func TestTheAdminProfilesTwoStepSettingCoversEveryAdminType(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: "00000000-0000-0000-0000-000000000001", IsAdmin: true}
	adminID, _ := store.AdminProfileID(t.Context(), a.DB)
	require := func(on string) {
		t.Helper()
		if w := callAs(t, a, admin, "PUT", "/api/admin/profiles/"+adminID, `{"name":"Admin","permissions":{"objects":{},"fields":{}},"requireMfa":`+on+`}`, nil); w.Code != http.StatusOK {
			t.Fatalf("Admin %s = %d %s", on, w.Code, w.Body)
		}
	}
	session := func() bool {
		s, err := store.SessionByToken(t.Context(), a.DB, "ada-session")
		if err != nil {
			t.Fatal(err)
		}
		return s != nil
	}
	signIn := func() {
		t.Helper()
		if err := store.CreateSession(t.Context(), a.DB, "ada-session", adaID, time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	required := func() bool {
		u, err := store.UserByID(t.Context(), a.DB, adaID)
		if err != nil {
			t.Fatal(err)
		}
		return u.MFARequired
	}
	profile := func(types, mfa string) store.Profile {
		t.Helper()
		var p store.Profile
		if w := callAs(t, a, admin, "PUT", "/api/admin/profiles/"+profileID,
			`{"name":"Standard User","permissions":{"objects":{},"fields":{},"adminTypes":`+types+`},"requireMfa":`+mfa+`}`, &p); w.Code != http.StatusOK {
			t.Fatalf("profile = %d %s", w.Code, w.Body)
		}
		return p
	}

	signIn()
	if required() {
		t.Fatal("required before holding a type")
	}
	// It starts on, so gaining a type signs Ada out to set it up.
	if p := profile(`["look"]`, "false"); !p.RequireMFA || !required() || session() {
		t.Errorf("given a type: %v, required %v, signed in %v", p.RequireMFA, required(), session())
	}
	// Off for Admin is off for everyone, whatever the profile asks.
	require("false")
	if p := profile(`["look"]`, "true"); p.RequireMFA || required() {
		t.Error("still required after Admin turned it off")
	}
	// And on again covers her, though only the Admin profile was saved.
	signIn()
	require("true")
	if !required() || session() {
		t.Errorf("turned on: required %v, signed in %v", required(), session())
	}
	// Without a type, the profile's own setting counts.
	if p := profile(`[]`, "false"); p.RequireMFA || required() {
		t.Error("required without a type")
	}
	// A server without the key can't set it up, so nobody is signed out.
	signIn()
	a.Cipher = &cipher.Cipher{}
	if p := profile(`["look"]`, "false"); !p.RequireMFA || !session() {
		t.Errorf("without the key: %v, signed in %v", p.RequireMFA, session())
	}
}

func TestAdminTypesDoNotOpenRecords(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	adminID, _ := store.AdminProfileID(t.Context(), a.DB)
	boss := makeUser(t, a, "boss@example.com", &adminID)
	admin := &auth.Context{UserID: boss.ID, Name: "Boss", IsAdmin: true}
	var person records.Record
	if w := callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Secret Name"}}`, &person); person.ID == "" {
		t.Fatalf("create = %d %s", w.Code, w.Body)
	}
	all := holding(meta.AdminTypes()...)
	if w := callAs(t, a, all, "GET", "/api/records/person/"+person.ID, "", nil); w.Code != http.StatusForbidden {
		t.Errorf("read a record = %d", w.Code)
	}
	callAs(t, a, admin, "DELETE", "/api/records/person/"+person.ID, "", nil)

	// The recycle bin works, but says no name its keeper could not have read.
	keeper := holding(da)
	w := callAs(t, a, keeper, "GET", "/api/admin/recycle-bin", "", nil)
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "Secret Name") || !strings.Contains(w.Body.String(), `"nameHidden":true`) {
		t.Errorf("bin = %d %s", w.Code, w.Body)
	}
	keeper.Permissions.Objects["person"] = meta.ObjectPermission{Read: true, ViewAll: true}
	if w := callAs(t, a, keeper, "GET", "/api/admin/recycle-bin", "", nil); !strings.Contains(w.Body.String(), "Secret Name") {
		t.Errorf("bin for a reader = %s", w.Body)
	}
	keeper.Permissions.Fields = map[string]meta.FieldAccess{"person.name": meta.FieldHidden}
	if w := callAs(t, a, keeper, "GET", "/api/admin/recycle-bin", "", nil); strings.Contains(w.Body.String(), "Secret Name") {
		t.Errorf("bin with the name hidden = %s", w.Body)
	}
	var result binResult
	if callAs(t, a, holding(da), "POST", "/api/admin/recycle-bin/"+person.ID+"/restore", "{}", &result); result.Records != 1 {
		t.Errorf("restore = %+v", result)
	}

	// An import makes only the records its runner's profile may create.
	mapping := map[string]string{"mapping": `{"columns":{"0":"name"},"hasHeader":true}`}
	count := func() (n int) {
		a.DB.Read.QueryRow(`SELECT COUNT(*) FROM records WHERE object_api_name = 'person' AND deleted_at IS NULL`).Scan(&n)
		return n
	}
	postForm(t, a, holding(da), "/api/admin/import/person/run", "Name\nImported\n", mapping, nil)
	if count() != 1 {
		t.Errorf("imported without access: %d people", count())
	}
}

func TestOversightSeesNoSecrets(t *testing.T) {
	a := testApp(t, config.Config{})
	installShop(t, a, verifyLogic, accounts)
	seedAda(t, a, "x")
	sendingAccount(t, a)
	def := shopManifest.FindConnection("pay")
	c, err := connections.Candidate(*def, "shop", nil, map[string]string{"key": "k-1", "mode": "sandbox"})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Plugins.Connections().Save(t.Context(), c, adaID); err != nil {
		t.Fatal(err)
	}
	if w := callAs(t, a, holding(pl), "GET", "/api/admin/plugins/shop/connections", "", nil); !strings.Contains(w.Body.String(), "/api/hooks/") {
		t.Errorf("connections for Plugins = %d %s", w.Code, w.Body)
	}
	w := callAs(t, a, holding(ov), "GET", "/api/admin/plugins/shop/connections", "", nil)
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "k-1") || strings.Contains(w.Body.String(), "/api/hooks/") {
		t.Errorf("connections = %d %s", w.Code, w.Body)
	}
	// Forms picks an email account by name, without how it is set up.
	w = callAs(t, a, holding(fo), "GET", "/api/admin/email/accounts", "", nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Office") || strings.Contains(w.Body.String(), "smtp.example.org") {
		t.Errorf("accounts for Forms = %d %s", w.Code, w.Body)
	}
	if w = callAs(t, a, holding(ov), "GET", "/api/admin/email/accounts", "", nil); !strings.Contains(w.Body.String(), "smtp.example.org") {
		t.Errorf("accounts for Oversight = %s", w.Body)
	}
}

func TestFormsBuildersSeeEntriesOnlyWhenShared(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	builder := holding(fo)
	var form map[string]any
	if w := callAs(t, a, builder, "POST", "/api/admin/forms",
		`{"name":"Contact","slug":"contact","definition":{"title":"Contact","sections":[{"fields":[{"apiName":"q","label":"Q","type":"text"}]}]}}`, &form); w.Code != http.StatusOK {
		t.Fatalf("form = %d %s", w.Code, w.Body)
	}
	id := form["id"].(string)
	if w := callAs(t, a, builder, "GET", "/api/entry-forms/"+id+"/entries", "", nil); w.Code == http.StatusOK {
		t.Errorf("entries not shared = %d %s", w.Code, w.Body)
	}
	var nav navigation
	callAs(t, a, builder, "GET", "/api/navigation", "", &nav)
	if len(nav.Forms) != 1 || !nav.Forms[0].CanEdit || !nav.Forms[0].NoEntries || len(nav.Users) > 0 || len(nav.Fields) > 0 {
		t.Errorf("navigation = %+v", nav)
	}
	nav = navigation{}
	callAs(t, a, holding(us), "GET", "/api/navigation", "", &nav)
	if len(nav.Users) != 1 || len(nav.Forms) > 0 || len(nav.Profiles) > 0 {
		t.Errorf("navigation for Users = %+v", nav)
	}
}

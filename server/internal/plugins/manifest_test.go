package plugins

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

const goodManifest = `{"format":1,"id":"dupes","name":"Duplicate checker","version":"1.2.0",
	"permissions":["records.read:person","email.send"],"setup":{"objects":["setup/match.json"]}}`

func TestManifestsAreChecked(t *testing.T) {
	m, err := ParseManifest([]byte(goodManifest))
	if err != nil || m.Prefix() != "dupes__" {
		t.Fatalf("%+v %v", m, err)
	}
	if _, err := ParseManifest([]byte(strings.Replace(goodManifest, `"email.send"`, `"http:*.example.com"`, 1))); err != nil {
		t.Errorf("wildcard http: %v", err)
	}
	cases := map[string]struct{ from, to, want string }{
		"format":         {`"format":1`, `"format":2`, "format 2"},
		"id":             {`"id":"dupes"`, `"id":"Dupes"`, "lowercase"},
		"reserved":       {`"id":"dupes"`, `"id":"system"`, "reserved"},
		"version":        {`"1.2.0"`, `"latest"`, "1.2.3"},
		"permission":     {`"email.send"`, `"files.delete"`, "Unknown permission"},
		"named delete":   {`"email.send"`, `"records.delete:person"`, "names no object"},
		"bare http":      {`"email.send"`, `"http"`, "needs what it is for"},
		"bare read":      {`"email.send"`, `"records.read"`, "needs what it is for"},
		"http star":      {`"email.send"`, `"http:*"`, "only as http:*.example.com"},
		"http star tld":  {`"email.send"`, `"http:*.com"`, "only as http:*.example.com"},
		"read star":      {`"email.send"`, `"records.read:*"`, "only as http:*.example.com"},
		"escape":         {`setup/match.json`, `../match.json`, "inside the plugin"},
		"absolute":       {`setup/match.json`, `/etc/match.json`, "inside the plugin"},
		"not json":       {`setup/match.json`, `setup/match.js`, "inside the plugin"},
		"empty":          {`"setup/match.json"`, ``, "adds nothing"},
		"screens":        {`"setup":`, `"screens":[{"id":"x","title":"X"}],"setup":`, "drawn by its logic"},
		"screen id":      {`"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"9","title":"X"}],"setup":`, "screen's id"},
		"screen twice":   {`"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"a","title":"X"},{"id":"a","title":"Y"}],"setup":`, "listed twice"},
		"no title":       {`"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"a","title":" "}],"setup":`, "needs a title"},
		"audience":       {`"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"a","title":"X","audience":"all"}],"setup":`, "use admins or everyone"},
		"screen fetch":   {`"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"a","title":"X","fetch":true}],"setup":`, "needs an http permission"},
		"entry root":     {`"setup":`, `"logic":{"entry":"index.ts"},"setup":`, "inside a folder"},
		"entry json":     {`"setup":`, `"logic":{"entry":"logic/index.json"},"setup":`, "inside a folder"},
		"entry out":      {`"setup":`, `"logic":{"entry":"../logic/index.ts"},"setup":`, "inside a folder"},
		"save needs":     {`"setup":`, `"logic":{"entry":"logic/index.ts","beforeSave":["person"]},"setup":`, "records.write:person"},
		"event needs":    {`"setup":`, `"logic":{"entry":"logic/index.ts","events":["task"]},"setup":`, "records.read:task"},
		"schedule":       {`"setup":`, `"logic":{"entry":"logic/index.ts","schedules":[{"name":"n","every":"week"}]},"setup":`, "\"minute\", \"hour\" or \"day\""},
		"sched name":     {`"setup":`, `"logic":{"entry":"logic/index.ts","schedules":[{"name":"9x","every":"day"}]},"setup":`, "letters"},
		"endpoints":      {`"setup":`, `"endpoints":[{"id":"x","title":"X"}],"setup":`, "answered by its logic"},
		"endpoint id":    {`"setup":`, `"logic":{"entry":"logic/index.ts"},"endpoints":[{"id":"a/b","title":"X"}],"setup":`, "endpoint's id"},
		"endpoint twice": {`"setup":`, `"logic":{"entry":"logic/index.ts"},"endpoints":[{"id":"a","title":"X"},{"id":"a","title":"Y"}],"setup":`, "listed twice"},
		"endpoint title": {`"setup":`, `"logic":{"entry":"logic/index.ts"},"endpoints":[{"id":"a","title":""}],"setup":`, "needs a title"},
		"access":         {`"setup":`, `"logic":{"entry":"logic/index.ts"},"endpoints":[{"id":"a","title":"X","access":"secret"}],"setup":`, "use token or public"},
		"public write":   {`"setup":`, `"logic":{"entry":"logic/index.ts"},"endpoints":[{"id":"a","title":"X","access":"public","write":true}],"setup":`, "can't write"},
		"public post":    {`"setup":`, `"logic":{"entry":"logic/index.ts"},"endpoints":[{"id":"a","title":"X","access":"public","methods":["POST"]}],"setup":`, "only answer GET"},
		"method":         {`"setup":`, `"logic":{"entry":"logic/index.ts"},"endpoints":[{"id":"a","title":"X","methods":["get"]}],"setup":`, "lists the method"},
		"named files":    {`"email.send"`, `"files.read:person"`, "names no object"},
		"adds nothing":   {`"setup":`, `"connections":[{"id":"x","label":"X","hosts":["a.example.com"],"auth":{"kind":"bearer","token":"k"},"fields":[{"key":"k","label":"K","secret":true}]}],"setup":`, "used by its logic"},
		"unknown":        {`"setup":`, `"sneaky":true,"setup":`, "not valid"},
		"too new":        {`"setup":`, `"minMissionFlowVersion":"v2099.1.1","setup":`, "needs MissionFlow v2099.1.1"},
		"bad minimum":    {`"setup":`, `"minMissionFlowVersion":"soon","setup":`, "look like v2026.12.21"},
	}
	if _, err := ParseManifest([]byte(strings.Replace(goodManifest, `"setup":`, `"minMissionFlowVersion":"0.0.1","setup":`, 1))); err != nil {
		t.Errorf("an older minimum: %v", err)
	}
	logic := `"logic":{"entry":"logic/index.ts","beforeSave":["dupes__match"],"events":["person","dupes__match"],
		"schedules":[{"name":"nightly","every":"day"},{"name":"hourly","every":"hour"}]},"setup":`
	if _, err := ParseManifest([]byte(strings.Replace(goodManifest, `"setup":`, logic, 1))); err != nil {
		t.Errorf("good logic: %v", err)
	}
	anyObject := `"logic":{"entry":"logic/index.ts","beforeSave":["*"],"events":["*"]},"setup":`
	if _, err := ParseManifest([]byte(strings.Replace(goodManifest, `"setup":`, anyObject, 1))); err != nil {
		t.Errorf("every object it is given: %v", err)
	}
	withScreen := strings.Replace(goodManifest, `"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"overview","title":"Overview"}],"setup":`, 1)
	if m, err := ParseManifest([]byte(withScreen)); err != nil || m.FindScreen("overview") == nil || m.FindScreen("other") != nil {
		t.Errorf("a screen: %v", err)
	}
	logicOnly := strings.Replace(strings.Replace(goodManifest, `"setup":`, logic, 1), `"setup/match.json"`, ``, 1)
	if _, err := ParseManifest([]byte(logicOnly)); err != nil {
		t.Errorf("logic with no objects: %v", err)
	}
	for name, c := range cases {
		_, err := ParseManifest([]byte(strings.Replace(goodManifest, c.from, c.to, 1)))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestPluginObjectsCarryThePrefix(t *testing.T) {
	m, _ := ParseManifest([]byte(goodManifest))
	object := func(apiName, lookup string) meta.ObjectSchema {
		var schema meta.ObjectSchema
		err := json.Unmarshal([]byte(`{"apiName":"`+apiName+`","label":"Match","labelPlural":"Matches","nameField":"name",
			"sharingModel":"publicReadWrite","fields":[{"apiName":"name","label":"Name","type":"text"},
			{"apiName":"other","label":"Other","type":"reference","referenceTo":"`+lookup+`"}]}`), &schema)
		if err != nil {
			t.Fatal(err)
		}
		return schema
	}
	if err := m.CheckObject(object("dupes__match", "person")); err != nil {
		t.Errorf("own prefix, core lookup: %v", err)
	}
	if err := m.CheckObject(object("dupes__match", "dupes__group")); err != nil {
		t.Errorf("own object lookup: %v", err)
	}
	for name, schema := range map[string]meta.ObjectSchema{
		"no prefix":      object("match", "person"),
		"bare prefix":    object("dupes__", "person"),
		"another's":      object("other__match", "person"),
		"another lookup": object("dupes__match", "other__thing"),
	} {
		if m.CheckObject(schema) == nil {
			t.Errorf("%s: passed", name)
		}
	}
}

const payManifest = `{"format":1,"id":"pay","name":"Pay","version":"1.0.0","logic":{"entry":"logic/index.ts"},
	"connections":[{"id":"paypal","label":"PayPal","hosts":["api-m.paypal.com","api-m.sandbox.paypal.com"],
		"auth":{"kind":"oauth2","username":"clientId","password":"secret","tokenUrl":"https://api-m.paypal.com/v1/oauth2/token"},
		"fields":[{"key":"clientId","label":"Client ID"},{"key":"secret","label":"Secret","secret":true},
			{"key":"mode","label":"Mode","options":["sandbox","live"]}],"webhooks":true}],
	"payments":{"connection":"paypal","currencies":["USD"]},"setup":{}}`

func TestConnectionsAreChecked(t *testing.T) {
	m, err := ParseManifest([]byte(payManifest))
	if err != nil || m.FindConnection("paypal") == nil || !m.FindConnection("paypal").HasHost("API-M.paypal.com") {
		t.Fatalf("%+v %v", m, err)
	}
	wild, err := ParseManifest([]byte(strings.Replace(payManifest, `"api-m.sandbox.paypal.com"`, `"*.sandbox.paypal.com"`, 1)))
	if err != nil || !wild.FindConnection("paypal").HasHost("API-M.sandbox.paypal.com") || wild.FindConnection("paypal").HasHost("sandbox.paypal.com") {
		t.Fatalf("wildcard host: %v", err)
	}
	cases := map[string]struct{ from, to, want string }{
		"no logic":     {`"logic":{"entry":"logic/index.ts"},`, `"setup":{"objects":["a.json"]},`, "used by its logic"},
		"host":         {`"api-m.paypal.com",`, `"https://api-m.paypal.com",`, "not a host name"},
		"bare star":    {`"api-m.paypal.com",`, `"*",`, "not a host name"},
		"star tld":     {`"api-m.paypal.com",`, `"*.com",`, "not a host name"},
		"star inside":  {`"api-m.paypal.com",`, `"api.*.paypal.com",`, "not a host name"},
		"token host":   {`https://api-m.paypal.com/v1`, `https://evil.example.com/v1`, "tokenUrl"},
		"open secret":  {`"secret":true}`, `"secret":false}`, "secret field"},
		"unknown user": {`"username":"clientId"`, `"username":"who"`, "client id"},
		"kind":         {`"kind":"oauth2"`, `"kind":"cookie"`, "bearer, header, basic, oauth2, jwt, sigv4 or signin"},
		"scope":        {`"kind":"oauth2",`, `"kind":"basic","scope":"x",`, "only auth of kind oauth2 or jwt"},
		"extra kind":   {`"kind":"oauth2",`, `"kind":"basic","extra":{"a":"clientId"},`, "only auth of kind oauth2 sends"},
		"extra name":   {`"kind":"oauth2",`, `"kind":"oauth2","extra":{"grant_type":"clientId"},`, "can't send 'grant_type'"},
		"extra field":  {`"kind":"oauth2",`, `"kind":"oauth2","extra":{"box_subject_id":"who"},`, "value for box_subject_id"},
		"call id":      {`"webhooks":true`, `"webhookId":"X-Id"`, "webhookId"},
		"choice":       {`"secret":true}`, `"secret":true,"options":["a"]}`, "both secret and a choice"},
		"optional":     {`"secret":true}`, `"secret":true,"optional":true}`, "can't be optional"},
		"pay conn":     {`"connection":"paypal"`, `"connection":"square"`, "one of the plugin's connections"},
		"currency":     {`["USD"]`, `["usd"]`, "currency code"},
		"twice":        {`"id":"paypal",`, `"id":"paypal","label":"x","hosts":["a.b"],"auth":{"kind":"bearer","token":"t"},"fields":[{"key":"t","label":"T","secret":true}]},{"id":"paypal",`, "listed twice"},
	}
	for name, c := range cases {
		changed := strings.Replace(payManifest, c.from, c.to, 1)
		if changed == payManifest {
			t.Fatalf("%s: nothing replaced", name)
		}
		if _, err := ParseManifest([]byte(changed)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSigningConnectionsAreChecked(t *testing.T) {
	const jwt = `{"format":1,"id":"drive","name":"Drive","version":"1.0.0","logic":{"entry":"logic/index.ts"},
	"connections":[{"id":"drive","label":"Google Drive","hosts":["oauth2.googleapis.com","www.googleapis.com"],
		"auth":{"kind":"jwt","key":"privateKey","issuer":"email","tokenUrl":"https://oauth2.googleapis.com/token",
			"scope":"https://www.googleapis.com/auth/drive"},
		"fields":[{"key":"email","label":"Client email"},{"key":"privateKey","label":"Private key","secret":true}]}]}`
	const sigv4 = `{"format":1,"id":"s3","name":"S3","version":"1.0.0","logic":{"entry":"logic/index.ts"},
	"connections":[{"id":"s3","label":"S3","hosts":["*.r2.cloudflarestorage.com"],
		"auth":{"kind":"sigv4","username":"accessKey","password":"secretKey","region":"region","service":"s3"},
		"fields":[{"key":"accessKey","label":"Access key ID"},{"key":"secretKey","label":"Secret access key","secret":true},
			{"key":"region","label":"Region"}]}]}`
	for _, m := range []string{jwt, sigv4} {
		if _, err := ParseManifest([]byte(m)); err != nil {
			t.Fatal(err)
		}
	}
	cases := map[string]struct{ manifest, from, to, want string }{
		"open key":       {jwt, `"secret":true}`, `"secret":false}`, "private key in a secret field"},
		"no issuer":      {jwt, `"issuer":"email"`, `"issuer":"who"`, "issuer"},
		"no subject":     {jwt, `"issuer":"email"`, `"issuer":"email","subject":"who"`, "subject or audience"},
		"token host":     {jwt, `https://oauth2.googleapis.com/token`, `https://evil.example.com/token`, "tokenUrl"},
		"open secret":    {sigv4, `"secret":true}`, `"secret":false}`, "secret access key in a secret field"},
		"no region":      {sigv4, `"region":"region",`, ``, "region"},
		"no service":     {sigv4, `"service":"s3"`, `"service":"S 3"`, "the service its requests are signed for"},
		"sigv4 no scope": {sigv4, `"service":"s3"`, `"service":"s3","scope":"x"`, "only auth of kind oauth2 or jwt"},
	}
	for name, c := range cases {
		changed := strings.Replace(c.manifest, c.from, c.to, 1)
		if changed == c.manifest {
			t.Fatalf("%s: nothing replaced", name)
		}
		if _, err := ParseManifest([]byte(changed)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

const signInManifest = `{"format":1,"id":"entra","name":"Entra","version":"1.0.0",
	"connections":[{"id":"entra","label":"Microsoft Entra","hosts":["login.microsoftonline.com"],
		"auth":{"kind":"signin","username":"clientId","password":"secret"},
		"fields":[{"key":"tenantId","label":"Tenant ID"},{"key":"clientId","label":"Client ID"},{"key":"secret","label":"Secret","secret":true}]}],
	"signIn":{"connection":"entra","label":"Microsoft","issuer":"https://login.microsoftonline.com/{tenantId}/v2.0",
		"organization":{"claim":"tid","field":"tenantId"}}}`

func TestSignInsAreChecked(t *testing.T) {
	m, err := ParseManifest([]byte(signInManifest))
	if err != nil || m.SignIn == nil || m.SignIn.Scopes() != DefaultScope {
		t.Fatalf("%+v %v", m, err)
	}
	for name, c := range map[string]struct{ from, to, want string }{
		"no connection":      {`"signIn":{"connection":"entra"`, `"signIn":{"connection":"other"`, "signIn.connection"},
		"another kind":       {`"kind":"signin"`, `"kind":"basic"`, "used by its logic"},
		"label":              {`"label":"Microsoft",`, `"label":" ",`, "needs a label"},
		"scope":              {`"label":"Microsoft",`, `"label":"Microsoft","scope":"email",`, "include openid"},
		"claim":              {`"claim":"tid"`, `"claim":"email"`, "must be hd"},
		"any organization":   {`"field":"tenantId"`, `"field":""`, "organization.field"},
		"a secret one":       {`"field":"tenantId"`, `"field":"secret"`, "organization.field"},
		"issuer elsewhere":   {`"issuer":"https://login.microsoftonline.com`, `"issuer":"https://evil.example.com`, "signIn.issuer"},
		"issuer in the open": {`"issuer":"https://`, `"issuer":"http://`, "on https"},
		"a host to fill in":  {`"issuer":"https://login.microsoftonline.com/{tenantId}`, `"issuer":"https://{tenantId}/x`, "signIn.issuer"},
		"an unknown blank":   {`{tenantId}/v2.0`, `{who}/v2.0`, "a blank for 'who'"},
		"a secret blank":     {`{tenantId}/v2.0`, `{secret}/v2.0`, "a blank for 'secret'"},
		"webhooks":           {`"fields":`, `"webhooks":true,"fields":`, "only for signIn"},
		"an unused one":      {`"signIn":{`, `"setup":{"objects":["a/b.json"]},"signOut":{`, "not valid"},
	} {
		changed := strings.Replace(signInManifest, c.from, c.to, 1)
		if changed == signInManifest {
			t.Fatalf("%s: nothing replaced", name)
		}
		if _, err := ParseManifest([]byte(changed)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	m.SignIn, m.Setup.Objects = nil, []string{"a/b.json"}
	if err := m.Check(); err == nil || !strings.Contains(err.Error(), "only for signIn") {
		t.Errorf("a sign-in connection nothing uses: %v", err)
	}
}

func TestBlanksHoldOnlySafeValues(t *testing.T) {
	const address = "https://login.example.com/{tenantId}/token"
	if got, err := FillBlanks(address, map[string]string{"tenantId": "contoso.example-1"}); err != nil || got != "https://login.example.com/contoso.example-1/token" {
		t.Errorf("filled %s, %v", got, err)
	}
	for _, bad := range []string{"", "..", ".", "a/b", "a?b", "a#b", "a%2fb", "a b", "a..b", "@evil.example"} {
		if _, err := FillBlanks(address, map[string]string{"tenantId": bad}); err == nil {
			t.Errorf("took %q", bad)
		}
	}
}

func TestWhatNeedsAServer(t *testing.T) {
	needs := func(text string) string {
		m, err := ParseManifest([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(m.NeedsServer(), " ")
	}
	// A payment is asked about too, so its webhook isn't needed.
	if got := needs(payManifest); got != "" {
		t.Errorf("payments need %q", got)
	}
	if got := needs(strings.Replace(payManifest, `"payments":{"connection":"paypal","currencies":["USD"]},`, "", 1)); got != NeedsWebhooks {
		t.Errorf("other webhooks need %q", got)
	}
	if got := needs(signInManifest); got != NeedsSignIn {
		t.Errorf("signing in needs %q", got)
	}
}

func TestStorageNeedsLogicAndAConnection(t *testing.T) {
	const good = `{"format":1,"id":"bucket","name":"Bucket","version":"1.0.0","logic":{"entry":"logic/index.ts"},
	"connections":[{"id":"store","label":"Store","hosts":["example.com"],"auth":{"kind":"bearer","token":"key"},
		"fields":[{"key":"key","label":"Key","secret":true}]}],
	"storage":{"connection":"store"}}`
	if _, err := ParseManifest([]byte(good)); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ from, to, want string }{
		"other connection": {`"storage":{"connection":"store"}`, `"storage":{"connection":"nope"}`, "storage.connection"},
	} {
		_, err := ParseManifest([]byte(strings.Replace(good, c.from, c.to, 1)))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

package pluginrun

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

func sitePlugin(permissions ...string) *plugins.Loaded {
	return &plugins.Loaded{Manifest: plugins.Manifest{ID: "site", Name: "Site", Permissions: permissions}}
}

var testSite = Site{Name: "Food <Bank>", Accent: "#123456", Origin: "https://mf.example.org", Addresses: []string{"/donate"}}

func draw(t *testing.T, l *plugins.Loaded, raw string, site Site) (PageAnswer, error) {
	t.Helper()
	drawn, err := readPage(json.RawMessage(raw))
	if err != nil {
		return PageAnswer{}, err
	}
	return drawPage(l, drawn, site)
}

func TestPagePartsAreEscaped(t *testing.T) {
	answer, err := draw(t, sitePlugin(), `{"title":"Give <today>","parts":[
		{"type":"heading","text":"Hello <b>there</b>","level":9},
		{"type":"text","text":"One\nTwo <script>x()</script>"},
		{"type":"row","children":[{"type":"card","title":"Card","children":[{"type":"link","text":"Read","href":"/about"}]}]},
		{"type":"table","columns":[{"key":"name","label":"Name"}],"rows":[{"name":"<i>Ada</i>"}]},
		{"type":"form","title":"Volunteer","form":"/f/volunteer"}]}`, Site{Name: "Food <Bank>", Front: true, Origin: "https://mf.example.org"})
	if err != nil {
		t.Fatal(err)
	}
	body := string(answer.Body)
	for _, want := range []string{"<title>Give &lt;today&gt; · Food &lt;Bank&gt;</title>", `<h1 class="mf-heading">Hello &lt;b&gt;there&lt;/b&gt;</h1>`,
		"One<br>Two &lt;script&gt;", `<td>&lt;i&gt;Ada&lt;/i&gt;</td>`, `href="/f/volunteer">Open the form</a>`, `href="/login">Sign in</a>`} {
		if !strings.Contains(body, want) {
			t.Errorf("the page lacks %s:\n%s", want, body)
		}
	}
	if strings.Contains(body, "<script") {
		t.Errorf("a script got in:\n%s", body)
	}
	for _, bad := range []string{`{"title":"x"}`, `{"title":"x","parts":[{"type":"text"}],"html":"<p>"}`, `{"title":"","parts":[{"type":"text"}]}`,
		`{"title":"x","parts":[{"type":"video"}]}`, `{"title":"x","parts":[{"type":"image","src":"javascript:alert(1)"}]}`,
		`{"title":"x","parts":[{"type":"link","href":"javascript:alert(1)"}]}`, `{"title":"x","parts":[{"type":"form","form":"/login"}]}`,
		`{"title":"x","status":302,"parts":[{"type":"text"}]}`, `{"title":"x","parts":[{"type":"text"}],"headers":{}}`} {
		if _, err := readPage(json.RawMessage(bad)); err == nil {
			t.Errorf("%s was let through", bad)
		}
	}
}

func TestCustomPagesAreCleaned(t *testing.T) {
	answer, err := draw(t, sitePlugin(), `{"title":"Story","css":"p{color:red}",
		"html":"<h1>{{.name}}</h1><div class=\"bio\">{{html .bio}}</div><a href=\"{{.link}}\">x</a><a title=\"{{html .bio}}\">y</a><script>alert(1)</script><p onclick=\"x()\" style=\"color:blue\">t</p><img src=\"javascript:alert(1)\"><iframe src=\"/admin\"></iframe><meta http-equiv=\"refresh\" content=\"0;url=https://evil.example\"><form action=\"/donate\"><input name=\"amount\"></form><form action=\"/api/plugins/site/give\"></form>",
		"data":{"name":"<b>Ada</b>","bio":"<b>bold</b><script>bad()</script><a href=\"javascript:x\" onclick=\"y\">l</a><a href=\"https://example.org\">ok</a>","link":"javascript:alert(1)"}}`, testSite)
	if err != nil {
		t.Fatal(err)
	}
	body := string(answer.Body)
	for _, want := range []string{"<h1>&lt;b&gt;Ada&lt;/b&gt;</h1>", "<b>bold</b>", `<a href="https://example.org">ok</a>`, `style="color:blue"`,
		`<form action="/donate">`, "p{color:red}"} {
		if !strings.Contains(body, want) {
			t.Errorf("the page lacks %s:\n%s", want, body)
		}
	}
	for _, bad := range []string{"<script", "onclick", "javascript:", "<iframe", "http-equiv", "bad()"} {
		if strings.Contains(body, bad) {
			t.Errorf("%s got in:\n%s", bad, body)
		}
	}
	for raw, want := range map[string]string{
		`{"title":"x","html":"<form action=\"/donate\"><input type=\"password\" name=\"p\"></form>"}`:  "password box",
		`{"title":"x","html":"<form action=\"https://evil.example/steal\"><input name=\"a\"></form>"}`: "only send to the plugin's own",
		`{"title":"x","html":"<form><input name=\"a\"></form>"}`:                                       "needs an action",
		`{"title":"x","html":"<button formaction=\"/login\">Go</button>"}`:                             "only send to the plugin's own",
		`{"title":"x","html":"<p>hi</p>","script":"run()"}`:                                            "site.scripts permission",
		`{"title":"x","html":"<p>hi</p>","css":"</style><script>x()</script>"}`:                        "can't contain </style",
		`{"title":"x","html":"{{.missing.deeper"}`:                                                     "can't be read",
	} {
		if _, err := draw(t, sitePlugin(), raw, testSite); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", raw, err, want)
		}
	}
}

func TestPagesAreSandboxed(t *testing.T) {
	answer, err := draw(t, sitePlugin("http:api.example.com"), `{"title":"x","parts":[{"type":"text","text":"hi"}]}`, testSite)
	if err != nil {
		t.Fatal(err)
	}
	policy := answer.Policy
	for _, want := range []string{"default-src 'none'", "frame-ancestors 'none'", "base-uri 'none'",
		"form-action https://mf.example.org/api/plugins/site/ https://mf.example.org/donate", "img-src https://mf.example.org data: https://api.example.com",
		"sandbox allow-forms allow-popups allow-popups-to-escape-sandbox"} {
		if !strings.Contains(policy, want) {
			t.Errorf("the policy lacks %s: %s", want, policy)
		}
	}
	if strings.Contains(policy, "allow-scripts") || strings.Contains(policy, "allow-same-origin") || strings.Contains(policy, "script-src") {
		t.Errorf("a page without scripts may run them: %s", policy)
	}
	// A plugin that may run scripts on its pages runs only its own, and
	// they reach only its endpoints and its hosts.
	answer, err = draw(t, sitePlugin(plugins.SiteScripts), `{"title":"x","html":"<p id=\"n\">0</p>","script":"document.getElementById('n').textContent = 1"}`, testSite)
	if err != nil {
		t.Fatal(err)
	}
	body, policy := string(answer.Body), answer.Policy
	nonce := policy[strings.Index(policy, "'nonce-")+7:]
	nonce = nonce[:strings.Index(nonce, "'")]
	if !strings.Contains(body, `<script nonce="`+nonce+`">document.getElementById`) ||
		!strings.Contains(policy, "script-src 'nonce-"+nonce+"'") || !strings.Contains(policy, "connect-src https://mf.example.org/api/plugins/site/") ||
		!strings.Contains(policy, "allow-scripts") || strings.Contains(policy, "allow-same-origin") {
		t.Errorf("a page with a script:\n%s\n%s", policy, body)
	}
}

func TestDataHTMLKeepsOnlyFormatting(t *testing.T) {
	for in, want := range map[string]string{
		`<p>Hi <b>there</b></p>`:                         `<p>Hi <b>there</b></p>`,
		`<form action="/x"><input name="a">Words</form>`: `Words`,
		`<style>p{}</style><script>x()</script>Left`:     `Left`,
		`<a href="javascript:x()" onclick="y">l</a>`:     `<a>l</a>`,
		`<img src="https://e.org/a.png" onerror="x">`:    `<img src="https://e.org/a.png">`,
		`"quotes" & <i>ok</i>`:                           `&#34;quotes&#34; &amp; <i>ok</i>`,
	} {
		if got := cleanData(in); got != want {
			t.Errorf("%s = %s, want %s", in, got, want)
		}
	}
}

// Package plugins installs plugins: packages anyone can publish in a git
// repository, which an administrator installs by its address. A plugin's
// repository holds a manifest, mission-flow-plugin.json, at its root, and
// tagged releases. MissionFlow pins the exact commit it installed, so a
// release that changes later cannot slip in unnoticed.
//
// A plugin adds setup, which runs no code, and logic: JavaScript or
// TypeScript that runs in a locked box (see jsvm) and reaches data only
// through the permissions the administrator approved. Its logic can also
// draw screens: pages in MissionFlow's navigation, described by the code on
// the server and drawn by the web app with its own components.
package plugins

import (
	"encoding/json"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

// ManifestFile is where a plugin's manifest sits in its repository.
const ManifestFile = "mission-flow-plugin.json"

// Format is the manifest format this server reads.
const Format = 1

// Manifest is what a plugin says about itself.
type Manifest struct {
	// Format is the manifest format it was written for.
	Format int `json:"format"`
	// ID is the plugin's short name and its prefix: every object it adds is
	// named ID__something, so plugins cannot clash with each other or with
	// an organization's own objects.
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
	Author      string `json:"author,omitempty"`
	Homepage    string `json:"homepage,omitempty"`
	// MinMissionFlowVersion is the oldest MissionFlow the plugin works
	// with, such as v2026.12.21. A newer one is assumed to work too.
	MinMissionFlowVersion string `json:"minMissionFlowVersion,omitempty"`
	// Permissions are what the plugin's logic may do, such as
	// records.read:person. They are shown to the administrator before
	// installing.
	Permissions []string `json:"permissions,omitempty"`
	Setup       Setup    `json:"setup"`
	// Logic is the plugin's code and when it runs.
	Logic *Logic `json:"logic,omitempty"`
	// Screens are pages the plugin's logic draws, listed in the navigation.
	Screens []Screen `json:"screens,omitempty"`
	// Endpoints are web addresses the plugin's logic answers.
	Endpoints []Endpoint `json:"endpoints,omitempty"`
	// Connections are outside services the plugin's logic reaches with keys
	// an administrator saves.
	Connections []Connection `json:"connections,omitempty"`
	// Payments says the plugin takes payments on forms through one of its
	// connections.
	Payments *Payments `json:"payments,omitempty"`
}

// Connection is an outside service, such as a payment processor, that a
// plugin's logic reaches with keys an administrator saves. MissionFlow
// keeps the keys sealed and adds them to the plugin's requests to the
// connection's hosts itself, so the plugin's code never sees them.
//
// The code exports verify.<id>(), which looks up the account
// the keys belong to. MissionFlow remembers that account the first time,
// and keys for a different one need an administrator to confirm again.
type Connection struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// Hosts are the https hosts the keys are sent to.
	Hosts  []string          `json:"hosts"`
	Auth   ConnectionAuth    `json:"auth"`
	Fields []ConnectionField `json:"fields"`
	// Webhooks gives the connection an address the service can call when
	// something changes, such as a payment completing. A call there only
	// makes MissionFlow check with the service; it is not trusted itself.
	Webhooks bool `json:"webhooks,omitempty"`
}

// ConnectionAuth says how the keys go on a request. Each names fields by
// their key.
type ConnectionAuth struct {
	// Kind is bearer (Authorization: Bearer <token>), header (<header>:
	// <token>), basic (a user name and password) or oauth2 (a client id and
	// secret traded at tokenUrl for a token, which is then sent as bearer).
	Kind     string `json:"kind"`
	Token    string `json:"token,omitempty"`
	Header   string `json:"header,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	TokenURL string `json:"tokenUrl,omitempty"`
}

// ConnectionField is one value an administrator fills in for a connection.
type ConnectionField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Help  string `json:"help,omitempty"`
	// Secret values are sealed, never shown again, and never given to the
	// plugin's code. Other values the code may read, such as a location id.
	Secret bool `json:"secret,omitempty"`
	// Options makes the field a choice, such as sandbox or live.
	Options []string `json:"options,omitempty"`
	// Optional lets a setting be left blank. Secret values are always
	// required.
	Optional bool `json:"optional,omitempty"`
}

// How a connection's keys go on a request.
const (
	AuthBearer = "bearer"
	AuthHeader = "header"
	AuthBasic  = "basic"
	AuthOAuth2 = "oauth2"
)

// Payments says which connection a plugin takes payments through, and in
// which currencies. The code exports payments.start, payments.check and
// payments.refund.
type Payments struct {
	Connection string   `json:"connection"`
	Currencies []string `json:"currencies"`
}

// FindConnection is the plugin's connection with the id, or nil.
func (m Manifest) FindConnection(id string) *Connection {
	for i := range m.Connections {
		if m.Connections[i].ID == id {
			return &m.Connections[i]
		}
	}
	return nil
}

// HasHost is whether the connection's keys may go to the host.
func (c Connection) HasHost(host string) bool {
	return slices.Contains(c.Hosts, strings.ToLower(host))
}

// Screen is one page a plugin draws. Its code is screens.<id> in the
// plugin's logic: a render function, and the handlers its controls name.
type Screen struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Audience is who may open the screen: admins, the default, or
	// everyone signed in. An administrator can narrow everyone to chosen
	// profiles.
	Audience string `json:"audience,omitempty"`
	// Fetch lets the screen's code make web requests to the hosts the
	// plugin's http permissions name. Without it, only logic that runs in
	// the background can.
	Fetch bool `json:"fetch,omitempty"`
}

// Who may open a screen.
const (
	AudienceAdmins   = "admins"
	AudienceEveryone = "everyone"
)

// ForEveryone is true when people other than administrators may open the
// screen.
func (s Screen) ForEveryone() bool { return s.Audience == AudienceEveryone }

// Endpoint is a web address other systems can call, answered by the
// function endpoints.<id> in the plugin's logic. It is at
// /api/plugins/<plugin>/<id>, and stays off until an administrator turns it
// on.
type Endpoint struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Access is who may call it: holders of an API token, the default, or
	// anyone.
	Access string `json:"access,omitempty"`
	// Methods are the HTTP methods it answers; GET alone when none are
	// listed.
	Methods []string `json:"methods,omitempty"`
	// Write lets the code change records, send email and keep values for
	// the token's user. Without it the code only reads. A public endpoint
	// never writes.
	Write bool `json:"write,omitempty"`
}

// Who may call an endpoint.
const (
	AccessToken  = "token"
	AccessPublic = "public"
)

// endpointMethods are the methods an endpoint may answer.
var endpointMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

// IsPublic is true when anyone may call the endpoint, without a token.
func (e Endpoint) IsPublic() bool { return e.Access == AccessPublic }

// Answers are the methods the endpoint answers.
func (e Endpoint) Answers() []string {
	if len(e.Methods) == 0 {
		return []string{"GET"}
	}
	return e.Methods
}

// Grant is what an administrator allows by turning the endpoint on: who may
// call it and whether it writes. A release that changes either needs
// turning on again.
func (e Endpoint) Grant() string {
	switch {
	case e.IsPublic():
		return "public"
	case e.Write:
		return "token write"
	}
	return "token read"
}

// FindEndpoint is the plugin's endpoint with the id, or nil.
func (m Manifest) FindEndpoint(id string) *Endpoint {
	for i := range m.Endpoints {
		if m.Endpoints[i].ID == id {
			return &m.Endpoints[i]
		}
	}
	return nil
}

// checkEndpoints: each has a title, known methods, and, when anyone may
// call it, only reads.
func (m Manifest) checkEndpoints() error {
	if len(m.Endpoints) > 0 && m.Logic == nil {
		return api.BadRequest("A plugin's endpoints are answered by its logic: add logic with an entry file")
	}
	if len(m.Endpoints) > 20 {
		return api.BadRequest("A plugin can have up to 20 endpoints")
	}
	seen := map[string]bool{}
	for _, e := range m.Endpoints {
		switch {
		case !namePattern.MatchString(e.ID):
			return api.BadRequest("An endpoint's id must be letters, numbers and underscores, starting with a letter")
		case seen[e.ID]:
			return api.BadRequest("The endpoint '%s' is listed twice", e.ID)
		case strings.TrimSpace(e.Title) == "" || len(e.Title) > 60:
			return api.BadRequest("The endpoint '%s' needs a title of up to 60 characters", e.ID)
		case e.Access != "" && e.Access != AccessToken && e.Access != AccessPublic:
			return api.BadRequest("The endpoint '%s' has access '%s': use token or public", e.ID, e.Access)
		case e.IsPublic() && e.Write:
			return api.BadRequest("The endpoint '%s' is public, so it can't write", e.ID)
		case e.IsPublic() && !slices.Equal(e.Answers(), []string{"GET"}):
			return api.BadRequest("The endpoint '%s' is public, so it can only answer GET", e.ID)
		}
		for _, method := range e.Methods {
			if !slices.Contains(endpointMethods, method) {
				return api.BadRequest("The endpoint '%s' lists the method '%s': use GET, POST, PUT, PATCH or DELETE", e.ID, method)
			}
		}
		seen[e.ID] = true
	}
	return nil
}

// Logic is a plugin's code: an entry file, inside a folder of the
// repository, and the moments MissionFlow calls what it exports.
type Logic struct {
	// Entry is the file the code starts from, such as logic/index.ts. Every
	// file it imports must be in the same folder or below.
	Entry string `json:"entry"`
	// BeforeSave are the objects whose records are passed to the exported
	// beforeSave function before each save. It may change values or stop
	// the save with errors.
	BeforeSave []string `json:"beforeSave,omitempty"`
	// Events are the objects whose changes are passed to the exported
	// onEvent function, shortly after they happen.
	Events []string `json:"events,omitempty"`
	// Schedules run an exported function of schedules every hour or day.
	Schedules []Schedule `json:"schedules,omitempty"`
}

// Schedule runs schedules.<name> every hour or every day.
type Schedule struct {
	Name  string `json:"name"`
	Every string `json:"every"`
}

// How often a schedule may run.
const (
	EveryHour = "hour"
	EveryDay  = "day"
)

// Setup is what a plugin adds that runs no code. Each entry is the path of a
// JSON file in the repository.
type Setup struct {
	Objects []string `json:"objects,omitempty"`
}

var (
	idPattern      = regexp.MustCompile(`^[a-z][a-z0-9]{1,19}$`)
	namePattern    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,39}$`)
	versionPattern = regexp.MustCompile(`^v?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	// A permission is an action, and for most a target: records.read:person.
	permissionPattern = regexp.MustCompile(`^(records\.(read|write|delete)|email\.send|http)(:[A-Za-z0-9_.-]+)?$`)
)

// reservedIDs would read as MissionFlow's own.
var reservedIDs = []string{"mf", "mission", "missionflow", "system", "admin", "api", "core", "plugin", "plugins"}

// ParseManifest reads and checks a manifest.
func ParseManifest(data []byte) (Manifest, error) {
	var m Manifest
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&m); err != nil {
		return m, api.BadRequest("%s is not valid: %v", ManifestFile, err)
	}
	return m, m.Check()
}

// Check is the first problem with a manifest, or nil.
func (m Manifest) Check() error {
	switch {
	case m.Format != Format:
		return api.BadRequest("This plugin is written for manifest format %d; this MissionFlow reads format %d", m.Format, Format)
	case !idPattern.MatchString(m.ID):
		return api.BadRequest("The plugin id must be 2-20 lowercase letters and numbers, starting with a letter")
	case slices.Contains(reservedIDs, m.ID):
		return api.BadRequest("The plugin id '%s' is reserved", m.ID)
	case strings.TrimSpace(m.Name) == "" || len(m.Name) > 80:
		return api.BadRequest("The plugin needs a name of up to 80 characters")
	case !versionPattern.MatchString(m.Version):
		return api.BadRequest("The version must look like 1.2.3")
	case m.MinMissionFlowVersion != "" && !versionValid(m.MinMissionFlowVersion):
		return api.BadRequest("minMissionFlowVersion must look like v2026.12.21")
	case m.MinMissionFlowVersion != "" && !version.AtLeast(m.MinMissionFlowVersion):
		return api.BadRequest("This plugin needs MissionFlow %s or later; this is %s", m.MinMissionFlowVersion, version.Number)
	case len(m.Screens) > 0 && m.Logic == nil:
		return api.BadRequest("A plugin's screens are drawn by its logic: add logic with an entry file")
	case len(m.Setup.Objects) == 0 && m.Logic == nil:
		return api.BadRequest("The plugin adds nothing: list its objects under setup, or its logic")
	}
	for _, p := range m.Permissions {
		if !permissionPattern.MatchString(p) {
			return api.BadRequest("Unknown permission '%s'", p)
		}
		action, _, named := strings.Cut(p, ":")
		if action == DeletePermission {
			if named {
				return api.BadRequest("The permission records.delete names no object: the administrator selects them. Ask for records.delete alone")
			}
			continue
		}
		if action != "email.send" && !named {
			return api.BadRequest("The permission '%s' needs what it is for, such as %s:person or http:api.example.com", p, action)
		}
	}
	for _, file := range m.Setup.Objects {
		if !safePath(file) || path.Ext(file) != ".json" {
			return api.BadRequest("'%s' must be a .json file inside the plugin", file)
		}
	}
	seen := map[string]bool{}
	for _, screen := range m.Screens {
		switch {
		case !namePattern.MatchString(screen.ID):
			return api.BadRequest("A screen's id must be letters, numbers and underscores, starting with a letter")
		case seen[screen.ID]:
			return api.BadRequest("The screen '%s' is listed twice", screen.ID)
		case strings.TrimSpace(screen.Title) == "" || len(screen.Title) > 60:
			return api.BadRequest("The screen '%s' needs a title of up to 60 characters", screen.ID)
		case screen.Audience != "" && screen.Audience != AudienceAdmins && screen.Audience != AudienceEveryone:
			return api.BadRequest("The screen '%s' has audience '%s': use admins or everyone", screen.ID, screen.Audience)
		case screen.Fetch && !slices.ContainsFunc(m.Permissions, func(p string) bool { return strings.HasPrefix(p, "http:") }):
			return api.BadRequest("The screen '%s' makes web requests, which needs an http permission", screen.ID)
		}
		seen[screen.ID] = true
	}
	if err := m.checkEndpoints(); err != nil {
		return err
	}
	if err := m.checkConnections(); err != nil {
		return err
	}
	if m.Logic != nil {
		return m.checkLogic()
	}
	return nil
}

var (
	hostPattern     = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
	headerPattern   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]{0,39}$`)
	currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
)

// checkConnections: each connection names real hosts and fields, and its
// auth uses fields that are secret.
func (m Manifest) checkConnections() error {
	if len(m.Connections) > 0 && m.Logic == nil {
		return api.BadRequest("A plugin's connections are used by its logic: add logic with an entry file")
	}
	seen := map[string]bool{}
	for _, c := range m.Connections {
		switch {
		case !namePattern.MatchString(c.ID):
			return api.BadRequest("A connection's id must be letters, numbers and underscores, starting with a letter")
		case seen[c.ID]:
			return api.BadRequest("The connection '%s' is listed twice", c.ID)
		case strings.TrimSpace(c.Label) == "" || len(c.Label) > 60:
			return api.BadRequest("The connection '%s' needs a label of up to 60 characters", c.ID)
		case len(c.Hosts) == 0 || len(c.Hosts) > 10:
			return api.BadRequest("The connection '%s' needs 1 to 10 hosts its keys go to", c.ID)
		case len(c.Fields) == 0 || len(c.Fields) > 10:
			return api.BadRequest("The connection '%s' needs 1 to 10 fields", c.ID)
		}
		seen[c.ID] = true
		for _, host := range c.Hosts {
			if !hostPattern.MatchString(host) {
				return api.BadRequest("The connection '%s' lists '%s', which is not a host name in lowercase", c.ID, host)
			}
		}
		fields := map[string]ConnectionField{}
		for _, f := range c.Fields {
			switch {
			case !namePattern.MatchString(f.Key):
				return api.BadRequest("A field's key in the connection '%s' must be letters, numbers and underscores", c.ID)
			case fields[f.Key].Key != "":
				return api.BadRequest("The connection '%s' lists the field '%s' twice", c.ID, f.Key)
			case strings.TrimSpace(f.Label) == "" || len(f.Label) > 60:
				return api.BadRequest("The field '%s' in the connection '%s' needs a label of up to 60 characters", f.Key, c.ID)
			case f.Secret && len(f.Options) > 0:
				return api.BadRequest("The field '%s' in the connection '%s' can't be both secret and a choice", f.Key, c.ID)
			case f.Secret && f.Optional:
				return api.BadRequest("The secret field '%s' in the connection '%s' can't be optional", f.Key, c.ID)
			}
			fields[f.Key] = f
		}
		secret := func(key, what string) error {
			if f, ok := fields[key]; !ok || !f.Secret {
				return api.BadRequest("The connection '%s' needs its %s in a secret field", c.ID, what)
			}
			return nil
		}
		named := func(key, what string) error {
			if _, ok := fields[key]; !ok {
				return api.BadRequest("The connection '%s' needs its %s in one of its fields", c.ID, what)
			}
			return nil
		}
		var err error
		switch a := c.Auth; a.Kind {
		case AuthBearer:
			err = secret(a.Token, "token")
		case AuthHeader:
			if err = secret(a.Token, "token"); err == nil && !headerPattern.MatchString(a.Header) {
				err = api.BadRequest("The connection '%s' needs the header its token goes in", c.ID)
			}
		case AuthBasic, AuthOAuth2:
			if err = named(a.Username, "user name or client id"); err == nil {
				err = secret(a.Password, "password or client secret")
			}
			if err == nil && a.Kind == AuthOAuth2 {
				u, parseErr := url.Parse(a.TokenURL)
				if parseErr != nil || u.Scheme != "https" || !c.HasHost(u.Hostname()) {
					err = api.BadRequest("The connection '%s' needs a tokenUrl on https at one of its hosts", c.ID)
				}
			}
		default:
			err = api.BadRequest("The connection '%s' needs auth of kind bearer, header, basic or oauth2", c.ID)
		}
		if err != nil {
			return err
		}
	}
	if p := m.Payments; p != nil {
		switch {
		case m.Logic == nil:
			return api.BadRequest("A plugin takes payments with its logic: add logic with an entry file")
		case m.FindConnection(p.Connection) == nil:
			return api.BadRequest("payments.connection must name one of the plugin's connections")
		case len(p.Currencies) == 0:
			return api.BadRequest("payments.currencies must list the currencies it takes, such as USD")
		}
		for _, currency := range p.Currencies {
			if !currencyPattern.MatchString(currency) {
				return api.BadRequest("'%s' is not a currency code like USD", currency)
			}
		}
	}
	return nil
}

// FindScreen is the plugin's screen with the id, or nil.
func (m Manifest) FindScreen(id string) *Screen {
	for i := range m.Screens {
		if m.Screens[i].ID == id {
			return &m.Screens[i]
		}
	}
	return nil
}

// checkLogic: the entry is code in a folder, and every object a hook
// watches is the plugin's own or one its permissions cover.
func (m Manifest) checkLogic() error {
	l := m.Logic
	if !safePath(l.Entry) || !isCode(l.Entry) || path.Ext(l.Entry) == ".json" || path.Dir(l.Entry) == "." {
		return api.BadRequest("logic.entry must be a .ts or .js file inside a folder, such as logic/index.ts")
	}
	for _, object := range l.BeforeSave {
		if !m.owns(object) && !slices.Contains(m.Permissions, "records.write:"+object) {
			return api.BadRequest("Checking %s before it is saved needs the permission records.write:%s", object, object)
		}
	}
	for _, object := range l.Events {
		if !m.owns(object) && !m.Can("records.read", object) {
			return api.BadRequest("Watching %s for changes needs the permission records.read:%s", object, object)
		}
	}
	seen := map[string]bool{}
	for _, s := range l.Schedules {
		switch {
		case !namePattern.MatchString(s.Name):
			return api.BadRequest("A schedule's name must be letters, numbers and underscores, starting with a letter")
		case seen[s.Name]:
			return api.BadRequest("The schedule '%s' is listed twice", s.Name)
		case s.Every != EveryHour && s.Every != EveryDay:
			return api.BadRequest("The schedule '%s' must run every \"hour\" or every \"day\"", s.Name)
		}
		seen[s.Name] = true
	}
	return nil
}

// owns is an object the plugin added, by its prefix.
func (m Manifest) owns(object string) bool {
	return strings.HasPrefix(object, m.Prefix()) && len(object) > len(m.Prefix())
}

// Can is whether the plugin may take an action on an object: always on its
// own objects; on others, records.read is covered by records.write too.
func (m Manifest) Can(action, object string) bool {
	if m.owns(object) {
		return true
	}
	if slices.Contains(m.Permissions, action+":"+object) {
		return true
	}
	return action == "records.read" && slices.Contains(m.Permissions, "records.write:"+object)
}

func versionValid(text string) bool {
	_, ok := version.Parse(text)
	return ok
}

// Prefix starts the name of everything the plugin adds.
func (m Manifest) Prefix() string { return m.ID + "__" }

// safePath is a relative path that stays inside the repository.
func safePath(p string) bool {
	clean := path.Clean(p)
	return p != "" && clean == p && !path.IsAbs(p) && clean != "." && !strings.HasPrefix(clean, "../") && clean != ".."
}

// CheckObject refuses an object a plugin may not add: one without its
// prefix, or one that looks up another plugin's objects.
func (m Manifest) CheckObject(schema meta.ObjectSchema) error {
	if !strings.HasPrefix(schema.APIName, m.Prefix()) || len(schema.APIName) == len(m.Prefix()) {
		return api.BadRequest("The object '%s' must be named %ssomething", schema.APIName, m.Prefix())
	}
	for _, field := range schema.ReferenceFields() {
		target := ""
		if field.ReferenceTo != nil {
			target = *field.ReferenceTo
		}
		if strings.Contains(target, "__") && !strings.HasPrefix(target, m.Prefix()) {
			return api.BadRequest("'%s' looks up '%s', which belongs to another plugin", field.Label, target)
		}
	}
	return nil
}

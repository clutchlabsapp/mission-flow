// Package plugins installs plugins: packages anyone can publish in a git
// repository, which an administrator installs by its address. A plugin's
// repository holds a manifest, mission-flow-plugin.json, at its root, and
// tagged releases. Mission Flow pins the exact commit it installed, so a
// release that changes later cannot slip in unnoticed.
//
// A plugin adds setup, which runs no code, and logic: JavaScript or
// TypeScript that runs in a locked box (see jsvm) and reaches data only
// through the permissions the administrator approved. Its logic can also
// draw screens: pages in Mission Flow's navigation, described by the code on
// the server and drawn by the web app with its own components.
package plugins

import (
	"encoding/json"
	"fmt"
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
	// MinMissionFlowVersion is the oldest Mission Flow the plugin works
	// with, such as 0.1.0. A newer one is assumed to work too.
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

// Logic is a plugin's code: an entry file, inside a folder of the
// repository, and the moments Mission Flow calls what it exports.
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
	permissionPattern = regexp.MustCompile(`^(records\.(read|write)|email\.send|http)(:[A-Za-z0-9_.-]+)?$`)
)

// reservedIDs would read as Mission Flow's own.
var reservedIDs = []string{"mf", "mission", "missionflow", "system", "admin", "api", "core", "plugin", "plugins"}

// ParseManifest reads and checks a manifest.
func ParseManifest(data []byte) (Manifest, error) {
	var m Manifest
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&m); err != nil {
		return m, fail("%s is not valid: %v", ManifestFile, err)
	}
	return m, m.Check()
}

// Check is the first problem with a manifest, or nil.
func (m Manifest) Check() error {
	switch {
	case m.Format != Format:
		return fail("This plugin is written for manifest format %d; this Mission Flow reads format %d", m.Format, Format)
	case !idPattern.MatchString(m.ID):
		return fail("The plugin id must be 2-20 lowercase letters and numbers, starting with a letter")
	case slices.Contains(reservedIDs, m.ID):
		return fail("The plugin id '%s' is reserved", m.ID)
	case strings.TrimSpace(m.Name) == "" || len(m.Name) > 80:
		return fail("The plugin needs a name of up to 80 characters")
	case !versionPattern.MatchString(m.Version):
		return fail("The version must look like 1.2.3")
	case m.MinMissionFlowVersion != "" && !versionValid(m.MinMissionFlowVersion):
		return fail("minMissionFlowVersion must look like 0.1.0")
	case m.MinMissionFlowVersion != "" && !version.AtLeast(m.MinMissionFlowVersion):
		return fail("This plugin needs Mission Flow %s or later; this is %s", m.MinMissionFlowVersion, version.Number)
	case len(m.Screens) > 0 && m.Logic == nil:
		return fail("A plugin's screens are drawn by its logic: add logic with an entry file")
	case len(m.Setup.Objects) == 0 && m.Logic == nil:
		return fail("The plugin adds nothing: list its objects under setup, or its logic")
	}
	for _, p := range m.Permissions {
		if !permissionPattern.MatchString(p) {
			return fail("Unknown permission '%s'", p)
		}
		if action, _, _ := strings.Cut(p, ":"); action != "email.send" && !strings.Contains(p, ":") {
			return fail("The permission '%s' needs what it is for, such as %s:person or http:api.example.com", p, action)
		}
	}
	for _, file := range m.Setup.Objects {
		if !safePath(file) || path.Ext(file) != ".json" {
			return fail("'%s' must be a .json file inside the plugin", file)
		}
	}
	seen := map[string]bool{}
	for _, screen := range m.Screens {
		switch {
		case !namePattern.MatchString(screen.ID):
			return fail("A screen's id must be letters, numbers and underscores, starting with a letter")
		case seen[screen.ID]:
			return fail("The screen '%s' is listed twice", screen.ID)
		case strings.TrimSpace(screen.Title) == "" || len(screen.Title) > 60:
			return fail("The screen '%s' needs a title of up to 60 characters", screen.ID)
		case screen.Audience != "" && screen.Audience != AudienceAdmins && screen.Audience != AudienceEveryone:
			return fail("The screen '%s' has audience '%s': use admins or everyone", screen.ID, screen.Audience)
		case screen.Fetch && !slices.ContainsFunc(m.Permissions, func(p string) bool { return strings.HasPrefix(p, "http:") }):
			return fail("The screen '%s' makes web requests, which needs an http permission", screen.ID)
		}
		seen[screen.ID] = true
	}
	if m.Logic != nil {
		return m.checkLogic()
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
		return fail("logic.entry must be a .ts or .js file inside a folder, such as logic/index.ts")
	}
	for _, object := range l.BeforeSave {
		if !m.owns(object) && !slices.Contains(m.Permissions, "records.write:"+object) {
			return fail("Checking %s before it is saved needs the permission records.write:%s", object, object)
		}
	}
	for _, object := range l.Events {
		if !m.owns(object) && !m.Can("records.read", object) {
			return fail("Watching %s for changes needs the permission records.read:%s", object, object)
		}
	}
	seen := map[string]bool{}
	for _, s := range l.Schedules {
		switch {
		case !namePattern.MatchString(s.Name):
			return fail("A schedule's name must be letters, numbers and underscores, starting with a letter")
		case seen[s.Name]:
			return fail("The schedule '%s' is listed twice", s.Name)
		case s.Every != EveryHour && s.Every != EveryDay:
			return fail("The schedule '%s' must run every \"hour\" or every \"day\"", s.Name)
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
		return fail("The object '%s' must be named %ssomething", schema.APIName, m.Prefix())
	}
	for _, field := range schema.ReferenceFields() {
		target := ""
		if field.ReferenceTo != nil {
			target = *field.ReferenceTo
		}
		if strings.Contains(target, "__") && !strings.HasPrefix(target, m.Prefix()) {
			return fail("'%s' looks up '%s', which belongs to another plugin", field.Label, target)
		}
	}
	return nil
}

func fail(format string, args ...any) error {
	return api.Fail(400, fmt.Sprintf(format, args...))
}

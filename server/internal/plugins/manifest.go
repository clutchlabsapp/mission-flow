// Package plugins installs plugins: packages anyone can publish in a git
// repository, which an administrator installs by its address. A plugin's
// repository holds a manifest, mission-flow-plugin.json, at its root, and
// tagged releases. Mission Flow pins the exact commit it installed, so a
// release that changes later cannot slip in unnoticed.
//
// This first version installs setup only: new objects, which run no code.
// Logic and screens come later, and a manifest that asks for them is refused
// for now rather than half installed.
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
	// Logic and Screens are reserved for the plugin code still to come.
	Logic   json.RawMessage `json:"logic,omitempty"`
	Screens json.RawMessage `json:"screens,omitempty"`
}

// Setup is what a plugin adds that runs no code. Each entry is the path of a
// JSON file in the repository.
type Setup struct {
	Objects []string `json:"objects,omitempty"`
}

var (
	idPattern      = regexp.MustCompile(`^[a-z][a-z0-9]{1,19}$`)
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
	case len(m.Logic) > 0 || len(m.Screens) > 0:
		return fail("This plugin has logic or screens, which this version of Mission Flow cannot run yet")
	case len(m.Setup.Objects) == 0:
		return fail("The plugin adds nothing: list its objects under setup")
	}
	for _, p := range m.Permissions {
		if !permissionPattern.MatchString(p) {
			return fail("Unknown permission '%s'", p)
		}
	}
	for _, file := range m.Setup.Objects {
		if !safePath(file) || path.Ext(file) != ".json" {
			return fail("'%s' must be a .json file inside the plugin", file)
		}
	}
	return nil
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

package plugins

import (
	"regexp"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
)

// Page is a public page the plugin's logic draws: pages.<id>(request,
// context) returns it. Anyone can open it, signed in or not, once an
// administrator turns it on and gives it an address, which starts as the
// one the plugin suggests.
type Page struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Address is where the plugin suggests the page lives, such as /donate.
	Address string `json:"address"`
}

// SiteScripts lets a plugin's public pages run their own scripts.
const SiteScripts = "site.scripts"

// addressPattern is a page's address: lowercase words joined by hyphens,
// in up to four parts, such as /events/spring-fair. With no dots, it can't
// be one of the app's files.
var addressPattern = regexp.MustCompile(`^(/[a-z0-9][a-z0-9-]{0,39}){1,4}$`)

// ReservedAddresses are the first parts of addresses MissionFlow uses or
// keeps for itself. A page can't have one; and if a later version takes one
// a page already has, MissionFlow's wins and Setup says so.
var ReservedAddresses = []string{"api", "health", "assets", "embed", "account", "admin", "dashboards", "entries",
	"f", "help", "login", "logout", "o", "p", "reports", "reset-password", "views", "welcome", "home", "s",
	"setup", "settings", "sign-in", "signin", "auth", "oauth", "mfa", "plugins", "static", "index", "app"}

// CheckAddress is why an address can't be a page's, or nil.
func CheckAddress(address string) error {
	if !addressPattern.MatchString(address) {
		return api.BadRequest("'%s' isn't a page address: use lowercase letters, numbers and hyphens, such as /donate or /events/spring", address)
	}
	if AddressReserved(address) {
		return api.BadRequest("MissionFlow uses the address '%s' itself", address)
	}
	return nil
}

// AddressReserved is true when MissionFlow uses the address's first part.
func AddressReserved(address string) bool {
	first, _, _ := strings.Cut(strings.TrimPrefix(address, "/"), "/")
	return slices.Contains(ReservedAddresses, first)
}

// FindPage is the page with the id, or nil.
func (m Manifest) FindPage(id string) *Page {
	return findByID(m.Pages, func(x Page) string { return x.ID }, id)
}

// RunsScripts is true when the plugin's pages may run their own scripts.
func (m Manifest) RunsScripts() bool { return slices.Contains(m.Permissions, SiteScripts) }

func (m Manifest) checkPages() error {
	if len(m.Pages) > 0 && m.Logic == nil {
		return api.BadRequest("A plugin's pages are drawn by its logic: add logic with an entry file")
	}
	if len(m.Pages) > 20 {
		return api.BadRequest("A plugin can have up to 20 pages")
	}
	ids, addresses := map[string]bool{}, map[string]bool{}
	for _, p := range m.Pages {
		switch {
		case !namePattern.MatchString(p.ID):
			return api.BadRequest("A page's id must be letters, numbers and underscores, starting with a letter")
		case ids[p.ID]:
			return api.BadRequest("The page '%s' is listed twice", p.ID)
		case strings.TrimSpace(p.Title) == "" || len(p.Title) > 60:
			return api.BadRequest("The page '%s' needs a title of up to 60 characters", p.ID)
		case addresses[p.Address]:
			return api.BadRequest("Two pages suggest the address '%s'", p.Address)
		}
		if err := CheckAddress(p.Address); err != nil {
			return err
		}
		ids[p.ID], addresses[p.Address] = true, true
	}
	return nil
}

// findByID is the item in list with the id, or nil.
func findByID[T any](list []T, idOf func(T) string, id string) *T {
	if i := slices.IndexFunc(list, func(x T) bool { return idOf(x) == id }); i >= 0 {
		return &list[i]
	}
	return nil
}

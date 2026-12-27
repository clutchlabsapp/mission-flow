package pluginrun

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

// A plugin's screen is drawn on the server: screens.<id>.render(state,
// context) returns a list of nodes, which the web app draws with its own
// components. A control can name a handler, screens.<id>.<handler>(state,
// event, context), which the browser calls in the background when the
// control changes or is clicked; it returns the new state, and the screen is
// drawn again. The state is the plugin's own, kept by the browser between
// calls and signed, so a viewer cannot change it.

// Limits on a screen.
const (
	maxState    = 64 << 10
	maxNodes    = 2000
	maxDepth    = 12
	maxRows     = 500
	maxText     = 10_000
	screenOwner = "_mission-flow"
	screenKey   = "screens.signing-key"
)

var handlerPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,39}$`)

// ScreenEvent is a control that changed or was clicked.
type ScreenEvent struct {
	// Handler names the function to call, from the control's onChange or
	// onClick.
	Handler string `json:"handler"`
	// Name and Value are the control's, when it has them.
	Name  string `json:"name,omitempty"`
	Value any    `json:"value,omitempty"`
	// Values are every named input on the screen, as they stand.
	Values map[string]any `json:"values,omitempty"`
}

// ScreenRequest draws a screen: the first time with no state, then with
// the state and token the last draw gave, and the event that happened. The
// state travels as JSON text, which the browser keeps as it is, so the
// signature matches byte for byte.
type ScreenRequest struct {
	State string       `json:"state,omitempty"`
	Token string       `json:"token,omitempty"`
	Event *ScreenEvent `json:"event,omitempty"`
}

// ScreenView is a screen drawn.
type ScreenView struct {
	Plugin string `json:"plugin"`
	Screen string `json:"screen"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Token  string `json:"token"`
	View   []Node `json:"view"`
}

// Node is one piece of a screen. Which fields count depends on its type.
type Node struct {
	// Type is heading, text, alert, stats, table, kanban, calendar, grid,
	// select, input, button, link, row or card.
	Type  string `json:"type"`
	Text  string `json:"text,omitempty"`
	Title string `json:"title,omitempty"`
	// Level is a heading's size, 1 to 3.
	Level int `json:"level,omitempty"`
	// Tone colours text, an alert or a button: muted, info, success,
	// warning, danger, or primary for a button.
	Tone string `json:"tone,omitempty"`
	// Inputs: a select or input's name, label and value.
	Name      string   `json:"name,omitempty"`
	Label     string   `json:"label,omitempty"`
	Value     any      `json:"value,omitempty"`
	InputType string   `json:"inputType,omitempty"`
	Options   []Option `json:"options,omitempty"`
	OnChange  string   `json:"onChange,omitempty"`
	OnClick   string   `json:"onClick,omitempty"`
	Disabled  bool     `json:"disabled,omitempty"`
	// Stats are labelled figures.
	Items []Stat `json:"items,omitempty"`
	// A table's columns and rows. With object, a column marked link
	// links each row to its record, by the row's id. A kanban, a calendar
	// and a grid take their rows the same way: each row needs an id, and
	// the first column is its title.
	Columns []Column         `json:"columns,omitempty"`
	Rows    []map[string]any `json:"rows,omitempty"`
	Empty   string           `json:"empty,omitempty"`
	// Field is the row key a kanban puts each card in a lane by, or a
	// calendar's start: a date (YYYY-MM-DD) or a moment (RFC 3339). End is
	// a calendar's end, if any.
	Field string `json:"field,omitempty"`
	End   string `json:"end,omitempty"`
	// Lanes are a kanban's columns, in order.
	Lanes []Option `json:"lanes,omitempty"`
	// OnMove names the handler a kanban calls when a card moves, with the
	// value {id, to}. OnSave names the one a grid calls with its changed
	// rows, [{id, values}]. Without them, the cards and rows can't change.
	OnMove string `json:"onMove,omitempty"`
	OnSave string `json:"onSave,omitempty"`
	// Errors are a grid's rows that the last save refused, by id, with why.
	Errors map[string]string `json:"errors,omitempty"`
	// A link's record, or a table's object.
	Object string `json:"object,omitempty"`
	ID     string `json:"id,omitempty"`
	// Children of a row or card.
	Children []Node `json:"children,omitempty"`
}

// Option is one choice of a select.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Stat is one labelled figure.
type Stat struct {
	Label string `json:"label"`
	Value any    `json:"value"`
}

// Column is one column of a table, a kanban card or a grid. In a grid, a
// column marked edit is a box of its input type, or a list of its options.
type Column struct {
	Key       string   `json:"key"`
	Label     string   `json:"label"`
	Link      bool     `json:"link,omitempty"`
	Edit      bool     `json:"edit,omitempty"`
	InputType string   `json:"inputType,omitempty"`
	Options   []Option `json:"options,omitempty"`
}

var nodeTypes = map[string]bool{"heading": true, "text": true, "alert": true, "stats": true, "table": true,
	"kanban": true, "calendar": true, "grid": true, "select": true, "input": true, "button": true, "link": true, "row": true, "card": true}

var inputTypes = map[string]bool{"": true, "text": true, "number": true, "date": true, "email": true, "checkbox": true, "textarea": true}

var tones = map[string]bool{"": true, "muted": true, "info": true, "success": true, "warning": true, "danger": true, "primary": true}

// Screens are every screen of the active plugins, for the navigation.
type ScreenLink struct {
	Plugin     string `json:"plugin"`
	PluginName string `json:"pluginName"`
	Screen     string `json:"screen"`
	Title      string `json:"title"`
}

// ScreenLinks lists the screens of the active plugins the viewer may open.
func (r *Runner) ScreenLinks(ctx context.Context, viewer *auth.Context) ([]ScreenLink, error) {
	active, err := r.Active(ctx)
	if err != nil {
		return nil, err
	}
	links := []ScreenLink{}
	for _, l := range active {
		for i, s := range l.Manifest.Screens {
			if ok, err := r.mayOpen(ctx, l, &l.Manifest.Screens[i], viewer); err != nil {
				return nil, err
			} else if ok {
				links = append(links, ScreenLink{Plugin: l.Manifest.ID, PluginName: l.Manifest.Name, Screen: s.ID, Title: s.Title})
			}
		}
	}
	return links, nil
}

// mayOpen is true when the viewer is in the screen's audience: any
// administrator; anyone else only on a screen for everyone, and then only
// in the profiles the administrator chose, if they chose any.
func (r *Runner) mayOpen(ctx context.Context, l *plugins.Loaded, s *plugins.Screen, viewer *auth.Context) (bool, error) {
	if viewer.IsAdmin {
		return true, nil
	}
	if !s.ForEveryone() {
		return false, nil
	}
	profiles, err := r.ScreenProfiles(ctx, l.Manifest.ID, s.ID)
	if err != nil || profiles == nil {
		return err == nil, err
	}
	return viewer.ProfileID != nil && slices.Contains(profiles, *viewer.ProfileID), nil
}

// screenProfilesKey keeps the profiles an administrator narrowed a screen
// to. Plugin code cannot reach it: its keys all start kv. or viewer.
func screenProfilesKey(screenID string) string { return "screens." + screenID + ".profiles" }

// ScreenProfiles are the profiles a screen for everyone is narrowed to, or
// nil when it is not.
func (r *Runner) ScreenProfiles(ctx context.Context, pluginID, screenID string) ([]string, error) {
	raw, err := r.state(ctx, pluginID, screenProfilesKey(screenID))
	if raw == nil || err != nil {
		return nil, err
	}
	var profiles []string
	return profiles, json.Unmarshal(raw, &profiles)
}

// SetScreenProfiles narrows a screen for everyone to the profiles given,
// or, with nil, opens it to everyone again.
func (r *Runner) SetScreenProfiles(ctx context.Context, pluginID, screenID string, profiles []string) error {
	l, s, err := r.findScreen(ctx, pluginID, screenID)
	if err != nil {
		return err
	}
	if !s.ForEveryone() {
		return api.Fail(http.StatusBadRequest, "Only administrators can open this screen; the plugin does not offer it to others")
	}
	raw := must.Get(json.Marshal(profiles))
	return r.setState(ctx, l.Manifest.ID, screenProfilesKey(screenID), raw, "", 0)
}

// Screen draws one of a plugin's screens for a viewer, after running the
// event's handler if there is one. The code acts with what both the plugin
// and the viewer may do, as the viewer.
func (r *Runner) Screen(ctx context.Context, viewer *auth.Context, pluginID, screenID string, req ScreenRequest) (ScreenView, error) {
	l, screen, err := r.findScreen(ctx, pluginID, screenID)
	if err != nil {
		return ScreenView{}, err
	}
	if ok, err := r.mayOpen(ctx, l, screen, viewer); err != nil {
		return ScreenView{}, err
	} else if !ok {
		return ScreenView{}, api.Fail(http.StatusNotFound, "No such screen")
	}
	view := ScreenView{Plugin: pluginID, Screen: screenID, Title: screen.Title, State: "null"}
	key, err := r.signingKey(ctx)
	if err != nil {
		return view, err
	}
	if req.State != "" {
		if !hmac.Equal([]byte(sign(key, pluginID, screenID, viewer.UserID, req.State)), []byte(req.Token)) {
			return view, api.Fail(http.StatusConflict, "This screen changed while it was open. Open it again")
		}
		view.State = req.State
	}
	caller := Intersect(viewer, Caller(l), l.Manifest.ID)
	hosts := r.hosts(l, caller, readWrite, &onScreen{viewer: viewer, screen: screen})
	who := map[string]any{"user": map[string]any{"id": viewer.UserID, "name": viewer.Name, "email": viewer.Email,
		"isAdmin": viewer.IsAdmin}}
	base := "screens." + screenID + "."

	if e := req.Event; e != nil {
		if !handlerPattern.MatchString(e.Handler) || e.Handler == "render" {
			return view, api.Fail(http.StatusBadRequest, "No such handler")
		}
		value, err := r.run(ctx, l, base+e.Handler, base+e.Handler, []any{json.RawMessage(view.State), e, who}, hosts, ActionTime)
		if err != nil {
			return view, screenFailed(l, err)
		}
		if len(value) > 0 && string(value) != "null" {
			view.State = string(value)
		}
	}
	if len(view.State) > maxState {
		return view, screenFailed(l, fmt.Errorf("its state is larger than %d KB", maxState>>10))
	}
	value, err := r.run(ctx, l, base+"render", base+"render", []any{json.RawMessage(view.State), who}, hosts, ActionTime)
	if err != nil {
		return view, screenFailed(l, err)
	}
	if view.View, err = readView(value); err != nil {
		r.queueLogs(logBatch{pluginID: pluginID, hook: base + "render", logs: []jsvm.Log{{Level: "error", Message: err.Error()}}})
		return view, screenFailed(l, err)
	}
	view.Token = sign(key, pluginID, screenID, viewer.UserID, view.State)
	return view, nil
}

func (r *Runner) findScreen(ctx context.Context, pluginID, screenID string) (*plugins.Loaded, *plugins.Screen, error) {
	active, err := r.Active(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, l := range active {
		if l.Manifest.ID != pluginID {
			continue
		}
		if s := l.Manifest.FindScreen(screenID); s != nil {
			return l, s, nil
		}
	}
	return nil, nil, api.Fail(http.StatusNotFound, "No such screen")
}

func screenFailed(l *plugins.Loaded, err error) error {
	return api.Fail(http.StatusUnprocessableEntity, fmt.Sprintf("The %s plugin could not draw this screen: %s",
		l.Manifest.Name, message(err)))
}

// Intersect is a viewer acting through a plugin: as the viewer, with only
// what both may do on each object, and the viewer's field rules.
// Changes are marked as made through the plugin, via.
func Intersect(viewer, plugin *auth.Context, via string) *auth.Context {
	perms := meta.PermissionSet{Objects: map[string]meta.ObjectPermission{}, Fields: map[string]meta.FieldAccess{}}
	if !viewer.IsAdmin {
		for key, access := range viewer.Permissions.Fields {
			perms.Fields[key] = access
		}
	}
	for object, p := range plugin.Permissions.Objects {
		v := viewer.Object(object)
		perms.Objects[object] = meta.ObjectPermission{Create: p.Create && v.Create, Read: p.Read && v.Read,
			Edit: p.Edit && v.Edit, Delete: p.Delete && v.Delete, ViewAll: p.ViewAll && v.ViewAll,
			ModifyAll: p.ModifyAll && v.ModifyAll}
	}
	return &auth.Context{UserID: viewer.UserID, Name: viewer.Name, Email: viewer.Email, ProfileID: viewer.ProfileID,
		Permissions: perms, Groups: viewer.Groups, Via: via}
}

// readView checks what render returned: known node types and fields,
// within limits.
func readView(value json.RawMessage) ([]Node, error) {
	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.DisallowUnknownFields()
	var nodes []Node
	if err := decoder.Decode(&nodes); err != nil {
		return nil, fmt.Errorf("render must return a list of screen pieces: %v", err)
	}
	count := 0
	return nodes, checkNodes(nodes, 1, &count)
}

func checkNodes(nodes []Node, depth int, count *int) error {
	if depth > maxDepth {
		return fmt.Errorf("the screen nests more than %d deep", maxDepth)
	}
	for i := range nodes {
		n := &nodes[i]
		if *count++; *count > maxNodes {
			return fmt.Errorf("the screen has more than %d pieces", maxNodes)
		}
		switch {
		case !nodeTypes[n.Type]:
			return fmt.Errorf("unknown screen piece '%s'", n.Type)
		case !tones[n.Tone]:
			return fmt.Errorf("unknown tone '%s'", n.Tone)
		case !inputTypes[n.InputType]:
			return fmt.Errorf("unknown input type '%s'", n.InputType)
		case !handlerName(n.OnChange), !handlerName(n.OnClick), !handlerName(n.OnMove), !handlerName(n.OnSave):
			return errors.New("a handler's name must be letters, numbers and underscores")
		case len(n.Rows) > maxRows:
			return fmt.Errorf("a table may show at most %d rows", maxRows)
		case len(n.Text) > maxText:
			return fmt.Errorf("a text is longer than %d characters", maxText)
		}
		if err := checkLayout(n); err != nil {
			return err
		}
		if n.Type == "heading" && (n.Level < 1 || n.Level > 3) {
			n.Level = 2
		}
		if err := checkNodes(n.Children, depth+1, count); err != nil {
			return err
		}
	}
	return nil
}

func handlerName(name string) bool { return name == "" || handlerPattern.MatchString(name) }

// checkLayout checks what a kanban, a calendar and a grid need: columns, a
// field to sort cards or days by, lanes, ids, and boxes of known kinds.
func checkLayout(n *Node) error {
	if n.Type != "kanban" && n.Type != "calendar" && n.Type != "grid" {
		return nil
	}
	switch {
	case len(n.Columns) == 0:
		return fmt.Errorf("a %s needs columns, the first naming each row", n.Type)
	case n.Type != "grid" && n.Field == "":
		return fmt.Errorf("a %s needs a field to place its rows by", n.Type)
	case n.Type == "kanban" && len(n.Lanes) == 0:
		return errors.New("a kanban needs lanes")
	case (n.OnMove != "" || n.OnSave != "") && n.Name == "":
		return fmt.Errorf("a %s that changes needs a name", n.Type)
	}
	for _, c := range n.Columns {
		if !inputTypes[c.InputType] {
			return fmt.Errorf("unknown input type '%s'", c.InputType)
		}
	}
	for _, row := range n.Rows {
		if id, ok := row["id"].(string); !ok || id == "" {
			return fmt.Errorf("every row of a %s needs an id", n.Type)
		}
	}
	return nil
}

// signingKey is the secret screen states are signed with. With
// ENCRYPTION_KEY set it is derived from that and never stored, and any key
// kept from before is deleted. Without one, a key is made once and kept in
// the database, so every server signs alike.
func (r *Runner) signingKey(ctx context.Context) ([]byte, error) {
	r.mu.Lock()
	key := r.key
	r.mu.Unlock()
	if key != nil {
		return key, nil
	}
	if derived := r.Cipher.SigningKey("plugin-screens"); derived != nil {
		if _, err := r.DB.Write.ExecContext(ctx, `DELETE FROM plugin_state WHERE plugin_id = $1 AND key = $2`,
			screenOwner, screenKey); err != nil {
			return nil, err
		}
		r.mu.Lock()
		r.key = derived
		r.mu.Unlock()
		return derived, nil
	}
	raw, err := r.state(ctx, screenOwner, screenKey)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		fresh := make([]byte, 32)
		must.Get(rand.Read(fresh))
		encoded := must.Get(json.Marshal(hex.EncodeToString(fresh)))
		if _, err := r.claimState(ctx, screenOwner, screenKey, nil, encoded); err != nil {
			return nil, err
		}
		if raw, err = r.state(ctx, screenOwner, screenKey); err != nil || raw == nil {
			return nil, errors.Join(err, errors.New("the screen key was not kept"))
		}
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return nil, err
	}
	if key, err = hex.DecodeString(text); err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.key = key
	r.mu.Unlock()
	return key, nil
}

func sign(key []byte, pluginID, screenID, userID, state string) string {
	mac := hmac.New(sha256.New, key)
	for _, part := range []string{pluginID, screenID, userID} {
		mac.Write([]byte(part))
		mac.Write([]byte{0})
	}
	mac.Write([]byte(state))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

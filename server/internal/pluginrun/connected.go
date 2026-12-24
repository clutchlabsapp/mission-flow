package pluginrun

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

// Connections is the store of plugins' connection keys.
func (r *Runner) Connections() connections.Store {
	return connections.Store{DB: r.DB, Cipher: r.Cipher}
}

// candidateKey carries keys an administrator typed but hasn't saved, so
// the plugin can check them before they are.
type candidateKey struct{}

func withCandidate(ctx context.Context, c *connections.Connection) context.Context {
	return context.WithValue(ctx, candidateKey{}, c)
}

// connection is the plugin's saved connection, or the candidate being
// checked.
func (r *Runner) connection(ctx context.Context, l *plugins.Loaded, id string) (*plugins.Connection, *connections.Connection, error) {
	def := l.Manifest.FindConnection(id)
	if def == nil {
		return nil, nil, fmt.Errorf("this plugin has no connection '%s'", id)
	}
	if c, ok := ctx.Value(candidateKey{}).(*connections.Connection); ok && c.PluginID == l.Manifest.ID && c.ConnectionID == id {
		return def, c, nil
	}
	c, err := r.Connections().Find(ctx, l.Manifest.ID, id)
	if err != nil {
		return nil, nil, err
	}
	return def, c, nil
}

// connectionInfo is what a plugin's code may read about a connection:
// whether it is set up, its settings that aren't secret, and its account.
func (r *Runner) connectionInfo(ctx context.Context, l *plugins.Loaded, id string) (any, error) {
	_, c, err := r.connection(ctx, l, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return map[string]any{"ready": false, "settings": map[string]string{}}, nil
	}
	return map[string]any{"ready": true, "settings": c.Settings, "accountId": c.AccountID, "accountName": c.AccountName}, nil
}

// connectedFetch makes a request with a connection's keys.
func (r *Runner) connectedFetch(ctx context.Context, l *plugins.Loaded, url string, options fetchOptions) (any, error) {
	def, c, err := r.connection(ctx, l, options.Connection)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, fmt.Errorf("the %s connection isn't set up: an administrator adds its keys under Setup › Plugins", def.Label)
	}
	if def.Auth.Kind == plugins.AuthSignIn {
		return nil, fmt.Errorf("the %s keys only sign people in", def.Label)
	}
	return r.fetchConnected(ctx, *def, c, url, options)
}

// connectionHosts are what code working one connection may use: it reads
// records at most, and reaches the web only through that connection.
func (r *Runner) connectionHosts(l *plugins.Loaded, connectionID string) map[string]jsvm.Host {
	hosts := r.hosts(l, Caller(l), readOnly, nil)
	hosts["connections.get"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var id string
		if err := args(raw, &id); err != nil {
			return nil, err
		}
		return r.connectionInfo(ctx, l, id)
	}
	hosts["http.fetch"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var url string
		var options fetchOptions
		if err := args(raw, &url, &options); err != nil {
			return nil, err
		}
		if options.Connection != connectionID {
			return nil, fmt.Errorf("here, requests go only through the %s connection", connectionID)
		}
		return r.connectedFetch(ctx, l, url, options)
	}
	return hosts
}

// Account is who a connection's keys belong to, as the plugin read it.
type Account struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// VerifyConnection runs the plugin's verify.<connection id> with keys an
// administrator typed, and says which account they belong to.
func (r *Runner) VerifyConnection(ctx context.Context, pluginID string, candidate *connections.Connection) (Account, error) {
	// Keys can be saved before the plugin is turned on.
	l, err := r.find(ctx, pluginID, true)
	if err != nil {
		return Account{}, err
	}
	ctx = withCandidate(ctx, candidate)
	function := "verify." + candidate.ConnectionID
	raw, err := r.run(ctx, l, function, function, nil, r.connectionHosts(l, candidate.ConnectionID), ActionTime)
	if err != nil {
		return Account{}, api.Fail(http.StatusBadRequest, "the keys couldn't be checked: "+message(err))
	}
	var account Account
	if json.Unmarshal(raw, &account) != nil || strings.TrimSpace(account.ID) == "" {
		return Account{}, api.Fail(http.StatusBadRequest, "the plugin didn't say which account the keys belong to")
	}
	account.ID, account.Name = strings.TrimSpace(account.ID), strings.TrimSpace(account.Name)
	if len(account.ID) > 200 || len(account.Name) > 200 {
		return Account{}, api.Fail(http.StatusBadRequest, "the plugin gave an account id or name over 200 characters")
	}
	return account, nil
}

// loaded is a plugin with logic that is turned on.
func (r *Runner) loaded(ctx context.Context, pluginID string) (*plugins.Loaded, error) {
	return r.find(ctx, pluginID, false)
}

// find is an installed plugin with logic; one that is off only when off
// is true.
func (r *Runner) find(ctx context.Context, pluginID string, off bool) (*plugins.Loaded, error) {
	installed, err := r.Installed(ctx)
	if err != nil {
		return nil, err
	}
	for _, l := range installed {
		if l.Manifest.ID != pluginID {
			continue
		}
		if !l.Enabled && !off {
			return nil, api.Fail(http.StatusConflict, fmt.Sprintf("the plugin '%s' is turned off", pluginID))
		}
		return l, nil
	}
	return nil, api.Fail(http.StatusConflict, fmt.Sprintf("the plugin '%s' isn't installed or has no logic", pluginID))
}

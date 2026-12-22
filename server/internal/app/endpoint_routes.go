package app

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Plugins' endpoints: web addresses other systems call, answered by a
// plugin's code, and the administrator's switch for each.
func (a *App) endpointRoutes(router *api.Router) {
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		router.HandleWriter(method+" "+endpointPath("{plugin}", "{endpoint}"), a.callEndpoint)
	}
	router.Handle("GET /api/admin/plugins/{id}/endpoints", a.pluginEndpoints)
	router.Handle("PUT /api/admin/plugins/{id}/endpoints/{endpoint}", a.setPluginEndpoint)
}

func endpointPath(pluginID, endpointID string) string {
	return "/api/plugins/" + pluginID + "/" + endpointID
}

// callEndpoint checks the caller, then hands the request to the plugin. A
// browser session never counts: only a token does, so another site cannot
// make a signed-in person's browser call an endpoint as them.
func (a *App) callEndpoint(w http.ResponseWriter, r *http.Request) (any, error) {
	l, endpoint, err := a.Plugins.OpenEndpoint(r.Context(), r.PathValue("plugin"), r.PathValue("endpoint"))
	if err != nil {
		return nil, err
	}
	var caller *auth.Context
	key := "address " + a.ClientIP(r)
	if !endpoint.IsPublic() {
		if caller = auth.From(r); caller == nil || !caller.IsToken() {
			w.Header().Set("WWW-Authenticate", "Bearer")
			return nil, api.Fail(http.StatusUnauthorized, "This address needs an API token")
		}
		key = "token " + *caller.TokenID
	}
	if !a.EndpointLimiter.Allow(l.Manifest.ID + " " + endpoint.ID + " " + key) {
		w.Header().Set("Retry-After", "60")
		return nil, api.Fail(http.StatusTooManyRequests, "Too many calls. Try again in a minute")
	}
	methods := endpoint.Answers()
	if !slices.Contains(methods, r.Method) && !(r.Method == http.MethodHead && slices.Contains(methods, http.MethodGet)) {
		w.Header().Set("Allow", strings.Join(methods, ", "))
		return nil, api.Fail(http.StatusMethodNotAllowed, "This address answers "+strings.Join(methods, ", "))
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, pluginrun.MaxEndpointRequest))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, api.Fail(http.StatusRequestEntityTooLarge, "Payload Too Large")
		}
		return nil, api.Fail(http.StatusBadRequest, "The request could not be read")
	}
	response, err := a.Plugins.Endpoint(r.Context(), l, endpoint, caller, pluginrun.NewEndpointRequest(r, string(body)))
	if err != nil {
		return nil, err
	}
	headers := w.Header()
	headers.Set("Cache-Control", "no-store")
	for name, value := range response.Headers {
		headers.Set(name, value)
	}
	// Opened as a page, the answer can load and run nothing.
	headers.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; sandbox")
	w.WriteHeader(response.Status)
	if len(response.Body) > 0 && response.Status != http.StatusNoContent && response.Status != http.StatusNotModified {
		w.Write(response.Body)
	}
	return api.Written{}, nil
}

// endpointView is an endpoint as the admin screen shows it.
type endpointView struct {
	plugins.Endpoint
	On  bool   `json:"on"`
	URL string `json:"url"`
}

type endpointList struct {
	Endpoints []endpointView      `json:"endpoints"`
	Calls     []pluginrun.LogLine `json:"calls"`
}

// pluginEndpoints lists an installed plugin's endpoints, with their recent
// calls.
func (a *App) pluginEndpoints(r *http.Request) (any, error) {
	p, err := a.installedPluginFor(r, meta.AdminPlugins, meta.AdminOversight)
	if err != nil {
		return nil, err
	}
	list := endpointList{Endpoints: []endpointView{}}
	for _, e := range p.Manifest.Endpoints {
		on, err := a.Plugins.EndpointOn(r.Context(), p.PluginID, e)
		if err != nil {
			return nil, err
		}
		list.Endpoints = append(list.Endpoints, endpointView{Endpoint: e, On: on,
			URL: a.siteOrigin(r) + endpointPath(p.PluginID, e.ID)})
	}
	list.Calls, err = pluginrun.Calls(r.Context(), a.DB, p.PluginID, 50)
	return list, err
}

// setPluginEndpoint turns one endpoint on or off. The administrator sends
// back the access and writing they were shown, so a plugin updated in the
// meantime cannot have something else turned on.
func (a *App) setPluginEndpoint(r *http.Request) (any, error) {
	p, err := a.installedPlugin(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		On     bool   `json:"on"`
		Access string `json:"access"`
		Write  bool   `json:"write"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	e := p.Manifest.FindEndpoint(r.PathValue("endpoint"))
	if e == nil {
		return nil, api.Fail(http.StatusNotFound, "No such endpoint")
	}
	if input.On && (plugins.Endpoint{Access: input.Access, Write: input.Write}).Grant() != e.Grant() {
		return nil, api.Fail(http.StatusConflict, "This endpoint changed since it was shown to you. Open the list again")
	}
	if err := a.Plugins.SetEndpoint(r.Context(), p.PluginID, *e, input.On); err != nil {
		return nil, err
	}
	action := store.AuditPluginEndpointOff
	if input.On {
		action = store.AuditPluginEndpointOn
	}
	a.Audit(r, action, AuditOptions{Target: "plugin", TargetID: p.PluginID,
		Detail: map[string]any{"name": p.Name, "endpoint": e.ID, "public": e.IsPublic(), "write": e.Write}})
	return endpointView{Endpoint: *e, On: input.On, URL: a.siteOrigin(r) + endpointPath(p.PluginID, e.ID)}, nil
}

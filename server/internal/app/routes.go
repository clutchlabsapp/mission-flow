package app

import (
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

// Handler is the whole server: CORS around everything, and the caller worked
// out for API routes only, so serving the web app's files touches no database.
func (a *App) Handler() http.Handler {
	router := a.router()
	authenticated := a.Authenticate(router)
	return api.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			authenticated.ServeHTTP(w, r)
			return
		}
		router.ServeHTTP(w, r)
	}))
}

// router is every route, without authentication or CORS around it.
func (a *App) router() *api.Router {
	router := api.NewRouter(a.API)
	router.Handle("GET /health", func(*http.Request) (any, error) {
		return map[string]string{"status": "ok", "version": version.Number}, nil
	})
	a.authRoutes(router)
	a.metadataRoutes(router)
	a.recordRoutes(router)
	a.attachmentRoutes(router)
	a.commentRoutes(router)
	a.recycleBinRoutes(router)
	a.objectRoutes(router)
	a.layoutRoutes(router)
	a.userRoutes(router)
	a.tokenRoutes(router)
	a.auditRoutes(router)
	a.brandingRoutes(router)
	a.importRoutes(router)
	a.formRoutes(router)
	a.formEntryRoutes(router)
	a.helpRoutes(router)
	a.viewRoutes(router)
	a.formViewRoutes(router)
	a.dashboardRoutes(router)
	a.eventRoutes(router)
	a.emailRoutes(router)
	a.pluginRoutes(router)
	a.recordEmailRoutes(router)
	return router
}

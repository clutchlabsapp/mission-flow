package app

import (
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
)

// The comment feed on a record.
func (a *App) commentRoutes(router *api.Router) {
	router.Handle("GET /api/records/{object}/{id}/comments", a.listComments)
	router.Handle("POST /api/records/{object}/{id}/comments", a.together((*App).postComment))
	router.Handle("DELETE /api/records/{object}/{id}/comments/{commentId}", a.deleteComment)
}

func (a *App) listComments(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	return service.Comments(r.Context(), schema, r.PathValue("id"))
}

func (a *App) postComment(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		Body string `json:"body"`
	}
	if err := api.DecodeRequired(r, &input, "body"); err != nil {
		return nil, err
	}
	return service.PostComment(r.Context(), schema, r.PathValue("id"), input.Body)
}

func (a *App) deleteComment(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	return nil, service.DeleteComment(r.Context(), schema, r.PathValue("id"), r.PathValue("commentId"))
}

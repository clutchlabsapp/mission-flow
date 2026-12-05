package app

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/api"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/events"
)

// The change feed integrations poll with a cursor, and each record's
// field history.
func (a *App) eventRoutes(router *api.Router) {
	router.Handle("GET /api/events", a.listEvents)
	router.Handle("GET /api/events/cursor", a.eventCursor)
	router.Handle("GET /api/records/{object}/{id}/history", a.recordHistory)
}

func (a *App) feed(r *http.Request) (events.Feed, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return events.Feed{}, err
	}
	return events.Feed{DB: a.DB, Cipher: a.Cipher, Caller: caller,
		Lag: time.Duration(a.Config.EventLagSeconds * float64(time.Second))}, nil
}

// listEvents takes ?after= (the last id handled), ?limit=, and comma
// separated ?object= and ?type= filters.
func (a *App) listEvents(r *http.Request) (any, error) {
	feed, err := a.feed(r)
	if err != nil {
		return nil, err
	}
	params := r.URL.Query()
	query := events.Query{Objects: commaList(params.Get("object")), Types: commaList(params.Get("type"))}
	if text := params.Get("after"); text != "" {
		if query.After, err = strconv.ParseInt(text, 10, 64); err != nil {
			return nil, api.Fail(http.StatusBadRequest, "'after' must be an event id")
		}
	}
	if text := params.Get("limit"); text != "" {
		if query.Limit, err = strconv.Atoi(text); err != nil {
			return nil, api.Fail(http.StatusBadRequest, "'limit' must be a whole number")
		}
	}
	return feed.Read(r.Context(), query)
}

func (a *App) eventCursor(r *http.Request) (any, error) {
	feed, err := a.feed(r)
	if err != nil {
		return nil, err
	}
	cursor, err := feed.Cursor(r.Context())
	return map[string]int64{"cursor": cursor}, err
}

func commaList(text string) []string {
	var out []string
	for _, part := range strings.Split(text, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func (a *App) recordHistory(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	return service.History(r.Context(), schema, r.PathValue("id"), page, size)
}

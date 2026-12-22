package app

import (
	"errors"
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/jobs"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Scheduled jobs, which admins see and manage but don't make, and the
// organization's time zone their times of day are in.
func (a *App) jobRoutes(router *api.Router) {
	router.Handle("GET /api/admin/jobs", a.adminJobs)
	router.Handle("PUT /api/admin/jobs/{id}", a.updateJob)
	router.Handle("POST /api/admin/jobs/{id}/run", a.runJob)
	router.Handle("GET /api/admin/time-zone", a.adminTimeZone)
	router.Handle("PUT /api/admin/time-zone", a.updateTimeZone)
}

func (a *App) scheduler(r *http.Request) (*jobs.Scheduler, error) {
	if _, err := auth.RequireType(r, meta.AdminOperations); err != nil {
		return nil, err
	}
	if a.Jobs == nil {
		return nil, api.Fail(http.StatusServiceUnavailable, "Background jobs aren't running on this server")
	}
	return a.Jobs, nil
}

func (a *App) adminJobs(r *http.Request) (any, error) {
	s, err := a.scheduler(r)
	if err != nil {
		return nil, err
	}
	list, err := s.List(r.Context())
	if err != nil {
		return nil, err
	}
	zone, err := store.TimeZone(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	return map[string]any{"timeZone": zone, "jobs": list}, nil
}

func jobFailure(err error) error {
	switch {
	case errors.Is(err, jobs.ErrUnknownJob):
		return api.Fail(http.StatusNotFound, "Job not found")
	case errors.Is(err, jobs.ErrRunning):
		return api.Fail(http.StatusConflict, "The job is running now")
	case errors.Is(err, jobs.ErrBadSchedule):
		return api.Fail(http.StatusBadRequest, err.Error())
	}
	return err
}

func (a *App) updateJob(r *http.Request) (any, error) {
	s, err := a.scheduler(r)
	if err != nil {
		return nil, err
	}
	var change jobs.Change
	if err := api.Decode(r, &change); err != nil {
		return nil, err
	}
	status, err := s.Update(r.Context(), r.PathValue("id"), change)
	if err != nil {
		return nil, jobFailure(err)
	}
	a.Audit(r, store.AuditJobUpdated, AuditOptions{Target: "job", TargetID: status.ID, Detail: map[string]any{
		"name": status.Name, "paused": status.Paused, "schedule": status.Schedule, "custom": status.Custom}})
	return status, nil
}

func (a *App) runJob(r *http.Request) (any, error) {
	s, err := a.scheduler(r)
	if err != nil {
		return nil, err
	}
	id := r.PathValue("id")
	if err := s.RunNow(r.Context(), id); err != nil {
		return nil, jobFailure(err)
	}
	status, err := s.Get(r.Context(), id)
	if err != nil {
		return nil, jobFailure(err)
	}
	a.Audit(r, store.AuditJobRun, AuditOptions{Target: "job", TargetID: id, Detail: map[string]any{"name": status.Name}})
	return status, nil
}

func (a *App) adminTimeZone(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminOperations); err != nil {
		return nil, err
	}
	zone, err := store.TimeZone(r.Context(), a.DB)
	return map[string]string{"timeZone": zone}, err
}

func (a *App) updateTimeZone(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminOperations); err != nil {
		return nil, err
	}
	var input struct {
		TimeZone string `json:"timeZone"`
	}
	if err := api.DecodeRequired(r, &input, "timeZone"); err != nil {
		return nil, err
	}
	before, err := store.TimeZone(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	if err := store.SaveTimeZone(r.Context(), a.DB, input.TimeZone); err != nil {
		if errors.Is(err, store.ErrUnknownTimeZone) {
			return nil, api.Fail(http.StatusBadRequest, "That isn't a time zone this server knows")
		}
		return nil, err
	}
	if a.Jobs != nil {
		a.Jobs.Rescheduled()
	}
	if before != input.TimeZone {
		a.Audit(r, store.AuditTimeZoneChanged, AuditOptions{Target: "settings", Detail: map[string]any{
			"from": before, "to": input.TimeZone}})
	}
	return map[string]string{"timeZone": input.TimeZone}, nil
}

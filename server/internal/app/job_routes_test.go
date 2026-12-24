package app

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/jobs"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestAdminsManageScheduledJobsAndTheTimeZone(t *testing.T) {
	a := testApp(t, config.Config{})
	t.Cleanup(func() { meta.SetZone(time.UTC) })
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	if w := callAs(t, a, admin, "GET", "/api/admin/jobs", "", nil); w.Code != http.StatusServiceUnavailable {
		t.Errorf("no scheduler = %d", w.Code)
	}
	a.Jobs = &jobs.Scheduler{DB: a.DB, Log: a.Log, Zone: meta.Zone, Sources: []jobs.Source{func(context.Context) ([]jobs.Job, error) {
		return []jobs.Job{{ID: "nightly", Name: "Nightly", Source: jobs.System, Default: jobs.DailyAt("00:05"),
			Run: func(context.Context) error { return nil }}}, nil
	}}}
	if w := callAs(t, a, standardUser, "GET", "/api/admin/jobs", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	var list struct {
		TimeZone string        `json:"timeZone"`
		Jobs     []jobs.Status `json:"jobs"`
	}
	if w := callAs(t, a, admin, "GET", "/api/admin/jobs", "", &list); w.Code != http.StatusOK || list.TimeZone != "UTC" || len(list.Jobs) != 1 {
		t.Fatalf("list = %d %+v", w.Code, list)
	}
	utcNext := *list.Jobs[0].NextRun

	if w := callAs(t, a, admin, "PUT", "/api/admin/time-zone", `{"timeZone":"Mars/Olympus"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("unknown zone = %d", w.Code)
	}
	if w := callAs(t, a, admin, "PUT", "/api/admin/time-zone", `{"timeZone":"America/New_York"}`, nil); w.Code != http.StatusOK {
		t.Fatalf("zone = %d %s", w.Code, w.Body)
	}
	callAs(t, a, admin, "GET", "/api/admin/jobs", "", &list)
	if list.TimeZone != "America/New_York" || list.Jobs[0].NextRun.Sub(utcNext)%(24*time.Hour) == 0 {
		t.Errorf("after the zone changed: %+v (was %s)", list, utcNext)
	}

	// Every page is told, the sign-in page and public forms included.
	var look brandingOut
	callAs(t, a, nil, "GET", "/api/branding", "", &look)
	if look.TimeZone != "America/New_York" {
		t.Errorf("pages are told %q", look.TimeZone)
	}

	var job jobs.Status
	if w := callAs(t, a, admin, "PUT", "/api/admin/jobs/nightly", `{"paused":true}`, &job); w.Code != http.StatusOK || !job.Paused || job.NextRun != nil {
		t.Errorf("pause = %d %+v", w.Code, job)
	}
	if w := callAs(t, a, admin, "PUT", "/api/admin/jobs/nightly", `{"schedule":{"kind":"interval","seconds":2}}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("too often = %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/jobs/nightly/run", "", nil); w.Code != http.StatusOK {
		t.Errorf("run now = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/jobs/nothing/run", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("unknown job = %d", w.Code)
	}
}

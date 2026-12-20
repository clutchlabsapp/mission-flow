package store

import (
	"context"
	"errors"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

const timeZoneSetting = "timeZone"

// ErrUnknownTimeZone is a name that is not an IANA time zone.
var ErrUnknownTimeZone = errors.New("not a known time zone")

// TimeZone is the organization's time zone as an IANA name, such as
// America/Chicago; "UTC" until an admin sets one.
func TimeZone(ctx context.Context, d *db.DB) (string, error) {
	var name string
	if _, _, found, err := Setting(ctx, d, timeZoneSetting, &name); err != nil || !found || name == "" {
		return "UTC", err
	}
	return name, nil
}

// LoadTimeZone makes the saved time zone the one dates count in. A name
// this build doesn't know leaves UTC.
func LoadTimeZone(ctx context.Context, d *db.DB) error {
	name, err := TimeZone(ctx, d)
	if err != nil {
		return err
	}
	if loc, err := time.LoadLocation(name); err == nil {
		meta.SetZone(loc)
	}
	return nil
}

// SaveTimeZone saves and starts using a time zone. The name must be one
// time.LoadLocation knows.
func SaveTimeZone(ctx context.Context, d *db.DB, name string) error {
	loc, err := time.LoadLocation(name)
	if err != nil || name == "" || name == "Local" {
		return ErrUnknownTimeZone
	}
	if err := SaveSetting(ctx, d.Write, d, timeZoneSetting, name, nil, time.Now()); err != nil {
		return err
	}
	meta.SetZone(loc)
	return nil
}

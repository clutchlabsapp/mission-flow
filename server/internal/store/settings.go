package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
)

// A setting is one named value the whole app has, such as the branding,
// kept as JSON, with an optional file beside it, such as the logo.

// ErrFileLimit is a largest file outside what the server can take.
var ErrFileLimit = errors.New("the largest file must be a whole number of MB in range")

type fileLimit struct {
	MaximumMB int `json:"maximumMB"`
}

// FileLimit is the largest file a record takes, in bytes.
func FileLimit(ctx context.Context, d *db.DB) (int, error) {
	saved := fileLimit{}
	_, _, _, err := Setting(ctx, d, "files", &saved)
	if saved.MaximumMB < files.LeastLimitMB || saved.MaximumMB > files.MostLimitMB {
		saved.MaximumMB = files.DefaultLimitMB
	}
	return saved.MaximumMB << 20, err
}

// SaveFileLimit changes the largest file a record takes, in MB. Files
// already kept stay.
func SaveFileLimit(ctx context.Context, d *db.DB, mb int) error {
	if mb < files.LeastLimitMB || mb > files.MostLimitMB {
		return ErrFileLimit
	}
	return SaveSetting(ctx, d.Write, d, "files", fileLimit{MaximumMB: mb}, nil, time.Now())
}

// httpsSetting names the setting that holds the domain the server gets its
// own certificate for.
const httpsSetting = "httpsDomain"

// HTTPSDomain is the domain the server answers HTTPS for by itself; empty
// when it doesn't, such as behind a reverse proxy.
func HTTPSDomain(ctx context.Context, d *db.DB) (string, error) {
	var domain string
	_, _, _, err := Setting(ctx, d, httpsSetting, &domain)
	return domain, err
}

// SaveHTTPSDomain changes that domain; empty is off.
func SaveHTTPSDomain(ctx context.Context, d *db.DB, domain string) error {
	return SaveSetting(ctx, d.Write, d, httpsSetting, domain, nil, time.Now())
}

// Setting reads a setting into value. Found is false when it was never saved.
func Setting(ctx context.Context, d *db.DB, name string, value any) (data []byte, updated time.Time, found bool, err error) {
	var raw []byte
	var at db.NullTime
	err = d.Read.QueryRowContext(ctx, `SELECT value, data, updated_at FROM settings WHERE name = $1`, name).Scan(&raw, &data, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, time.Time{}, false, nil
	}
	if err != nil {
		return nil, time.Time{}, false, err
	}
	return data, at.Time, true, json.Unmarshal(raw, value)
}

// SaveSetting writes a setting, and its file, replacing what was there.
func SaveSetting(ctx context.Context, q interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, d *db.DB, name string, value any, data []byte, at time.Time) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO settings (name, value, data, updated_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (name) DO UPDATE SET value = excluded.value, data = excluded.data, updated_at = excluded.updated_at`,
		name, string(raw), data, d.Time(at))
	return err
}

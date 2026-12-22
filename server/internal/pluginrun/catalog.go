package pluginrun

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// catalogKey keeps the last catalog downloaded, beside the screens' key,
// where no plugin can reach it.
const catalogKey = "plugins.catalog"

type keptCatalog struct {
	URL       string    `json:"url"`
	CheckedAt time.Time `json:"checkedAt"`
	Text      string    `json:"text"`
}

// Kept is a value MissionFlow keeps for itself, or nil.
func (r *Runner) Kept(ctx context.Context, key string) (json.RawMessage, error) {
	return r.state(ctx, screenOwner, key)
}

// Keep saves a value MissionFlow keeps for itself.
func (r *Runner) Keep(ctx context.Context, key string, value json.RawMessage) error {
	return r.setState(ctx, screenOwner, key, value, "", 0)
}

// Catalog is the list of plugins on offer, and when it was downloaded. The
// copy kept is used at once; a daily job asks for it again, as someone
// looking for the first time does. If that fails, the copy from before is
// used, and problem says why.
func (r *Runner) Catalog(ctx context.Context, url string, refresh bool,
	fetch func(context.Context, string) ([]byte, error)) (entries []plugins.CatalogEntry, checkedAt time.Time, problem error, err error) {
	var kept keptCatalog
	raw, err := r.state(ctx, screenOwner, catalogKey)
	if err != nil {
		return nil, checkedAt, nil, err
	}
	if raw != nil {
		if json.Unmarshal(raw, &kept) != nil || kept.URL != url {
			kept = keptCatalog{}
		}
	}
	if refresh || kept.Text == "" {
		text, failure := fetch(ctx, url)
		if failure == nil {
			entries, failure = plugins.ParseCatalog(text)
		}
		if failure == nil {
			kept = keptCatalog{URL: url, CheckedAt: time.Now().UTC(), Text: string(text)}
			raw := must.Get(json.Marshal(kept))
			return entries, kept.CheckedAt, nil, r.setState(ctx, screenOwner, catalogKey, raw, "", 0)
		}
		problem = failure
		if errors.Is(failure, context.DeadlineExceeded) {
			problem = errors.New("the catalog took too long to answer")
		}
	}
	if kept.Text == "" {
		return []plugins.CatalogEntry{}, checkedAt, problem, nil
	}
	entries, err = plugins.ParseCatalog([]byte(kept.Text))
	return entries, kept.CheckedAt, problem, err
}

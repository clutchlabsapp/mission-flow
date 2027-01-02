package app

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// fileStoreAlert emails everyone who can manage plugins that the file store
// stopped working. The store says once per outage, so this doesn't repeat
// for every upload that fails.
func (a *App) fileStoreAlert(ctx context.Context, storeID string, problem error) {
	a.Log.Warn("the file store isn't working", "store", storeID, "error", problem)
	sender, err := a.systemSender(ctx)
	if err != nil || sender == nil {
		a.Log.Warn("could not email administrators about the file store", "error", err)
		return
	}
	name := a.fileStoreName(ctx, storeID)
	body := fmt.Sprintf("The file store, %s, stopped working at %s.\n\nWhat went wrong: %s\n\n"+
		"Until it works again, people can't add files to records, and files kept there can't be opened. "+
		"Check the plugin's keys under Setup › Plugins, or choose another store under Setup › Overview.\n",
		name, time.Now().UTC().Format("2 January 2006 15:04 UTC"), problem)
	a.emailAdmins(ctx, sender, "The MissionFlow file store isn't working", body, "")
}

// fileStoreName is a store's name for people.
func (a *App) fileStoreName(ctx context.Context, id string) string {
	if id == "" {
		return "the database"
	}
	return a.Plugins.StorageName(ctx, id)
}

// storeNeeded refuses taking away a plugin that keeps files.
func (a *App) storeNeeded(r *http.Request, pluginID, change string) error {
	why, err := filestore.InUse(r.Context(), a.DB, pluginrun.StoragePrefix+pluginID)
	if err != nil || why == "" {
		return err
	}
	return api.Fail(http.StatusConflict, fmt.Sprintf("This plugin keeps files, so it can't be %s: %s", change, why))
}

// MoveFilesJob takes files to the store an administrator chose.
const MoveFilesJob = "files.move"

// fileStoreOption is a place Setup offers for files.
type fileStoreOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Ready is a store that can take files now: a plugin turned on with its
	// keys saved.
	Ready bool `json:"ready"`
}

type fileStoreOut struct {
	filestore.Choice
	Options []fileStoreOption `json:"options"`
	// CanEncrypt is ENCRYPTION_KEY set, which encrypting files needs.
	CanEncrypt bool `json:"canEncrypt"`
	// Outage is the store failing, or nil.
	Outage *filestore.Outage `json:"outage"`
	// Waiting is how many files the move job has yet to take, by the store
	// they are in now.
	Waiting map[string]int `json:"waiting"`
}

// fileStore is where files go, shown on the Setup overview and the
// Plugins page. Choosing it takes the Plugins and payments type, since it
// hands every file to a plugin.
func (a *App) fileStore(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminOperations, meta.AdminPlugins, meta.AdminOversight); err != nil {
		return nil, err
	}
	ctx := r.Context()
	choice, err := filestore.Saved(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	out := fileStoreOut{Choice: choice, Options: []fileStoreOption{{ID: filestore.Database, Name: "Database", Ready: true}},
		CanEncrypt: a.Cipher.IsConfigured(), Outage: a.Files.CurrentOutage()}
	plugged, err := a.Plugins.StoragePlugins(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range plugged {
		out.Options = append(out.Options, fileStoreOption{ID: p.ID, Name: p.Name, Ready: p.Ready})
	}
	if out.Waiting, err = filestore.Waiting(ctx, a.Files); err != nil {
		return nil, err
	}
	return out, nil
}

func (a *App) updateFileStore(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins); err != nil {
		return nil, err
	}
	ctx := r.Context()
	var input filestore.Choice
	if err := api.DecodeRequired(r, &input, "store"); err != nil {
		return nil, err
	}
	if input.Store != filestore.Database {
		plugged, err := a.Plugins.StoragePlugins(ctx)
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(plugged, func(p pluginrun.StoragePlugin) bool { return p.ID == input.Store })
		switch {
		case i < 0:
			return nil, api.Fail(http.StatusBadRequest, "No installed plugin keeps files under that name")
		case !plugged[i].Ready:
			return nil, api.Fail(http.StatusBadRequest, fmt.Sprintf("The %s plugin can't keep files yet: turn it on and save its %s keys under Setup › Plugins",
				plugged[i].Name, plugged[i].Connection))
		}
	}
	before, err := filestore.Saved(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	if err := a.Files.Save(ctx, input); err != nil {
		return nil, err
	}
	after, err := filestore.Saved(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	if after != before {
		a.Audit(r, store.AuditFileStoreChanged, AuditOptions{Target: "settings", Detail: map[string]any{
			"from": a.fileStoreName(ctx, before.Store), "to": a.fileStoreName(ctx, after.Store), "encrypt": after.Encrypt}})
	}
	if a.Jobs != nil {
		a.Jobs.Soon(MoveFilesJob)
	}
	return a.fileStore(r)
}

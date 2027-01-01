package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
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

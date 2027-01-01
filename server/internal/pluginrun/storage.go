package pluginrun

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

// A storage plugin keeps records' files in a store outside the database,
// such as SharePoint, Google Drive or an S3 bucket, through one of its
// connections. The server holds each file and hands the code a handle, as
// it does for any file, so the bytes never pass through the plugin's
// memory. The plugin's code exports:
//
//	storage.put({ key, contentType, file }) → {}
//	storage.get({ key })                    → { file } or { missing: true }
//	storage.delete({ key })                 → {} or { missing: true }
//
// A key is a name such as files/<fingerprint>. The plugin decides where it
// goes in the store.

// StorageTime is how long one storage call may run: long enough to send
// the largest file an administrator allows.
const StorageTime = 60 * time.Second

// StoragePrefix starts the id of a store a plugin reaches.
const StoragePrefix = "plugin:"

// StoragePlugin is a plugin that can keep files, as Setup offers it.
type StoragePlugin struct {
	ID         string `json:"id"`
	PluginID   string `json:"pluginId"`
	Name       string `json:"name"`
	Connection string `json:"connection"`
	// Ready is the plugin turned on with its connection's keys saved.
	Ready bool `json:"ready"`
}

// StoragePlugins are the installed plugins that can keep files.
func (r *Runner) StoragePlugins(ctx context.Context) ([]StoragePlugin, error) {
	installed, err := r.Installed(ctx)
	if err != nil {
		return nil, err
	}
	list := []StoragePlugin{}
	for _, l := range installed {
		st := l.Manifest.Storage
		if st == nil {
			continue
		}
		def := l.Manifest.FindConnection(st.Connection)
		saved, err := r.Connections().Find(ctx, l.Manifest.ID, st.Connection)
		if err != nil {
			return nil, err
		}
		list = append(list, StoragePlugin{ID: StoragePrefix + l.Manifest.ID, PluginID: l.Manifest.ID, Name: l.Manifest.Name,
			Connection: def.Label, Ready: l.Enabled && l.Logic != "" && saved != nil})
	}
	return list, nil
}

// StorageName is a store's name for people: its plugin's.
func (r *Runner) StorageName(ctx context.Context, id string) string {
	pluginID, ok := strings.CutPrefix(id, StoragePrefix)
	if !ok {
		return id
	}
	if l, err := r.find(ctx, pluginID, true); err == nil {
		return l.Manifest.Name
	}
	return pluginID
}

// Remote is the store a storage plugin reaches, for filestore.
func (r *Runner) Remote(ctx context.Context, id string) (filestore.Remote, error) {
	pluginID, ok := strings.CutPrefix(id, StoragePrefix)
	if !ok {
		return nil, fmt.Errorf("'%s' isn't a file store", id)
	}
	l, err := r.loaded(ctx, pluginID)
	if err != nil {
		return nil, err
	}
	if l.Manifest.Storage == nil {
		return nil, fmt.Errorf("the %s plugin doesn't keep files", l.Manifest.Name)
	}
	return pluginStore{runner: r, pluginID: pluginID}, nil
}

type pluginStore struct {
	runner   *Runner
	pluginID string
}

func (p pluginStore) Put(ctx context.Context, key, contentType string, data []byte) error {
	_, err := p.runner.storageCall(ctx, p.pluginID, "storage.put", key, func(open *held, arg map[string]any) error {
		view, err := open.add(ctx, &heldFile{name: key[strings.LastIndex(key, "/")+1:], declared: contentType,
			data: data, size: int64(len(data))})
		arg["contentType"], arg["file"] = contentType, view
		return err
	})
	return err
}

func (p pluginStore) Get(ctx context.Context, key string) ([]byte, error) {
	var data []byte
	_, err := p.runner.storageCall(ctx, p.pluginID, "storage.get", key, nil, func(open *held, raw json.RawMessage) error {
		var answer struct {
			File *struct {
				Handle string `json:"handle"`
			} `json:"file"`
		}
		if json.Unmarshal(raw, &answer) != nil || answer.File == nil || answer.File.Handle == "" {
			return errors.New("the plugin's storage.get gave back no file")
		}
		f, err := open.find(answer.File.Handle)
		if err != nil {
			return err
		}
		if f.tooBig {
			return errors.New("the file the store gave back is over the size limit")
		}
		data = f.data
		return nil
	})
	return data, err
}

func (p pluginStore) Delete(ctx context.Context, key string) error {
	_, err := p.runner.storageCall(ctx, p.pluginID, "storage.delete", key, nil)
	return err
}

// storageCall runs one of a storage plugin's functions, with files and
// with web requests only through its storage connection. An answer of
// { missing: true } is filestore.ErrFileMissing.
func (r *Runner) storageCall(ctx context.Context, pluginID, function, key string,
	before func(open *held, arg map[string]any) error, after ...func(open *held, raw json.RawMessage) error) (json.RawMessage, error) {
	l, err := r.loaded(ctx, pluginID)
	if err != nil {
		return nil, err
	}
	def := l.Manifest.FindConnection(l.Manifest.Storage.Connection)
	open := r.newHeld()
	limit, err := open.maximum(ctx)
	if err != nil {
		return nil, err
	}
	// An encrypted file is a little larger than the file.
	open.limit = limit + 4<<10
	hosts := r.hostsHolding(l, Caller(l), readOnly, nil, open)
	hosts["connections.get"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var id string
		if err := args(raw, &id); err != nil {
			return nil, err
		}
		return r.connectionInfo(ctx, l, id)
	}
	hosts["http.fetch"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var url string
		var options fetchOptions
		if err := args(raw, &url, &options); err != nil {
			return nil, err
		}
		if options.Connection != def.ID {
			return nil, fmt.Errorf("here, requests go only through the %s connection", def.ID)
		}
		options.open = open
		return r.connectedFetch(ctx, l, url, options)
	}
	arg := map[string]any{"key": key}
	if before != nil {
		if err := before(open, arg); err != nil {
			return nil, err
		}
	}
	limitTime := r.StorageTime
	if limitTime <= 0 {
		limitTime = StorageTime
	}
	raw, err := r.run(ctx, l, function, function, []any{arg}, hosts, limitTime)
	if err != nil {
		return nil, storageFailure(l, err)
	}
	var missing struct {
		Missing bool `json:"missing"`
	}
	if json.Unmarshal(raw, &missing) == nil && missing.Missing {
		return raw, filestore.ErrFileMissing
	}
	for _, then := range after {
		if err := then(open, raw); err != nil {
			return nil, storageFailure(l, err)
		}
	}
	return raw, nil
}

// storageFailure says which plugin failed, and how, in words an
// administrator can act on.
func storageFailure(l *plugins.Loaded, err error) error {
	var plugin *jsvm.Error
	why := message(err)
	if errors.As(err, &plugin) && strings.Contains(why, "took longer than") {
		return api.Fail(http.StatusGatewayTimeout, fmt.Sprintf("the %s plugin's store took too long to answer", l.Manifest.Name))
	}
	name := l.Manifest.Name
	return fmt.Errorf("the %s plugin: %s", name, why)
}

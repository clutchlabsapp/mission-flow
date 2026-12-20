package plugins

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// KitModule is the import name of MissionFlow's plugin kit, the one module
// a plugin may import besides its own files.
const KitModule = "mission-flow"

// approvedPackages are npm packages a plugin may import, shipped inside
// MissionFlow so nothing is downloaded at install. None yet.
var approvedPackages = map[string]string{}

// kit is the plugin kit's code. Each function calls a host function by
// name; the server only provides the ones the plugin's permissions allow,
// so calling another throws.
const kit = `const call = globalThis.__mf.call;
export const records = Object.freeze({
  find: (object, query) => call("records.find", object, query || {}),
  get: (object, id) => call("records.get", object, id),
  create: (object, data) => call("records.create", object, data),
  update: (object, id, data) => call("records.update", object, id, data),
});
export const email = Object.freeze({
  send: (message) => call("email.send", message),
});
export const http = Object.freeze({
  fetch: (url, options) => {
    const response = call("http.fetch", String(url), options || {});
    return Object.freeze({ ...response, ok: response.status >= 200 && response.status < 300, json: () => JSON.parse(response.body) });
  },
});
export const connections = Object.freeze({
  get: (id) => call("connections.get", id),
});
export const store = Object.freeze({
  get: (key) => call("store.get", key),
  set: (key, value) => call("store.set", key, value === undefined ? null : value),
  getShared: (key) => call("store.getShared", key),
});
export class ValidationError extends Error {
  constructor(errors) {
    super(typeof errors === "string" ? errors : "The record is not valid");
    this.name = "ValidationError";
    this.errors = typeof errors === "string" ? [{ message: errors }] : errors;
  }
}
`

// codeExtensions are the files a plugin's code may be written in.
var codeExtensions = []string{".ts", ".js", ".mjs", ".mts", ".json"}

// Bundle joins a plugin's code into one script, starting at entry, that
// sets globalThis.__plugin to what the entry exports. files are the
// plugin's own files by path. Imports may reach only those files, the kit
// and approved packages; anything else is refused by name.
func Bundle(files map[string][]byte, entry string) (string, error) {
	if _, ok := files[entry]; !ok {
		return "", fail("The plugin has no %s", entry)
	}
	resolver := api.Plugin{Name: "mission-flow-plugin", Setup: func(build api.PluginBuild) {
		build.OnResolve(api.OnResolveOptions{Filter: ".*"}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
			if args.Kind == api.ResolveEntryPoint {
				return api.OnResolveResult{Path: entry, Namespace: "plugin"}, nil
			}
			if args.Path == KitModule {
				return api.OnResolveResult{Path: KitModule, Namespace: "kit"}, nil
			}
			if _, ok := approvedPackages[args.Path]; ok {
				return api.OnResolveResult{Path: args.Path, Namespace: "package"}, nil
			}
			if !strings.HasPrefix(args.Path, "./") && !strings.HasPrefix(args.Path, "../") {
				return api.OnResolveResult{}, fmt.Errorf("imports '%s', which plugins may not use; only %s and the plugin's own files can be imported", args.Path, KitModule)
			}
			if args.Namespace != "plugin" {
				return api.OnResolveResult{}, fmt.Errorf("'%s' cannot be imported from here", args.Path)
			}
			joined := path.Join(path.Dir(args.Importer), args.Path)
			if joined == ".." || strings.HasPrefix(joined, "../") {
				return api.OnResolveResult{}, fmt.Errorf("'%s' is outside the plugin", args.Path)
			}
			if found, ok := lookup(files, joined); ok {
				return api.OnResolveResult{Path: found, Namespace: "plugin"}, nil
			}
			return api.OnResolveResult{}, fmt.Errorf("'%s' is not in the plugin", args.Path)
		})
		build.OnLoad(api.OnLoadOptions{Filter: ".*", Namespace: "plugin"}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
			contents := string(files[args.Path])
			return api.OnLoadResult{Contents: &contents, Loader: loader(args.Path), ResolveDir: path.Dir(args.Path)}, nil
		})
		build.OnLoad(api.OnLoadOptions{Filter: ".*", Namespace: "kit"}, func(api.OnLoadArgs) (api.OnLoadResult, error) {
			contents := kit
			return api.OnLoadResult{Contents: &contents, Loader: api.LoaderJS}, nil
		})
		build.OnLoad(api.OnLoadOptions{Filter: ".*", Namespace: "package"}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
			contents := approvedPackages[args.Path]
			return api.OnLoadResult{Contents: &contents, Loader: api.LoaderJS}, nil
		})
	}}
	result := api.Build(api.BuildOptions{
		EntryPoints: []string{entry},
		Bundle:      true,
		Write:       false,
		Format:      api.FormatIIFE,
		GlobalName:  "__plugin",
		Platform:    api.PlatformNeutral,
		Target:      api.ES2020,
		Plugins:     []api.Plugin{resolver},
		LogLevel:    api.LogLevelSilent,
		Charset:     api.CharsetUTF8,
	})
	if len(result.Errors) > 0 {
		e := result.Errors[0]
		where := ""
		if e.Location != nil {
			where = fmt.Sprintf("%s:%d: ", e.Location.File, e.Location.Line)
		}
		return "", fail("The plugin's code could not be built: %s%s", where, e.Text)
	}
	if len(result.OutputFiles) != 1 {
		return "", fail("The plugin's code could not be built")
	}
	return string(result.OutputFiles[0].Contents), nil
}

// lookup finds an import the way bundlers do: the exact file, then with a
// code extension, then as a folder's index.
func lookup(files map[string][]byte, name string) (string, bool) {
	if _, ok := files[name]; ok {
		return name, true
	}
	for _, ext := range codeExtensions {
		if _, ok := files[name+ext]; ok {
			return name + ext, true
		}
	}
	// A .js import of a .ts file, as TypeScript writes it.
	if strings.HasSuffix(name, ".js") {
		if _, ok := files[strings.TrimSuffix(name, ".js")+".ts"]; ok {
			return strings.TrimSuffix(name, ".js") + ".ts", true
		}
	}
	for _, ext := range codeExtensions {
		if _, ok := files[name+"/index"+ext]; ok {
			return name + "/index" + ext, true
		}
	}
	return "", false
}

func loader(name string) api.Loader {
	switch path.Ext(name) {
	case ".ts", ".mts":
		return api.LoaderTS
	case ".json":
		return api.LoaderJSON
	}
	return api.LoaderJS
}

// isCode is a file a plugin's code may be written in.
func isCode(name string) bool { return slices.Contains(codeExtensions, path.Ext(name)) }

package plugins

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"

	esbuild "github.com/evanw/esbuild/pkg/api"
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
  delete: (object, id) => call("records.delete", object, id),
  deletable: () => call("records.deletable"),
});
export const schema = Object.freeze({
  access: () => call("schema.access"),
  get: (object) => call("schema.get", object),
  linksTo: (object) => call("schema.linksTo", object),
});
export const email = Object.freeze({
  send: (message) => call("email.send", message),
  matchReply: (reply) => call("email.matchReply", reply),
});
export const http = Object.freeze({
  fetch: (url, options) => {
    const { file, ...rest } = options || {};
    const response = call("http.fetch", String(url), file ? { ...rest, file: handle(file) } : rest);
    return Object.freeze({ ...response, ok: response.status >= 200 && response.status < 300, json: () => JSON.parse(response.body) });
  },
});
const handle = (file) => String((file && file.handle) || file);
export const files = Object.freeze({
  list: (object, id) => call("files.list", object, id),
  open: (fileId) => call("files.open", fileId),
  read: (file, options) => call("files.read", handle(file), options || {}),
  create: (file) => call("files.create", file),
  append: (file, content, encoding) => call("files.append", handle(file), content, encoding || ""),
  attach: (object, id, file) => call("files.attach", object, id, handle(file)),
  close: (file) => call("files.close", handle(file)),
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
		return "", api.BadRequest("The plugin has no %s", entry)
	}
	resolver := esbuild.Plugin{Name: "mission-flow-plugin", Setup: func(build esbuild.PluginBuild) {
		build.OnResolve(esbuild.OnResolveOptions{Filter: ".*"}, func(args esbuild.OnResolveArgs) (esbuild.OnResolveResult, error) {
			if args.Kind == esbuild.ResolveEntryPoint {
				return esbuild.OnResolveResult{Path: entry, Namespace: "plugin"}, nil
			}
			if args.Path == KitModule {
				return esbuild.OnResolveResult{Path: KitModule, Namespace: "kit"}, nil
			}
			if _, ok := approvedPackages[args.Path]; ok {
				return esbuild.OnResolveResult{Path: args.Path, Namespace: "package"}, nil
			}
			if !strings.HasPrefix(args.Path, "./") && !strings.HasPrefix(args.Path, "../") {
				return esbuild.OnResolveResult{}, fmt.Errorf("imports '%s', which plugins may not use; only %s and the plugin's own files can be imported", args.Path, KitModule)
			}
			if args.Namespace != "plugin" {
				return esbuild.OnResolveResult{}, fmt.Errorf("'%s' cannot be imported from here", args.Path)
			}
			joined := path.Join(path.Dir(args.Importer), args.Path)
			if joined == ".." || strings.HasPrefix(joined, "../") {
				return esbuild.OnResolveResult{}, fmt.Errorf("'%s' is outside the plugin", args.Path)
			}
			if found, ok := lookup(files, joined); ok {
				return esbuild.OnResolveResult{Path: found, Namespace: "plugin"}, nil
			}
			return esbuild.OnResolveResult{}, fmt.Errorf("'%s' is not in the plugin", args.Path)
		})
		build.OnLoad(esbuild.OnLoadOptions{Filter: ".*", Namespace: "plugin"}, func(args esbuild.OnLoadArgs) (esbuild.OnLoadResult, error) {
			contents := string(files[args.Path])
			return esbuild.OnLoadResult{Contents: &contents, Loader: loader(args.Path), ResolveDir: path.Dir(args.Path)}, nil
		})
		build.OnLoad(esbuild.OnLoadOptions{Filter: ".*", Namespace: "kit"}, func(esbuild.OnLoadArgs) (esbuild.OnLoadResult, error) {
			contents := kit
			return esbuild.OnLoadResult{Contents: &contents, Loader: esbuild.LoaderJS}, nil
		})
		build.OnLoad(esbuild.OnLoadOptions{Filter: ".*", Namespace: "package"}, func(args esbuild.OnLoadArgs) (esbuild.OnLoadResult, error) {
			contents := approvedPackages[args.Path]
			return esbuild.OnLoadResult{Contents: &contents, Loader: esbuild.LoaderJS}, nil
		})
	}}
	result := esbuild.Build(esbuild.BuildOptions{
		EntryPoints: []string{entry},
		Bundle:      true,
		Write:       false,
		Format:      esbuild.FormatIIFE,
		GlobalName:  "__plugin",
		Platform:    esbuild.PlatformNeutral,
		Target:      esbuild.ES2020,
		Plugins:     []esbuild.Plugin{resolver},
		LogLevel:    esbuild.LogLevelSilent,
		Charset:     esbuild.CharsetUTF8,
	})
	if len(result.Errors) > 0 {
		e := result.Errors[0]
		where := ""
		if e.Location != nil {
			where = fmt.Sprintf("%s:%d: ", e.Location.File, e.Location.Line)
		}
		return "", api.BadRequest("The plugin's code could not be built: %s%s", where, e.Text)
	}
	// One entry built without errors is one file.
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

func loader(name string) esbuild.Loader {
	switch path.Ext(name) {
	case ".ts", ".mts":
		return esbuild.LoaderTS
	case ".json":
		return esbuild.LoaderJSON
	}
	return esbuild.LoaderJS
}

// isCode is a file a plugin's code may be written in.
func isCode(name string) bool { return slices.Contains(codeExtensions, path.Ext(name)) }

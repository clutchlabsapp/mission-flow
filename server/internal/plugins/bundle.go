package plugins

import (
	"path"
	"slices"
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

// isCode is a file a plugin's code may be written in.
func isCode(name string) bool { return slices.Contains(codeExtensions, path.Ext(name)) }

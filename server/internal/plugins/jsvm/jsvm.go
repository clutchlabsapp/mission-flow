//go:build !js

package jsvm

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/fastschema/qjs"

	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

//go:embed quickjs.wasm
var quickjsWasm []byte

var (
	// wasm is the interpreter, which is built in, with its memory capped.
	wasm = sync.OnceValue(func() []byte { return must.Get(capMemory(quickjsWasm, MemoryPages)) })
)

// prelude runs before the plugin's code. It takes the two bridge functions
// out of reach, removes the interpreter's file and process modules, and
// sets up console and the call the plugin kit is built on.
const prelude = `(() => {
  "use strict";
  const host = globalThis.__mf_host, log = globalThis.__mf_log;
  for (const name of ["__mf_host", "__mf_log", "std", "os", "bjson"]) {
    try { delete globalThis[name]; } catch (e) {}
  }
  const text = (args) => args.map((a) => {
    if (typeof a === "string") return a;
    if (a instanceof Error) return a.message;
    try { return JSON.stringify(a); } catch (e) { return String(a); }
  }).join(" ");
  globalThis.console = Object.freeze({
    log: (...a) => log("info", text(a)),
    info: (...a) => log("info", text(a)),
    debug: (...a) => log("info", text(a)),
    warn: (...a) => log("warn", text(a)),
    error: (...a) => log("error", text(a)),
  });
  const call = (name, ...args) => {
    const out = host(String(name), JSON.stringify(args));
    return out === "" ? undefined : JSON.parse(out);
  };
  Object.defineProperty(globalThis, "__mf", { value: Object.freeze({ call }), enumerable: false });
})();`

// stopped says why the interpreter panicked.
func stopped(ctx context.Context, limit time.Duration, why any) error {
	if ctx.Err() != nil {
		return &Error{Message: fmt.Sprintf("The plugin took longer than %s", limit)}
	}
	return &Error{Message: fmt.Sprintf("The plugin stopped: %v", why)}
}

// invoke calls the named function with the arguments and settles to its
// result as JSON. A missing function is reported by name.
var invoke = strings.ReplaceAll(`(async (name, args) => {
  "use strict";
  const target = name.split(".").reduce((o, key) => (o == null ? undefined : o[key]), globalThis.__plugin);
  if (typeof target !== "function") throw new Error("The plugin has no function " + name);
  let value;
  try {
    value = await target(...JSON.parse(args));
  } catch (e) {
    // A ValidationError from the kit carries errors for fields.
    if (e && e.name === "ValidationError" && Array.isArray(e.errors)) return JSON.stringify({ [VALIDATION]: e.errors });
    throw e;
  }
  return JSON.stringify(value === undefined ? null : value);
})`, "VALIDATION", `"`+Validation+`"`)

// engine starts an interpreter that stops when ctx ends.
func engine(ctx context.Context) (*qjs.Runtime, error) {
	return qjs.New(qjs.Option{
		// No directory is mounted: this path does not exist, so the
		// interpreter sees no files at all.
		CWD:                "/nonexistent-mission-flow-plugin",
		Context:            ctx,
		CloseOnContextDone: true,
		MemoryLimit:        48 << 20,
		MaxStackSize:       1 << 20,
		QuickJSWasmBytes:   wasm(),
		Stdout:             io.Discard,
		Stderr:             io.Discard,
	})
}

// prepare compiles the interpreter, once. That can take seconds on a small
// machine such as a Raspberry Pi, so it doesn't count toward a call's limit.
var prepare = sync.OnceValue(func() error {
	rt, err := engine(context.Background())
	if err != nil {
		return err
	}
	rt.Close()
	return nil
})

// Run makes the call in a new interpreter, which is thrown away after.
func Run(ctx context.Context, call Call) (result Result, err error) {
	args, err := json.Marshal(orEmpty(call.Args))
	if err != nil {
		return result, err
	}
	limit := call.Time
	if limit <= 0 {
		limit = DefaultTime
	}
	if err := prepare(); err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	// A call stopped by its deadline unwinds with a panic from inside the
	// interpreter; anything else that panics is reported the same way.
	defer func() {
		if r := recover(); r != nil {
			err = stopped(ctx, limit, r)
		}
	}()

	rt, err := engine(ctx)
	if err != nil {
		return result, err
	}
	defer rt.Close()
	js := rt.Context()

	js.SetFunc("__mf_log", func(this *qjs.This) (*qjs.Value, error) {
		args := this.Args()
		if len(result.Logs) < MaxLogs && len(args) == 2 {
			message := args[1].String()
			if len(message) > MaxLogLength {
				message = message[:MaxLogLength] + "…"
			}
			result.Logs = append(result.Logs, Log{Level: args[0].String(), Message: message})
		}
		return this.Context().NewUndefined(), nil
	})
	js.SetFunc("__mf_host", func(this *qjs.This) (*qjs.Value, error) {
		args := this.Args() // two, from the prelude above
		name := args[0].String()
		host, ok := call.Hosts[name]
		if !ok {
			return nil, fmt.Errorf("This plugin may not use %s", name)
		}
		value, err := host(ctx, json.RawMessage(args[1].String()))
		if err != nil {
			return nil, err
		}
		if value == nil {
			return this.Context().NewString(""), nil
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		if len(encoded) > MaxResult {
			return nil, fmt.Errorf("%s answered with more than %d MB", name, MaxResult>>20)
		}
		return this.Context().NewString(string(encoded)), nil
	})

	must.Get(js.Eval("prelude.js", qjs.Code(prelude)))
	if _, err := js.Eval("plugin.js", qjs.Code(call.Bundle)); err != nil {
		return result, failure(err)
	}
	// The name and arguments go in as JSON string literals, which are
	// valid JavaScript and cannot break out of the call.
	name := must.Get(json.Marshal(call.Function))
	quoted := must.Get(json.Marshal(string(args)))
	settled, err := js.Eval("invoke.js", qjs.Code(invoke+"("+string(name)+", "+string(quoted)+")"))
	if err != nil {
		return result, failure(err)
	}
	// Eval waits for the promise, so this is what it settled to.
	out := settled.String()
	if len(out) > MaxResult {
		return result, &Error{Message: fmt.Sprintf("The plugin answered with more than %d MB", MaxResult>>20)}
	}
	result.Value = json.RawMessage(out)
	return result, nil
}

func orEmpty(args []any) []any {
	if args == nil {
		return []any{}
	}
	return args
}

// failure is an exception from the plugin, its message first line only:
// the rest is the interpreter's stack, which means little to an admin.
func failure(err error) error {
	message := err.Error()
	if i := strings.Index(message, "\n"); i > 0 {
		message = message[:i]
	}
	message = strings.TrimPrefix(message, "Error: ")
	if strings.Contains(message, "out of memory") {
		message = "The plugin ran out of memory"
	}
	return &Error{Message: message}
}

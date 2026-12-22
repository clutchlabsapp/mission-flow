package jsvm

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func run(t *testing.T, bundle, function string, args []any, hosts map[string]Host) (Result, error) {
	t.Helper()
	return Run(context.Background(), Call{Bundle: bundle, Function: function, Args: args, Hosts: hosts, Time: 3 * time.Second})
}

func pluginError(t *testing.T, err error) string {
	t.Helper()
	var plugin *Error
	if !errors.As(err, &plugin) {
		t.Fatalf("want a plugin error, got %v", err)
	}
	return plugin.Message
}

func TestCallsAFunctionWithItsArguments(t *testing.T) {
	result, err := run(t, `globalThis.__plugin = { add: (a, b) => ({ sum: a.n + b }) }`, "add", []any{map[string]int{"n": 2}, 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Value) != `{"sum":5}` {
		t.Fatalf("got %s", result.Value)
	}
}

func TestAwaitsAnAsyncFunctionAndFindsNestedNames(t *testing.T) {
	result, err := run(t, `globalThis.__plugin = { schedules: { nightly: async () => { await null; return "done" } } }`,
		"schedules.nightly", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Value) != `"done"` {
		t.Fatalf("got %s", result.Value)
	}
}

func TestNothingReturnedIsNull(t *testing.T) {
	result, err := run(t, `globalThis.__plugin = { quiet() {} }`, "quiet", nil, nil)
	if err != nil || string(result.Value) != "null" {
		t.Fatalf("got %s, %v", result.Value, err)
	}
}

func TestAMissingFunctionIsNamed(t *testing.T) {
	_, err := run(t, `globalThis.__plugin = {}`, "beforeSave", nil, nil)
	if message := pluginError(t, err); message != "The plugin has no function beforeSave" {
		t.Fatalf("got %q", message)
	}
}

func TestAThrownErrorIsItsMessage(t *testing.T) {
	_, err := run(t, `globalThis.__plugin = { go() { throw new Error("Amount is too high") } }`, "go", nil, nil)
	if message := pluginError(t, err); message != "Amount is too high" {
		t.Fatalf("got %q", message)
	}
}

func TestConsoleIsCaptured(t *testing.T) {
	result, err := run(t, `globalThis.__plugin = { go() { console.log("hello", { a: 1 }); console.warn("careful") } }`, "go", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Logs) != 2 || result.Logs[0] != (Log{"info", `hello {"a":1}`}) || result.Logs[1] != (Log{"warn", "careful"}) {
		t.Fatalf("got %+v", result.Logs)
	}
}

func TestHostFunctionsAreTheWayOut(t *testing.T) {
	hosts := map[string]Host{
		"records.get": func(_ context.Context, args json.RawMessage) (any, error) {
			var parsed []string
			if err := json.Unmarshal(args, &parsed); err != nil {
				return nil, err
			}
			if parsed[1] == "missing" {
				return nil, errors.New("No such record")
			}
			return map[string]string{"object": parsed[0], "id": parsed[1]}, nil
		},
	}
	bundle := `globalThis.__plugin = {
	  found: () => __mf.call("records.get", "person", "42"),
	  caught() { try { __mf.call("records.get", "person", "missing") } catch (e) { return "caught: " + e.message } },
	  denied: () => __mf.call("email.send", {}),
	}`
	result, err := run(t, bundle, "found", nil, hosts)
	if err != nil || string(result.Value) != `{"id":"42","object":"person"}` {
		t.Fatalf("got %s, %v", result.Value, err)
	}
	result, err = run(t, bundle, "caught", nil, hosts)
	if err != nil || string(result.Value) != `"caught: No such record"` {
		t.Fatalf("got %s, %v", result.Value, err)
	}
	_, err = run(t, bundle, "denied", nil, hosts)
	if message := pluginError(t, err); !strings.Contains(message, "may not use email.send") {
		t.Fatalf("got %q", message)
	}
}

func TestTheBridgeIsOutOfReach(t *testing.T) {
	result, err := run(t, `globalThis.__plugin = { look: () => [typeof __mf_host, typeof __mf_log, typeof std, typeof os, typeof bjson] }`,
		"look", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Value) != `["undefined","undefined","undefined","undefined","undefined"]` {
		t.Fatalf("got %s", result.Value)
	}
}

func TestNoFilesCanBeReadOrWritten(t *testing.T) {
	bundle := `globalThis.__plugin = { async go() {
	  const os = await import("qjs:os"), std = await import("qjs:std");
	  const out = [];
	  out.push(os.readdir("/")[1]);
	  out.push(std.open("/etc/passwd", "r") === null);
	  out.push(std.open("/written.txt", "w") === null);
	  out.push(std.getenv("HOME") === undefined);
	  return out;
	} }`
	result, err := run(t, bundle, "go", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out []any
	if err := json.Unmarshal(result.Value, &out); err != nil {
		t.Fatal(err)
	}
	// readdir's second answer is its error number: anything but 0 failed.
	if out[0] == 0.0 || out[1] != true || out[2] != true || out[3] != true {
		t.Fatalf("the sandbox reached outside: %s", result.Value)
	}
}

func TestAnEndlessLoopIsStopped(t *testing.T) {
	started := time.Now()
	_, err := Run(context.Background(), Call{Bundle: `globalThis.__plugin = { spin() { for (;;) {} } }`, Function: "spin",
		Time: 300 * time.Millisecond})
	if message := pluginError(t, err); !strings.Contains(message, "took longer than") {
		t.Fatalf("got %q", message)
	}
	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf("stopped after %s", elapsed)
	}
	// The next call is unharmed.
	result, err := run(t, `globalThis.__plugin = { ok: () => 1 }`, "ok", nil, nil)
	if err != nil || string(result.Value) != "1" {
		t.Fatalf("got %s, %v", result.Value, err)
	}
}

func TestMemoryIsCapped(t *testing.T) {
	_, err := run(t, `globalThis.__plugin = { grow() { const a = []; for (;;) a.push(new Array(10000).fill(1.5)) } }`,
		"grow", nil, nil)
	if message := pluginError(t, err); !strings.Contains(message, "memory") && !strings.Contains(message, "took longer") {
		t.Fatalf("got %q", message)
	}
}

func TestCapMemorySetsAMaximum(t *testing.T) {
	out, err := capMemory(quickjsWasm, 512)
	if err != nil {
		t.Fatal(err)
	}
	again, err := capMemory(out, 256)
	if err != nil || len(again) != len(out) {
		t.Fatalf("recapping changed the size: %d vs %d, %v", len(again), len(out), err)
	}
	if _, err := capMemory(quickjsWasm, 1); err == nil {
		t.Error("capped below what the module starts with")
	}
	head := "\x00asm\x01\x00\x00\x00"
	long := strings.Repeat("\xff", 11)
	for name, module := range map[string]string{
		"not a module": "nope", "no sections": head, "a cut-off size": head + "\x01\x80", "an endless size": head + "\x01" + long,
		"a cut-off section": head + "\x01\x05a", "no memory count": head + "\x05\x00", "two memories": head + "\x05\x03\x02\x00\x01",
		"a cut-off memory": head + "\x05\x02\x01\x00",
	} {
		if _, err := capMemory([]byte(module), 1); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestAValidationErrorBecomesItsFieldErrors(t *testing.T) {
	result, err := run(t, `class ValidationError extends Error { constructor(e) { super("x"); this.name = "ValidationError"; this.errors = e } }
	globalThis.__plugin = { check() { throw new ValidationError([{ field: "amount", message: "Too high" }]) } }`, "check", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Value) != `{"$validation":[{"field":"amount","message":"Too high"}]}` {
		t.Fatalf("got %s", result.Value)
	}
}

func TestAnythingOddIsAnErrorNotACrash(t *testing.T) {
	big := strings.Repeat("a", MaxResult+1)
	hosts := map[string]Host{
		"unwritable": func(context.Context, json.RawMessage) (any, error) { return make(chan int), nil },
		"huge":       func(context.Context, json.RawMessage) (any, error) { return big, nil },
	}
	if _, err := run(t, "", "x", []any{make(chan int)}, nil); err == nil {
		t.Error("arguments that aren't JSON were accepted")
	}
	for name, code := range map[string]string{
		"broken code":           `this is not JavaScript`,
		"a host's odd answer":   `globalThis.__plugin = { x: () => __mf.call("unwritable") }`,
		"a host's huge answer":  `globalThis.__plugin = { x: () => __mf.call("huge") }`,
		"a huge answer":         `globalThis.__plugin = { x: () => "a".repeat(5 << 20) }`,
		"a rejected promise":    `globalThis.__plugin = { x: () => Promise.reject(new Error("no")) }`,
		"a circular answer":     `globalThis.__plugin = { x: () => { const a = {}; a.a = a; return a } }`,
		"a promise of circular": `globalThis.__plugin = { x: async () => { const a = {}; a.a = a; return a } }`,
		"no plugin":             ``,
	} {
		if result, err := run(t, code, "x", nil, hosts); err == nil {
			t.Errorf("%s was accepted: %.80s", name, result.Value)
		}
	}
}

func TestAHostThatPanicsIsAnError(t *testing.T) {
	_, err := run(t, `globalThis.__plugin = { x: () => __mf.call("boom") }`, "x", nil,
		map[string]Host{"boom": func(context.Context, json.RawMessage) (any, error) { panic("the host broke") }})
	if err == nil || !strings.Contains(err.Error(), "the host broke") {
		t.Errorf("a panic became %v", err)
	}
	if err := stopped(context.Background(), time.Second, "a bug"); err.Error() != "The plugin stopped: a bug" {
		t.Errorf("the interpreter's own panic became %v", err)
	}
}

func TestACallThatIsAlreadyOverDoesNotStart(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, err := Run(ctx, Call{Bundle: `globalThis.__plugin = { x: () => 1 }`, Function: "x", Time: time.Second}); err == nil {
		t.Error("ran after its time was over")
	}
}

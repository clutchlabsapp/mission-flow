package serve

import "testing"

func TestOptionsAreReadAsVaporReadThem(t *testing.T) {
	getenv := func(key string) string { return map[string]string{"PORT": "9000"}[key] }
	options, err := ParseOptions(nil, getenv)
	if err != nil || options.Env != "development" || options.Hostname != "127.0.0.1" || options.Port != 9000 || options.IsProduction() {
		t.Errorf("%+v %v", options, err)
	}
	options, err = ParseOptions([]string{"--env", "production", "--hostname", "0.0.0.0", "-p", "8081"}, getenv)
	if err != nil || !options.IsProduction() || options.Hostname != "0.0.0.0" || options.Port != 8081 {
		t.Errorf("%+v %v", options, err)
	}
	if _, err := ParseOptions([]string{"--port"}, getenv); err == nil {
		t.Error("a flag without a value")
	}
	if _, err := ParseOptions([]string{"--colour", "blue"}, getenv); err == nil {
		t.Error("an unknown flag")
	}
}

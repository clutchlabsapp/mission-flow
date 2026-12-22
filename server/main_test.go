package main

import "testing"

func TestCommandsThatCannotRunFail(t *testing.T) {
	if code := run("nonsense", nil); code != 1 {
		t.Errorf("an unknown command exits %d", code)
	}
	// Nothing answers on port 1.
	if code := run("health", []string{"--port", "1"}); code == 0 {
		t.Error("a server that isn't there is healthy")
	}
}

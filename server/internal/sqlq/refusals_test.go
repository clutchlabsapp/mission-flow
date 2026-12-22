package sqlq

import "testing"

// These are mistakes in MissionFlow's own code, so they stop it at once.
func TestMistakesInAQueryPanic(t *testing.T) {
	for name, build := range map[string]func(){
		"a part of another type": func() { Q("SELECT ", 7) },
		"a missing value":        func() { Text("SELECT ?, ?", 1).Build() },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s was accepted", name)
				}
			}()
			build()
		}()
	}
}

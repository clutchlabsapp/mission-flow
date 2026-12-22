package must

import (
	"errors"
	"testing"
)

func TestGet(t *testing.T) {
	if Get(3, nil) != 3 {
		t.Error("lost the value")
	}
	defer func() {
		if recover() == nil {
			t.Error("an error went unnoticed")
		}
	}()
	Get(3, errors.New("no"))
}

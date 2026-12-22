package help

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

// broken is documentation whose files can be listed but not opened.
type broken struct{ fstest.MapFS }

func (b broken) Open(name string) (fs.File, error) {
	if strings.HasSuffix(name, ".md") {
		return nil, fs.ErrPermission
	}
	return b.MapFS.Open(name)
}

func (b broken) ReadFile(string) ([]byte, error) { return nil, fs.ErrPermission }

func TestDocumentationThatCannotBeReadIsAnError(t *testing.T) {
	if _, err := Read(broken{fstest.MapFS{"README.md": {Data: []byte("# Hi")}}}); err == nil {
		t.Error("read pages that can't be opened")
	}
	if _, err := Read(missing{}); err == nil {
		t.Error("read a folder that isn't there")
	}
}

type missing struct{}

func (missing) Open(string) (fs.File, error) { return nil, fs.ErrNotExist }

func TestLinksThatAreNotAddressesStayAsWritten(t *testing.T) {
	if got := imageAt("%zz", "a.md"); got != "%zz" {
		t.Errorf("got %q", got)
	}
	if href, external := linkTo("%zz", "a.md"); href != "%zz" || external {
		t.Errorf("got %q, %v", href, external)
	}
}

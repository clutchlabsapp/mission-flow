package store

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

// scratchPostgres makes an empty database on the server and drops it after.
func scratchPostgres(t *testing.T, server string) string {
	t.Helper()
	admin, err := db.Open(context.Background(), server)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("mf_test_%d", time.Now().UnixNano())
	if _, err := admin.Write.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		admin.Write.Exec("DROP DATABASE " + name + " WITH (FORCE)")
		admin.Close()
	})
	parsed, _ := url.Parse(server)
	parsed.Path = "/" + name
	return parsed.String()
}

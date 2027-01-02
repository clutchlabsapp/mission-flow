package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-git/go-git/v5/plumbing/transport/client"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"

	"github.com/clutchlabsapp/mission-flow/server/internal/netguard"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/seed"
	"github.com/clutchlabsapp/mission-flow/server/internal/serve"
)

// The app reaches only public addresses, directly, and sends real email,
// which leaves things a test can't do with it. This server is the app with
// those changed:
//
//   - MAIL_CATCHER is a folder each email is written to, whole, in place of
//     being sent (mail.go), so a test can read a password reset's code.
//   - WEB_STAND_IN is the address of a pretend service on this machine.
//     Every web request a plugin makes goes there instead, whatever host it
//     asked for, so nothing a payment test does reaches the real service.
//   - STORAGE_TIME_SECONDS is how long a storage plugin's call may run, so
//     a test of a slow store needn't wait the full minute.
//   - PLUGIN_RELEASES is a folder with a plugin's releases, each in a folder
//     named by its tag. Every plugin address leads to them, so a test can
//     publish a newer one.
//   - The plugin catalog and plugins' repositories are read through the
//     proxy the environment names, for machines with no other way out.
func runServer(ctx context.Context, port string, log *slog.Logger) error {
	prepared, err := serve.Prepare(ctx, log)
	if err != nil {
		return err
	}
	defer prepared.DB.Close()
	admin := seed.AdminFromEnvironment(os.Getenv)
	handler, site, err := serve.Boot(ctx, prepared, &admin, log)
	if err != nil {
		return err
	}

	if standIn := os.Getenv("WEB_STAND_IN"); standIn != "" {
		to, err := url.Parse(standIn)
		if err != nil {
			return err
		}
		handler.Plugins.HTTP = &http.Client{Transport: sentTo{to}}
	}

	if seconds := os.Getenv("STORAGE_TIME_SECONDS"); seconds != "" {
		n, err := strconv.Atoi(seconds)
		if err != nil {
			return err
		}
		handler.Plugins.StorageTime = time.Duration(n) * time.Second
	}

	if folder := os.Getenv("MAIL_CATCHER"); folder != "" {
		handler.Email.Sender = caught{folder}
	}

	if folder := os.Getenv("PLUGIN_RELEASES"); folder != "" {
		handler.PluginSource = releasesIn(folder)
	}

	proxied := &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 10 * time.Second}
	client.InstallProtocol("https", githttp.NewClient(&http.Client{
		Transport: netguard.Capped(proxied, plugins.MaxDownload), Timeout: time.Minute,
	}))
	handler.FetchCatalog = func(ctx context.Context, address string) ([]byte, error) {
		return download(ctx, &http.Client{Transport: proxied, Timeout: 30 * time.Second}, address)
	}

	server := &http.Server{Addr: net.JoinHostPort("127.0.0.1", port), Handler: site, ReadHeaderTimeout: 10 * time.Second}
	serve.Background(ctx, prepared, handler)
	go func() {
		<-ctx.Done()
		closing, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		server.Shutdown(closing)
	}()
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func download(ctx context.Context, over *http.Client, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	resp, err := over.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the catalog's address answered %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

// sentTo sends every request to one address. The host it was meant for
// travels as X-Meant-For.
type sentTo struct{ to *url.URL }

func (s sentTo) RoundTrip(req *http.Request) (*http.Response, error) {
	sent := req.Clone(req.Context())
	sent.Header.Set("X-Meant-For", strings.ToLower(req.URL.Hostname()))
	sent.URL.Scheme, sent.URL.Host, sent.Host = s.to.Scheme, s.to.Host, s.to.Host
	return http.DefaultTransport.RoundTrip(sent)
}

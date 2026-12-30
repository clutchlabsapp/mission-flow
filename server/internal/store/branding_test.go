package store

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestBranding(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	b, err := CurrentBranding(ctx, d)
	if err != nil || b.AppName != "MissionFlow" || b.Public().HasLogo {
		t.Fatal(b, err)
	}
	// The colours and the logo are saved apart, so saving the colours from
	// a copy read before the logo was uploaded keeps the logo.
	stale := b
	if err := SaveLogo(ctx, d, []byte("\x89PNG"), "image/png", nil); err != nil {
		t.Fatal(err)
	}
	stale.AppName, stale.Light.Accent, stale.DefaultMode = "Acme", "#123456", ThemeDark
	if err := SaveBranding(ctx, d, &stale); err != nil {
		t.Fatal(err)
	}
	read, err := CurrentBranding(ctx, d)
	public := read.Public()
	if err != nil || public.AppName != "Acme" || public.DefaultMode != ThemeDark || !public.HasLogo ||
		public.LogoVersion == nil || public.Light.Accent != "#123456" || string(read.Logo) != "\x89PNG" || *read.LogoType != "image/png" {
		t.Errorf("read = %+v, %v", public, err)
	}
	if err := SaveLogo(ctx, d, nil, "", nil); err != nil {
		t.Fatal(err)
	}
	if read, _ := CurrentBranding(ctx, d); read.Public().HasLogo || read.AppName != "Acme" {
		t.Errorf("after removing the logo = %+v", read.Public())
	}
	// An SVG's PNG goes when the logo it was drawn from does.
	if err := SaveLogo(ctx, d, []byte("<svg/>"), "image/svg+xml", []byte("png")); err != nil {
		t.Fatal(err)
	}
	read, _ = CurrentBranding(ctx, d)
	if icon, err := LogoIcon(ctx, d); err != nil || string(icon) != "png" || !read.Public().LogoIsSVG {
		t.Errorf("icon = %q, %v", icon, err)
	}
	if err := SaveLogo(ctx, d, []byte("<svg/>"), "image/svg+xml", nil); err != nil {
		t.Fatal(err)
	}
	if icon, err := LogoIcon(ctx, d); err != nil || icon != nil {
		t.Errorf("a replaced logo kept its old icon: %q, %v", icon, err)
	}
}

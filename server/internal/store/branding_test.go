package store

import (
	"context"
	"testing"
)

func TestBranding(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	b, err := CurrentBranding(ctx, d)
	if err != nil || b.AppName != "Mission Flow" || b.Public().HasLogo {
		t.Fatal(b, err)
	}
	// The colours and the logo are saved apart, so saving the colours from
	// a copy read before the logo was uploaded keeps the logo.
	stale := b
	if err := SaveLogo(ctx, d, []byte("\x89PNG"), "image/png"); err != nil {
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
	if err := SaveLogo(ctx, d, nil, ""); err != nil {
		t.Fatal(err)
	}
	if read, _ := CurrentBranding(ctx, d); read.Public().HasLogo || read.AppName != "Acme" {
		t.Errorf("after removing the logo = %+v", read.Public())
	}
}

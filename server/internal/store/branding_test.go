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
	png := "image/png"
	b.AppName, b.Logo, b.LogoType, b.Light.Accent = "Acme", []byte("\x89PNG"), &png, "#123456"
	if err := SaveBranding(ctx, d, &b); err != nil {
		t.Fatal(err)
	}
	b.DefaultMode = ThemeDark
	if err := SaveBranding(ctx, d, &b); err != nil {
		t.Fatal(err)
	}
	read, err := CurrentBranding(ctx, d)
	public := read.Public()
	if err != nil || public.AppName != "Acme" || public.DefaultMode != ThemeDark || !public.HasLogo ||
		public.LogoVersion == nil || public.Light.Accent != "#123456" || string(read.Logo) != "\x89PNG" {
		t.Errorf("read = %+v, %v", public, err)
	}
}

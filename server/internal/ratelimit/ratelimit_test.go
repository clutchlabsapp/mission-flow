package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterAllowsLimitPerWindowPerKey(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := &Limiter{Limit: 2, Window: time.Minute, Now: func() time.Time { return now }}
	if !l.Allow("a") || !l.Allow("a") || l.Allow("a") {
		t.Fatal("a's third request in a minute was allowed, or an earlier one refused")
	}
	if !l.Allow("b") {
		t.Fatal("b was limited by a")
	}
	now = now.Add(time.Minute)
	if !l.Allow("a") {
		t.Fatal("a was still limited after the window")
	}
	if len(l.windows) != 1 {
		t.Errorf("finished windows were kept: %v", l.windows)
	}
}

package config

import "testing"

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestDefaults(t *testing.T) {
	c := FromEnvironment(env(nil))
	if c.DatabaseURL != "sqlite://mission-flow.sqlite" || c.SessionTTLDays != 14 || c.TrustedProxy ||
		c.SessionCookieSecure != nil || c.EventRetentionDays != 7 || c.EventLagSeconds != 5 || c.EmailLogOnly {
		t.Errorf("%+v", c)
	}
}

func TestSettingsAreRead(t *testing.T) {
	c := FromEnvironment(env(map[string]string{
		"DATABASE_URL": "postgres://h/db", "TRUSTED_PROXY": "Yes", "SESSION_TTL_DAYS": "3",
		"SESSION_COOKIE_SECURE": "false", "EVENT_RETENTION_DAYS": "0", "EVENT_LAG_SECONDS": "-1",
		"EMAIL_DELIVERY": "LOG",
	}))
	if c.DatabaseURL != "postgres://h/db" || !c.TrustedProxy || c.SessionTTLDays != 3 ||
		c.SessionCookieSecure == nil || *c.SessionCookieSecure || c.EventRetentionDays != 1 || c.EventLagSeconds != 0 ||
		!c.EmailLogOnly {
		t.Errorf("%+v", c)
	}
}

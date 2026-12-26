package config

import "testing"

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestDefaults(t *testing.T) {
	c := FromEnvironment(env(nil))
	if c.DatabaseURL != "sqlite://mission-flow.sqlite" || c.SessionTTLDays != 14 || c.TrustedProxies != 0 ||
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
	if c.DatabaseURL != "postgres://h/db" || c.TrustedProxies != 1 || c.SessionTTLDays != 3 ||
		c.SessionCookieSecure == nil || *c.SessionCookieSecure || c.EventRetentionDays != 1 || c.EventLagSeconds != 0 ||
		!c.EmailLogOnly {
		t.Errorf("%+v", c)
	}
}

func TestTrustedProxyIsYesOrACount(t *testing.T) {
	for value, want := range map[string]int{"": 0, "false": 0, "true": 1, "1": 1, "2": 2, "-1": 0, "nonsense": 0} {
		if got := FromEnvironment(env(map[string]string{"TRUSTED_PROXY": value})).TrustedProxies; got != want {
			t.Errorf("%q: %d, want %d", value, got, want)
		}
	}
}

func TestAnHTTPSDomainTrustsNoProxy(t *testing.T) {
	c := FromEnvironment(env(map[string]string{"HTTPS_DOMAIN": " CRM.Example.org. ", "TRUSTED_PROXY": "true"}))
	if c.HTTPSDomain != "crm.example.org" || c.TrustedProxies != 0 || c.CertificatesDir != "certificates" {
		t.Errorf("%+v", c)
	}
	if c := FromEnvironment(env(map[string]string{"CERTIFICATES_DIR": "/data/certificates"})); c.HTTPSDomain != "" || c.CertificatesDir != "/data/certificates" {
		t.Errorf("%+v", c)
	}
}

package platformconfig

import "testing"

func TestLoadValidatesProductOriginsAndDistinctHosts(t *testing.T) {
	values := map[string]string{
		"PLATFORM_ACCOUNTS_URL":                  "https://accounts.example.test",
		"PLATFORM_DEVELOPERS_URL":                "https://developers.example.test",
		"PLATFORM_API_URL":                       "https://api.example.test",
		"PLATFORM_DOCS_URL":                      "https://docs.example.test",
		"PLATFORM_API_AUDIENCE":                  "https://api.example.test",
		"PLATFORM_OIDC_ISSUER":                   "https://auth.example.test/auth/v1/",
		"PLATFORM_OIDC_LOGIN_SCOPES":             "openid profile email",
		"PLATFORM_ACCOUNTS_OIDC_CLIENT_ID":       "accounts",
		"PLATFORM_ACCOUNTS_OIDC_CLIENT_SECRET":   "test-secret",
		"PLATFORM_DEVELOPERS_OIDC_CLIENT_ID":     "developers",
		"PLATFORM_DEVELOPERS_OIDC_CLIENT_SECRET": "test-secret",
		"PLATFORM_TRUSTED_PROXY_CIDRS":           "10.0.0.0/8",
		"SESSION_ENCRYPT":                        "true",
		"SESSION_SECURE_COOKIE":                  "true",
		"APP_KEY":                                "test-key",
		"APP_DEBUG":                              "false",
		"DATABASE_URL":                           "postgres://app:test@127.0.0.1/platform",
	}
	getenv := func(key string) string { return values[key] }

	got, err := Load(getenv, "production")
	if err != nil {
		t.Fatal(err)
	}
	if got.AccountsURL.Hostname() != "accounts.example.test" || len(got.TrustedProxyCIDRs) != 1 {
		t.Fatalf("unexpected platform config: %+v", got)
	}

	values["PLATFORM_API_URL"] = "https://accounts.example.test"
	if _, err := Load(getenv, "production"); err == nil {
		t.Fatal("expected duplicate product host to fail")
	}
}

func TestLoadRejectsInsecureProductionOriginAndInvalidProxyCIDR(t *testing.T) {
	values := map[string]string{
		"PLATFORM_ACCOUNTS_URL":                  "http://accounts.example.test",
		"PLATFORM_DEVELOPERS_URL":                "https://developers.example.test",
		"PLATFORM_API_URL":                       "https://api.example.test",
		"PLATFORM_DOCS_URL":                      "https://docs.example.test",
		"PLATFORM_API_AUDIENCE":                  "https://api.example.test",
		"PLATFORM_OIDC_ISSUER":                   "https://auth.example.test/auth/v1/",
		"PLATFORM_OIDC_LOGIN_SCOPES":             "openid profile email",
		"PLATFORM_ACCOUNTS_OIDC_CLIENT_ID":       "accounts",
		"PLATFORM_ACCOUNTS_OIDC_CLIENT_SECRET":   "test-secret",
		"PLATFORM_DEVELOPERS_OIDC_CLIENT_ID":     "developers",
		"PLATFORM_DEVELOPERS_OIDC_CLIENT_SECRET": "test-secret",
		"SESSION_ENCRYPT":                        "true",
		"SESSION_SECURE_COOKIE":                  "true",
	}
	getenv := func(key string) string { return values[key] }
	if _, err := Load(getenv, "production"); err == nil {
		t.Fatal("expected HTTP production origin to fail")
	}

	values["PLATFORM_ACCOUNTS_URL"] = "http://accounts.example.test"
	values["PLATFORM_TRUSTED_PROXY_CIDRS"] = "not-a-cidr"
	if _, err := Load(getenv, "local"); err == nil {
		t.Fatal("expected invalid proxy CIDR to fail")
	}

	values["PLATFORM_TRUSTED_PROXY_CIDRS"] = "0.0.0.0/0"
	if _, err := Load(getenv, "local"); err == nil {
		t.Fatal("expected global proxy CIDR to fail")
	}
}

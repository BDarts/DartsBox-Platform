package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	for key, value := range map[string]string{
		"APP_ENV":                                "testing",
		"PLATFORM_ACCOUNTS_URL":                  "http://accounts.dartsbox.test",
		"PLATFORM_DEVELOPERS_URL":                "http://developers.dartsbox.test",
		"PLATFORM_API_URL":                       "http://api.dartsbox.test",
		"PLATFORM_DOCS_URL":                      "http://docs.dartsbox.test",
		"PLATFORM_API_AUDIENCE":                  "https://api.dartsbox.test",
		"PLATFORM_OIDC_ISSUER":                   "https://auth.example.test/auth/v1/",
		"PLATFORM_OIDC_LOGIN_SCOPES":             "openid profile email",
		"PLATFORM_ACCOUNTS_OIDC_CLIENT_ID":       "accounts-test",
		"PLATFORM_ACCOUNTS_OIDC_CLIENT_SECRET":   "test-only-secret",
		"PLATFORM_DEVELOPERS_OIDC_CLIENT_ID":     "developers-test",
		"PLATFORM_DEVELOPERS_OIDC_CLIENT_SECRET": "test-only-secret",
		"PLATFORM_TRUSTED_PROXY_CIDRS":           "",
	} {
		t.Setenv(key, value)
	}
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

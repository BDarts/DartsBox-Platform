package platformconfig

import (
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/config"
)

type Config struct {
	AccountsURL       *url.URL
	DevelopersURL     *url.URL
	APIURL            *url.URL
	DocsURL           *url.URL
	APIAudience       string
	OIDCIssuer        string
	AccountsOIDC      OIDCClient
	DevelopersOIDC    OIDCClient
	OIDCScopes        []string
	TrustedProxyCIDRs []string
}

type OIDCClient struct {
	ID                string
	Secret            string
	RedirectURL       string
	LogoutRedirectURL string
}

func LoadFromEnv(env *config.Env, appEnv string) (Config, error) {
	return Load(func(name string) string { return env.String(name) }, appEnv)
}

func Load(getenv func(string) string, appEnv string) (Config, error) {
	accounts, err := productURL("PLATFORM_ACCOUNTS_URL", getenv("PLATFORM_ACCOUNTS_URL"), appEnv)
	if err != nil {
		return Config{}, err
	}
	developers, err := productURL("PLATFORM_DEVELOPERS_URL", getenv("PLATFORM_DEVELOPERS_URL"), appEnv)
	if err != nil {
		return Config{}, err
	}
	api, err := productURL("PLATFORM_API_URL", getenv("PLATFORM_API_URL"), appEnv)
	if err != nil {
		return Config{}, err
	}
	docs, err := productURL("PLATFORM_DOCS_URL", getenv("PLATFORM_DOCS_URL"), appEnv)
	if err != nil {
		return Config{}, err
	}
	hosts := map[string]string{}
	for name, origin := range map[string]*url.URL{"accounts": accounts, "developers": developers, "api": api, "docs": docs} {
		host := strings.ToLower(origin.Hostname())
		if other, exists := hosts[host]; exists {
			return Config{}, fmt.Errorf("platform %s and %s URLs must use different hosts", other, name)
		}
		hosts[host] = name
	}

	audience := strings.TrimSpace(getenv("PLATFORM_API_AUDIENCE"))
	if audience == "" {
		return Config{}, fmt.Errorf("PLATFORM_API_AUDIENCE is required")
	}
	oidcIssuer := strings.TrimSpace(getenv("PLATFORM_OIDC_ISSUER"))
	issuerURL, issuerErr := url.Parse(oidcIssuer)
	if issuerErr != nil || issuerURL == nil || issuerURL.Scheme != "https" || issuerURL.Hostname() == "" || issuerURL.User != nil || issuerURL.RawQuery != "" || issuerURL.Fragment != "" {
		return Config{}, fmt.Errorf("PLATFORM_OIDC_ISSUER must be an HTTPS issuer URL without userinfo, query or fragment")
	}
	accountsOIDC := OIDCClient{
		ID:                strings.TrimSpace(getenv("PLATFORM_ACCOUNTS_OIDC_CLIENT_ID")),
		Secret:            getenv("PLATFORM_ACCOUNTS_OIDC_CLIENT_SECRET"),
		RedirectURL:       accounts.String() + "/oidc/callback",
		LogoutRedirectURL: accounts.String() + "/signed-out",
	}
	developersOIDC := OIDCClient{
		ID:                strings.TrimSpace(getenv("PLATFORM_DEVELOPERS_OIDC_CLIENT_ID")),
		Secret:            getenv("PLATFORM_DEVELOPERS_OIDC_CLIENT_SECRET"),
		RedirectURL:       developers.String() + "/oidc/callback",
		LogoutRedirectURL: developers.String() + "/signed-out",
	}
	if accountsOIDC.ID == "" || strings.TrimSpace(accountsOIDC.Secret) == "" {
		return Config{}, fmt.Errorf("accounts OIDC client ID and secret are required")
	}
	if developersOIDC.ID == "" || strings.TrimSpace(developersOIDC.Secret) == "" {
		return Config{}, fmt.Errorf("developers OIDC client ID and secret are required")
	}
	oidcScopes := strings.Fields(getenv("PLATFORM_OIDC_LOGIN_SCOPES"))
	if len(oidcScopes) == 0 || !slices.Contains(oidcScopes, "openid") {
		return Config{}, fmt.Errorf("PLATFORM_OIDC_LOGIN_SCOPES must include openid")
	}

	var proxyCIDRs []string
	for _, value := range strings.Split(getenv("PLATFORM_TRUSTED_PROXY_CIDRS"), ",") {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(value)
		if err != nil || prefix.Bits() == 0 {
			return Config{}, fmt.Errorf("PLATFORM_TRUSTED_PROXY_CIDRS contains an invalid CIDR")
		}
		proxyCIDRs = append(proxyCIDRs, value)
	}
	if err := validateOptionalIntegrations(getenv); err != nil {
		return Config{}, err
	}
	if appEnv == "production" {
		if strings.TrimSpace(getenv("APP_KEY")) == "" {
			return Config{}, fmt.Errorf("APP_KEY is required in production")
		}
		debug, err := strconv.ParseBool(strings.TrimSpace(getenv("APP_DEBUG")))
		if err != nil || debug {
			return Config{}, fmt.Errorf("APP_DEBUG must be false in production")
		}
		if strings.TrimSpace(getenv("DATABASE_URL")) == "" {
			return Config{}, fmt.Errorf("DATABASE_URL is required in production")
		}
		if strings.TrimSpace(getenv("SESSION_DOMAIN")) != "" {
			return Config{}, fmt.Errorf("SESSION_DOMAIN must be empty for host-only production cookies")
		}
		secure, err := strconv.ParseBool(strings.TrimSpace(getenv("SESSION_SECURE_COOKIE")))
		if err != nil || !secure {
			return Config{}, fmt.Errorf("SESSION_SECURE_COOKIE must be true in production")
		}
		encrypted, err := strconv.ParseBool(strings.TrimSpace(getenv("SESSION_ENCRYPT")))
		if err != nil || !encrypted {
			return Config{}, fmt.Errorf("SESSION_ENCRYPT must be true in production")
		}
	}

	return Config{
		AccountsURL: accounts, DevelopersURL: developers, APIURL: api, DocsURL: docs,
		APIAudience: audience, OIDCIssuer: oidcIssuer, AccountsOIDC: accountsOIDC,
		DevelopersOIDC: developersOIDC, OIDCScopes: oidcScopes, TrustedProxyCIDRs: proxyCIDRs,
	}, nil
}

func productURL(name, raw, appEnv string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil || raw == "" || parsed.Scheme == "" || parsed.Hostname() == "" || parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" || strings.HasSuffix(raw, "/") {
		return nil, fmt.Errorf("%s must be an origin with a scheme and host, without a path, query, fragment or trailing slash", name)
	}
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && (appEnv == "local" || appEnv == "testing")) {
		return nil, fmt.Errorf("%s must use HTTPS outside local and testing environments", name)
	}
	if parsed.Port() != "" && appEnv != "local" && appEnv != "testing" {
		return nil, fmt.Errorf("%s must not include a public port in production", name)
	}
	return parsed, nil
}

func validateOptionalIntegrations(getenv func(string) string) error {
	for _, integration := range []struct {
		name string
		keys []string
	}{
		{name: "PLATFORM_S3_ENABLED", keys: []string{"PLATFORM_S3_ENDPOINT", "PLATFORM_S3_REGION", "PLATFORM_S3_BUCKET", "PLATFORM_S3_ACCESS_KEY_ID", "PLATFORM_S3_SECRET_ACCESS_KEY"}},
		{name: "PLATFORM_CLIENT_PROVISIONING_ENABLED", keys: []string{"PLATFORM_RAUTHY_CLIENT_ADMIN_API_KEY"}},
	} {
		enabled, err := strconv.ParseBool(strings.TrimSpace(getenv(integration.name)))
		if err != nil && strings.TrimSpace(getenv(integration.name)) != "" {
			return fmt.Errorf("%s must be a boolean", integration.name)
		}
		if !enabled {
			continue
		}
		for _, key := range integration.keys {
			if strings.TrimSpace(getenv(key)) == "" {
				return fmt.Errorf("%s requires %s", integration.name, key)
			}
		}
	}
	for _, unsupported := range []string{"PLATFORM_BANK_DETAILS_ENABLED", "PLATFORM_WEBHOOKS_ENABLED"} {
		enabled, err := strconv.ParseBool(strings.TrimSpace(getenv(unsupported)))
		if err != nil && strings.TrimSpace(getenv(unsupported)) != "" {
			return fmt.Errorf("%s must be a boolean", unsupported)
		}
		if enabled {
			return fmt.Errorf("%s is not implemented in M0", unsupported)
		}
	}
	return nil
}

package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/internal/authorization"
	"app/internal/identity/oidcbridge"
	"app/internal/platformconfig"
)

type Services struct {
	Platform       platformconfig.Config
	OIDC           *oidcbridge.Bridge
	APIBrowserOIDC *oidcbridge.Bridge
	Tokens         *authorization.AccessTokenVerifier
}

func New(env *config.Env, app *laravel.App) Services {
	platform, err := platformconfig.LoadFromEnv(env, env.String("APP_ENV"))
	if err != nil {
		panic(err)
	}

	return Services{
		Platform: platform,
		OIDC:     oidcbridge.New(platform.OIDCIssuer, platform.OIDCScopes),
		APIBrowserOIDC: oidcbridge.NewWithResource(platform.OIDCIssuer, []string{
			"openid", "profile", "email", "dartsbox.identity.read", "dartsbox.profile.read",
		}, platform.APIAudience),
		Tokens: authorization.NewAccessTokenVerifier(platform.OIDCIssuer, platform.APIAudience),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

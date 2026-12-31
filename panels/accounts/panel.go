package accounts

import (
	"context"

	"go.laravel.com/auth"
	frameworkconfig "go.laravel.com/config"

	"halogenhq.dev/halogen"
	"halogenhq.dev/halogen/react"

	"app/internal/identity"
	"app/internal/platformconfig"
	"app/models"
)

func Panel() *halogen.Panel[models.User] {
	env := frameworkconfig.ReadEnv(frameworkconfig.Root())
	platform, err := platformconfig.LoadFromEnv(env, env.String("APP_ENV"))
	if err != nil {
		panic(err)
	}

	return halogen.NewPanel("accounts", viewPanel).
		Renderer(react.New()).
		BrandName("DartsBox Accounts").
		Domain(platform.AccountsURL.Hostname()).
		Path("/").
		Theme("/build/halogen/theme.css").
		WithoutLogin().
		CustomPages(halogen.NewCustomPage(AccountPage{})).
		AssetModules(halogen.NewAssetModule(react.New(), "/build/halogen-extensions/extensions.js").Pages("Account")).
		AuthMiddleware(identity.RequirePortal("accounts"))
}

func viewPanel() auth.Ability[models.User] {
	return func(context.Context, *models.User) error { return nil }
}

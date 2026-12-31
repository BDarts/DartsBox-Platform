package developers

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

	return halogen.NewPanel("developers", viewPanel).
		Renderer(react.New()).
		BrandName("DartsBox Developers").
		Domain(platform.DevelopersURL.Hostname()).
		Path("/").
		Theme("/build/halogen/theme.css").
		WithoutLogin().
		CustomPages(halogen.NewCustomPage(OrganizationsPage{}), halogen.NewCustomPage(ApplicationReviewsPage{})).
		AssetModules(halogen.NewAssetModule(react.New(), "/build/halogen-extensions/extensions.js").Pages("Organizations", "ApplicationReviews")).
		AuthMiddleware(identity.RequirePortal("developers"))
}

func viewPanel() auth.Ability[models.User] {
	return func(context.Context, *models.User) error { return nil }
}

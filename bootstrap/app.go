package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
	"halogenhq.dev/halogen/console"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/internal/platformconfig"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/panels/accounts"
	"app/panels/developers"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:       routes.Web,
			API:       routes.API,
			APIPrefix: routes.LatestAPIPrefix,
			Channels:  routes.Channels,
			Health:    "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			platform, err := platformconfig.LoadFromEnv(config.ReadEnv(config.Root()), string(cfg.App.Env))
			if err != nil {
				panic(err)
			}
			m.Replace(middleware.TrustHosts{Hosts: []string{platform.AccountsURL.Hostname(), platform.DevelopersURL.Hostname(), platform.APIURL.Hostname()}})
			m.TrustedHeaders = []string{"X-Forwarded-For", "X-Forwarded-Proto"}
			m.TrustedProxies = platform.TrustedProxyCIDRs
			m.Global.Append(platformconfig.HostBoundary{
				AccountsHost:   platform.AccountsURL.Hostname(),
				DevelopersHost: platform.DevelopersURL.Hostname(),
				APIHost:        platform.APIURL.Hostname(),
			})

			m.Web.Append(auth.Session[models.User]{})
			// The API host uses its own encrypted, host-only session only for the
			// browser OIDC flow. API clients with Authorization headers remain stateless.
			m.StatefulAPI = true

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,
		Packages: []laravel.Package{
			console.New[models.User](),
			accounts.Panel(),
			developers.Panel(),
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}

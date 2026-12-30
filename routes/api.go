package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/v1"
	"app/internal/platformconfig"
)

const LatestAPIPrefix = "/v1"

func API(route *routing.Router, cfg *config.Config) {
	platform, err := platformconfig.LoadFromEnv(config.ReadEnv(config.Root()), string(cfg.App.Env))
	if err != nil {
		panic(err)
	}
	route.Domain(platform.APIURL.Hostname()).Group(func(route *routing.Router) {
		route.Get("/version", version)
		route.Prefix("/me").Middleware(middleware.ThrottlePerMinute(60).WithBucket("platform-api-v1")).Group(func(route *routing.Router) {
			route.Get("", v1.Me)
			route.Get("/profile", v1.Profile)
			route.Get("/preferences", v1.Preferences)
		})
		route.Get("/organizations", v1.Organizations).Middleware(middleware.ThrottlePerMinute(60).WithBucket("platform-api-v1"))
		route.Fallback(func(*web.Request) *web.Response {
			return v1.NotFound()
		})
	})
}

func version(r *web.Request) *web.Response {
	return v1.WithDocumentationLink(r, web.JSON(map[string]string{"laravel": laravel.Version}))
}

package routes

import (
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/api/v1"
	"app/handlers/developers"
	"app/handlers/oidc"
	"app/internal/identity"
	"app/internal/platformconfig"
)

func Web(route *routing.Router, cfg *config.Config) {
	platform, err := platformconfig.LoadFromEnv(config.ReadEnv(config.Root()), string(cfg.App.Env))
	if err != nil {
		panic(err)
	}
	route.Get("/oidc/login", oidc.Login).Name("login")

	route.Domain(platform.AccountsURL.Hostname()).Group(func(route *routing.Router) {
		route.Get("/oidc/callback", oidc.Callback)
		route.Get("/signed-out", oidc.SignedOut)
		route.Put("/preferences", accounts.UpdatePreferences).Middleware(identity.RequirePortal("accounts"))
		route.Get("/privacy/export", accounts.Export).Middleware(identity.RequirePortal("accounts"))
		route.Post("/privacy/deletion-request", accounts.RequestDeletion).Middleware(identity.RequirePortal("accounts"))
		route.Post("/oidc/logout", oidc.LogoutGlobal).Middleware(identity.RequirePortal("accounts"))
	})
	route.Domain(platform.DevelopersURL.Hostname()).Group(func(route *routing.Router) {
		route.Get("/oidc/callback", oidc.Callback)
		route.Get("/signed-out", oidc.SignedOut)
		route.Post("/oidc/logout", oidc.LogoutGlobal).Middleware(identity.RequirePortal("developers"))
		route.Post("/organizations", developers.CreateOrganization).Middleware(identity.RequirePortal("developers"))
		route.Post("/applications", developers.CreateApplication).Middleware(identity.RequirePortal("developers"))
		route.Post("/applications/submit", developers.SubmitApplication).Middleware(identity.RequirePortal("developers"))
		route.Post("/applications/delete", developers.DeleteApplication).Middleware(identity.RequirePortal("developers"))
		route.Post("/memberships/update", developers.UpdateMembership).Middleware(identity.RequirePortal("developers"))
		route.Post("/memberships/remove", developers.RemoveMembership).Middleware(identity.RequirePortal("developers"))
		route.Post("/organizations/transfer-ownership", developers.TransferOwnership).Middleware(identity.RequirePortal("developers"))
		route.Post("/applications/review/approve", developers.ApproveApplication).Middleware(identity.RequireRauthyAdmin())
		route.Post("/applications/review/reject", developers.RejectApplication).Middleware(identity.RequireRauthyAdmin())
	})
	route.Domain(platform.APIURL.Hostname()).Group(func(route *routing.Router) {
		route.Get("/login", oidc.APIBrowserLogin)
		route.Get("/oidc/api/callback", oidc.APIBrowserCallback)
		route.Post("/oidc/api/logout", oidc.APIBrowserLogout)
	})
	route.Domain(platform.APIURL.Hostname()).Group(func(route *routing.Router) {
		route.Get("/", apiRoot)
		route.Any("/{path...}", apiPath)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func apiRoot(r *web.Request) *web.Response {
	response := web.JSON(map[string]string{
		"service":           "DartsBox API",
		"status":            "not_ready",
		"documentation_url": v1.DocumentationURL(r),
	})
	return v1.WithDocumentationLink(r, response)
}

func apiPath(r *web.Request) *web.Response {
	if r.URL.Path == LatestAPIPrefix || strings.HasPrefix(r.URL.Path, LatestAPIPrefix+"/") {
		return v1.NotFound()
	}

	return web.Redirect(LatestAPIPrefix + r.URL.EscapedPath()).
		WithQuery(r.URL.Query()).
		WithStatus(http.StatusTemporaryRedirect)
}

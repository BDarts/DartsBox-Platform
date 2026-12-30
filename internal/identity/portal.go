package identity

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

func RequirePortal(portal string) web.Middleware {
	return portalMiddleware{portal: portal}
}

type portalMiddleware struct {
	portal string
}

func (m portalMiddleware) Handle(r *web.Request, next web.Next) *web.Response {
	if !auth.Check(r) || !r.HasSession() || r.Session().ValueOr("platform.portal", "") != m.portal {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

func RequireRauthyAdmin() web.Middleware { return rauthyAdminMiddleware{} }

type rauthyAdminMiddleware struct{}

func (rauthyAdminMiddleware) Handle(r *web.Request, next web.Next) *web.Response {
	if !auth.Check(r) || !r.HasSession() || r.Session().ValueOr("platform.portal", "") != "developers" {
		return web.Abort(http.StatusNotFound)
	}
	user := r.User[models.User]()
	for _, role := range strings.Fields(user.RauthyRoles) {
		if role == "rauthy_admin" {
			return next(r)
		}
	}
	return web.Abort(http.StatusForbidden)
}

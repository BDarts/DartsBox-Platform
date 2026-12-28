package identity

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"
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

package platformconfig

import (
	"net"
	"net/http"
	"strings"

	"go.laravel.com/web"
)

type HostBoundary struct {
	AccountsHost   string
	DevelopersHost string
	APIHost        string
}

func (m HostBoundary) Handle(r *web.Request, next web.Next) *web.Response {
	host := strings.ToLower(r.Host)
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	path := r.URL.Path

	switch host {
	case strings.ToLower(m.AccountsHost), strings.ToLower(m.DevelopersHost):
		if path == "/v1" || strings.HasPrefix(path, "/v1/") {
			return web.Abort(http.StatusNotFound)
		}
	case strings.ToLower(m.APIHost):
		// Let the API and web routers handle unversioned aliases and JSON 404s.
	default:
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

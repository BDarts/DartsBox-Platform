package v1

import (
	"strings"

	"go.laravel.com/web"

	"app/services"
)

func DocumentationURL(r *web.Request) string {
	return services.From(r).Platform.DocsURL.String() + "/docs/api"
}

func WithDocumentationLink(r *web.Request, response *web.Response) *web.Response {
	for _, value := range r.URL.Query()["include"] {
		for _, include := range strings.Split(value, ",") {
			if strings.TrimSpace(include) == "docs" {
				return response.WithHeader("Link", "<"+DocumentationURL(r)+">; rel=\"help\"")
			}
		}
	}

	return response
}

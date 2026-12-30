package v1

import (
	"strings"

	"go.laravel.com/web"

	"app/services"
)

func WithDocumentationLink(r *web.Request, response *web.Response) *web.Response {
	for _, value := range r.URL.Query()["include"] {
		for _, include := range strings.Split(value, ",") {
			if strings.TrimSpace(include) == "docs" {
				docsURL := services.From(r).Platform.DocsURL.String()
				return response.WithHeader("Link", "<"+docsURL+"/docs/api>; rel=\"help\"")
			}
		}
	}

	return response
}

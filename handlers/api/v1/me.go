package v1

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/internal/authorization"
	"app/models"
	"app/services"
)

func Me(r *web.Request) *web.Response {
	actor, response := actorFor(r, "dartsbox.identity.read")
	if response != nil {
		return response
	}
	result := map[string]any{"issuer": actor.Issuer, "subject": actor.Subject}
	if actor.HasScope("dartsbox.profile.read") {
		allowed, err := clientCanUseScope(r, actor, "dartsbox.profile.read")
		if err != nil {
			return serverError()
		}
		if allowed {
			user, response := userFor(r, actor)
			if response != nil {
				return response
			}
			result["name"] = user.Name
			result["email"] = user.Email
			result["email_verified"] = user.EmailVerifiedAt != nil
		}
	}
	return WithDocumentationLink(r, web.JSON(result).WithHeader("Cache-Control", "no-store"))
}

func Profile(r *web.Request) *web.Response {
	actor, response := actorFor(r, "dartsbox.profile.read")
	if response != nil {
		return response
	}
	user, response := userFor(r, actor)
	if response != nil {
		return response
	}
	return WithDocumentationLink(r, web.JSON(map[string]any{
		"name":           user.Name,
		"email":          user.Email,
		"email_verified": user.EmailVerifiedAt != nil,
	}).WithHeader("Cache-Control", "no-store"))
}

func Preferences(r *web.Request) *web.Response {
	actor, response := actorFor(r, "dartsbox.preferences.read")
	if response != nil {
		return response
	}
	user, response := userFor(r, actor)
	if response != nil {
		return response
	}
	preference, err := model.Query[models.UserPreference]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			preference = models.UserPreference{UserID: user.ID, Locale: "en", Timezone: "UTC"}
		} else {
			return serverError()
		}
	}
	return WithDocumentationLink(r, web.JSON(preference).WithHeader("Cache-Control", "no-store"))
}

func Organizations(r *web.Request) *web.Response {
	actor, response := actorFor(r, "dartsbox.organizations.read")
	if response != nil {
		return response
	}
	user, response := userFor(r, actor)
	if response != nil {
		return response
	}
	memberships, err := model.Query[models.OrganizationMembership]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return serverError()
	}
	organizations := make([]map[string]any, 0, len(memberships))
	for _, membership := range memberships {
		organization, err := model.Find[models.Organization](r, membership.OrganizationID)
		if err != nil || organization.Status != "active" {
			continue
		}
		organizations = append(organizations, map[string]any{"id": organization.ID, "name": organization.Name, "slug": organization.Slug, "role": membership.Role})
	}
	return WithDocumentationLink(r, web.JSON(organizations).WithHeader("Cache-Control", "no-store"))
}

type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
}

func actorFor(r *web.Request, requiredScope string) (authorization.Actor, *web.Response) {
	header := r.Header.Get("Authorization")
	fromBrowserSession := false
	rawToken := ""
	if header != "" {
		if !strings.HasPrefix(header, "Bearer ") || strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")) == "" {
			return authorization.Actor{}, problemResponse(http.StatusUnauthorized, "Unauthorized")
		}
		rawToken = strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	} else if r.HasSession() {
		rawToken, _ = r.Session().Get("platform.api.access_token").(string)
		fromBrowserSession = rawToken != ""
	}
	if rawToken == "" {
		if browserNavigation(r) {
			return authorization.Actor{}, browserLoginRedirect(r)
		}
		return authorization.Actor{}, problemResponse(http.StatusUnauthorized, "Unauthorized")
	}
	actor, err := services.From(r).Tokens.Verify(r, rawToken)
	if err != nil {
		if fromBrowserSession {
			r.Session().Forget("platform.api.access_token")
			if browserNavigation(r) {
				return authorization.Actor{}, browserLoginRedirect(r)
			}
		}
		return authorization.Actor{}, problemResponse(http.StatusUnauthorized, "Unauthorized")
	}
	if !actor.HasScope(requiredScope) {
		return authorization.Actor{}, problemResponse(http.StatusForbidden, "Forbidden")
	}
	allowed, err := clientCanUseScope(r, actor, requiredScope)
	if err != nil {
		return authorization.Actor{}, serverError()
	}
	if !allowed {
		return authorization.Actor{}, problemResponse(http.StatusForbidden, "Application is not active for this scope")
	}
	return actor, nil
}

func clientCanUseScope(r *web.Request, actor authorization.Actor, scope string) (bool, error) {
	if actor.ClientID == services.From(r).Platform.AccountsOIDC.ID &&
		(scope == "dartsbox.identity.read" || scope == "dartsbox.profile.read") {
		return true, nil
	}
	return authorization.ClientCanUseScope(r, actor, scope)
}

func browserNavigation(r *web.Request) bool {
	return r.Method == http.MethodGet && strings.Contains(r.Header.Get("Accept"), "text/html")
}

func browserLoginRedirect(r *web.Request) *web.Response {
	return web.Redirect("/login?return_to="+url.QueryEscape(r.URL.RequestURI())).
		WithStatus(http.StatusFound).
		WithHeader("Cache-Control", "no-store")
}

func userFor(r *web.Request, actor authorization.Actor) (*models.User, *web.Response) {
	identity, err := model.Query[models.Identity]().WhereEq("issuer", actor.Issuer).WhereEq("subject", actor.Subject).First(r)
	if err != nil {
		return nil, problemResponse(http.StatusUnauthorized, "Unauthorized")
	}
	user, err := model.Find[models.User](r, identity.UserID)
	if err != nil {
		return nil, serverError()
	}
	return &user, nil
}

func serverError() *web.Response {
	return problemResponse(http.StatusInternalServerError, "Internal Server Error")
}

func NotFound() *web.Response {
	return problemResponse(http.StatusNotFound, "Not Found")
}

func problemResponse(status int, title string) *web.Response {
	return web.JSON(problem{Type: "about:blank", Title: title, Status: status}).
		WithStatus(status).
		WithHeader("Content-Type", "application/problem+json").
		WithHeader("Cache-Control", "no-store")
}

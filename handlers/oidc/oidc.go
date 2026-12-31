package oidc

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/internal/audit"
	"app/internal/authorization"
	"app/internal/identity"
	"app/internal/identity/oidcbridge"
	"app/internal/platformconfig"
	"app/services"
)

const flowKey = "platform.oidc.flow"
const apiBrowserFlowKey = "platform.api.oidc.flow"
const apiBrowserAccessTokenKey = "platform.api.access_token"

type apiBrowserLoginSession struct {
	Flow     oidcbridge.Flow `json:"flow"`
	ReturnTo string          `json:"return_to"`
}

type loginSession struct {
	Portal string          `json:"portal"`
	Flow   oidcbridge.Flow `json:"flow"`
}

func Login(r *web.Request) *web.Response {
	service := services.From(r)
	portal, client, ok := portalFor(r.Host, service.Platform)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	flow, err := newFlow()
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	r.Session().Put(flowKey, loginSession{Portal: portal, Flow: flow})

	redirect, err := service.OIDC.AuthorizationURL(r, client, flow)
	if err != nil {
		r.Session().Forget(flowKey)
		return web.Abort(http.StatusServiceUnavailable)
	}

	return web.Redirect(redirect).WithHeader("Cache-Control", "no-store")
}

func Callback(r *web.Request) *web.Response {
	service := services.From(r)
	portal, client, ok := portalFor(r.Host, service.Platform)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	flow, exists := r.Session().Pull[loginSession](flowKey)
	if !exists || flow.Portal != portal || flow.Flow.State == "" || subtle.ConstantTimeCompare([]byte(flow.Flow.State), []byte(r.URL.Query().Get("state"))) != 1 {
		return web.Abort(http.StatusBadRequest)
	}
	if r.URL.Query().Get("error") != "" {
		slog.WarnContext(r, "Rauthy denied the portal login", "oidc_error", r.URL.Query().Get("error"))
		return web.Abort(http.StatusUnauthorized)
	}

	claims, err := service.OIDC.Complete(r, client, flow.Flow, r.URL.Query().Get("code"))
	if err != nil {
		return web.Abort(http.StatusUnauthorized)
	}
	user, err := identity.UserFor(r, claims.Issuer, claims.Subject, claims.Name, claims.Email, claims.EmailVerified)
	if err != nil {
		slog.ErrorContext(r, "OIDC callback could not resolve the local user", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}
	roles := strings.Join(claims.Roles, " ")
	if user.RauthyRoles != roles {
		if err := model.Update(r, &user, db.Values{"rauthy_roles": roles}); err != nil {
			// Role persistence is needed for the admin review feature, but must not
			// prevent ordinary OIDC login when a release migration has not run yet.
			slog.ErrorContext(r, "OIDC callback could not update verified Rauthy roles; admin review access remains unavailable until migrations run", "error", err)
		}
	}
	if err := auth.Login(r, &user, false); err != nil {
		slog.ErrorContext(r, "OIDC callback could not start the portal session", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}
	if err := audit.Record(r, &user.ID, "auth.login", "identity", user.ID); err != nil {
		slog.ErrorContext(r, "OIDC callback could not record the login audit event", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}
	r.Session().Put("platform.portal", portal)
	r.Session().Put("platform.oidc.id_token", claims.IDToken)

	return web.Redirect("/").WithHeader("Cache-Control", "no-store")
}

// APIBrowserLogin starts an interactive OIDC flow for direct browser navigation
// to an API endpoint. The API host gets its own encrypted session; portal cookies
// are never shared with the API host.
func APIBrowserLogin(r *web.Request) *web.Response {
	service := services.From(r)
	flow, err := newFlow()
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	returnTo := safeAPIReturnTo(r.URL.Query().Get("return_to"))
	r.Session().Put(apiBrowserFlowKey, apiBrowserLoginSession{Flow: flow, ReturnTo: returnTo})
	client := service.Platform.AccountsOIDC
	client.RedirectURL = service.Platform.APIURL.String() + "/oidc/api/callback"
	redirect, err := service.APIBrowserOIDC.AuthorizationURL(r, oidcbridge.Client{
		ID: client.ID, Secret: client.Secret, RedirectURL: client.RedirectURL,
	}, flow)
	if err != nil {
		r.Session().Forget(apiBrowserFlowKey)
		return web.Abort(http.StatusServiceUnavailable)
	}
	return web.Redirect(redirect).WithHeader("Cache-Control", "no-store")
}

func APIBrowserCallback(r *web.Request) *web.Response {
	service := services.From(r)
	flow, exists := r.Session().Pull[apiBrowserLoginSession](apiBrowserFlowKey)
	if !exists || flow.Flow.State == "" || subtle.ConstantTimeCompare([]byte(flow.Flow.State), []byte(r.URL.Query().Get("state"))) != 1 {
		return web.Abort(http.StatusBadRequest)
	}
	if r.URL.Query().Get("error") != "" {
		slog.WarnContext(r, "Rauthy denied the API browser login", "oidc_error", r.URL.Query().Get("error"))
		return web.Abort(http.StatusUnauthorized)
	}
	client := service.Platform.AccountsOIDC
	client.RedirectURL = service.Platform.APIURL.String() + "/oidc/api/callback"
	claims, err := service.APIBrowserOIDC.Complete(r, oidcbridge.Client{
		ID: client.ID, Secret: client.Secret, RedirectURL: client.RedirectURL,
	}, flow.Flow, r.URL.Query().Get("code"))
	if err != nil {
		slog.ErrorContext(r, "API browser OIDC callback failed", "error", err)
		return web.Abort(http.StatusUnauthorized)
	}
	if claims.AccessToken == "" {
		slog.ErrorContext(r, "API browser OIDC callback returned no access token")
		return web.Abort(http.StatusUnauthorized)
	}
	actor, err := service.Tokens.Verify(r, claims.AccessToken)
	if err != nil {
		slog.ErrorContext(r, "API browser OIDC callback returned an access token without the required API audience, client, or identity scope", "error", err)
		return web.Abort(http.StatusUnauthorized)
	}
	if actor.ClientID != client.ID || !actor.HasScope("dartsbox.identity.read") {
		slog.ErrorContext(r, "API browser OIDC callback access token claims do not match the configured client or required identity scope",
			"token_client_id", actor.ClientID,
			"expected_client_id", client.ID,
			"identity_scope_granted", actor.HasScope("dartsbox.identity.read"),
			"granted_scopes", strings.Join(sortedActorScopes(actor), " "),
		)
		return web.Abort(http.StatusUnauthorized)
	}
	if _, err := identity.UserFor(r, claims.Issuer, claims.Subject, claims.Name, claims.Email, claims.EmailVerified); err != nil {
		slog.ErrorContext(r, "API browser OIDC callback could not resolve the local user", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}
	r.Session().Put(apiBrowserAccessTokenKey, claims.AccessToken)
	return web.Redirect(safeAPIReturnTo(flow.ReturnTo)).WithHeader("Cache-Control", "no-store")
}

func sortedActorScopes(actor authorization.Actor) []string {
	scopes := make([]string, 0, len(actor.Scopes))
	for scope := range actor.Scopes {
		scopes = append(scopes, scope)
	}
	slices.Sort(scopes)
	return scopes
}

func APIBrowserLogout(r *web.Request) *web.Response {
	if r.HasSession() {
		r.Session().Forget(apiBrowserAccessTokenKey)
		r.Session().Forget(apiBrowserFlowKey)
	}
	return web.Redirect("/").WithHeader("Cache-Control", "no-store")
}

func safeAPIReturnTo(raw string) string {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || !strings.HasPrefix(parsed.Path, "/v1/") || strings.HasPrefix(parsed.Path, "//") {
		return "/v1/me"
	}
	return parsed.RequestURI()
}

func LogoutLocal(r *web.Request) *web.Response {
	return logout(r, false)
}

func LogoutGlobal(r *web.Request) *web.Response {
	return logout(r, true)
}

func SignedOut(*web.Request) *web.Response {
	return web.JSON(map[string]string{"status": "signed_out"}).WithHeader("Cache-Control", "no-store")
}

func logout(r *web.Request, global bool) *web.Response {
	service := services.From(r)
	portal, client, ok := portalFor(r.Host, service.Platform)
	if !ok || !r.HasSession() || r.Session().ValueOr("platform.portal", "") != portal {
		return web.Abort(http.StatusNotFound)
	}
	redirect := "/signed-out"
	if global {
		idToken, _ := r.Session().Get("platform.oidc.id_token").(string)
		if idToken != "" {
			var err error
			redirect, err = service.OIDC.EndSessionURL(r, client, idToken)
			if err != nil {
				return web.Abort(http.StatusServiceUnavailable)
			}
		}
	}
	if err := auth.Logout(r); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	return web.Redirect(redirect).WithHeader("Cache-Control", "no-store")
}

func newFlow() (oidcbridge.Flow, error) {
	state, err := randomValue()
	if err != nil {
		return oidcbridge.Flow{}, err
	}
	nonce, err := randomValue()
	if err != nil {
		return oidcbridge.Flow{}, err
	}
	verifier, err := randomValue()
	if err != nil {
		return oidcbridge.Flow{}, err
	}

	return oidcbridge.Flow{State: state, Nonce: nonce, Verifier: verifier}, nil
}

func randomValue() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func portalFor(host string, platform platformconfig.Config) (string, oidcbridge.Client, bool) {
	switch requestHost(host) {
	case strings.ToLower(platform.AccountsURL.Hostname()):
		client := platform.AccountsOIDC
		return "accounts", oidcbridge.Client{ID: client.ID, Secret: client.Secret, RedirectURL: client.RedirectURL, LogoutRedirectURL: client.LogoutRedirectURL}, true
	case strings.ToLower(platform.DevelopersURL.Hostname()):
		client := platform.DevelopersOIDC
		return "developers", oidcbridge.Client{ID: client.ID, Secret: client.Secret, RedirectURL: client.RedirectURL, LogoutRedirectURL: client.LogoutRedirectURL}, true
	default:
		return "", oidcbridge.Client{}, false
	}
}

func requestHost(raw string) string {
	host := strings.ToLower(raw)
	if hostname, _, err := net.SplitHostPort(host); err == nil {
		return hostname
	}
	return strings.TrimSuffix(host, ".")
}

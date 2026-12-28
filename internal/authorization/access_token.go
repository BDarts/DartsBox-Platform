package authorization

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Actor struct {
	Issuer   string
	Subject  string
	ClientID string
	Scopes   map[string]struct{}
}

func (a Actor) HasScope(scope string) bool {
	_, ok := a.Scopes[scope]
	return ok
}

func ClientCanUseScope(ctx context.Context, actor Actor, scope string) (bool, error) {
	application, err := model.Query[models.Application]().WhereEq("rauthy_client_id", actor.ClientID).First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return false, nil
		}
		return false, err
	}
	if application.Status != "active" {
		return false, nil
	}
	request, err := model.Query[models.ApplicationScopeRequest]().WhereEq("application_id", application.ID).WhereEq("scope", scope).First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return false, nil
		}
		return false, err
	}
	return request.Status == "approved", nil
}

type AccessTokenVerifier struct {
	issuer   string
	audience string
	client   *http.Client
	once     sync.Once
	provider *oidc.Provider
	err      error
}

func NewAccessTokenVerifier(issuer, audience string) *AccessTokenVerifier {
	return NewAccessTokenVerifierWithHTTPClient(issuer, audience, &http.Client{Timeout: 8 * time.Second})
}

func NewAccessTokenVerifierWithHTTPClient(issuer, audience string, client *http.Client) *AccessTokenVerifier {
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	return &AccessTokenVerifier{issuer: issuer, audience: audience, client: client}
}

func (v *AccessTokenVerifier) Verify(ctx context.Context, raw string) (Actor, error) {
	if strings.TrimSpace(raw) == "" {
		return Actor{}, fmt.Errorf("missing access token")
	}
	parsed, err := jwt.ParseSigned(raw, []jose.SignatureAlgorithm{jose.EdDSA, jose.RS256, jose.RS384, jose.RS512})
	if err != nil || len(parsed.Headers) != 1 || parsed.Headers[0].Algorithm == "" || parsed.Headers[0].ExtraHeaders[jose.HeaderKey("typ")] != "at+jwt" {
		return Actor{}, fmt.Errorf("token is not a supported JWT access token")
	}
	provider, err := v.discoveredProvider(ctx)
	if err != nil {
		return Actor{}, err
	}
	verified, err := provider.VerifierContext(oidc.ClientContext(ctx, v.client), &oidc.Config{
		ClientID:             v.audience,
		SupportedSigningAlgs: []string{"EdDSA", "RS256", "RS384", "RS512"},
	}).Verify(ctx, raw)
	if err != nil {
		return Actor{}, fmt.Errorf("verify access token: %w", err)
	}
	if verified.Issuer != v.issuer || verified.Subject == "" {
		return Actor{}, fmt.Errorf("access token issuer or subject is invalid")
	}
	var claims struct {
		ClientID string `json:"client_id"`
		Scope    string `json:"scope"`
	}
	if err := verified.Claims(&claims); err != nil {
		return Actor{}, fmt.Errorf("decode access token claims: %w", err)
	}
	if claims.ClientID == "" {
		return Actor{}, fmt.Errorf("access token has no client_id claim")
	}
	scopes := make(map[string]struct{})
	for _, scope := range strings.Fields(claims.Scope) {
		scopes[scope] = struct{}{}
	}
	return Actor{Issuer: verified.Issuer, Subject: verified.Subject, ClientID: claims.ClientID, Scopes: scopes}, nil
}

func (v *AccessTokenVerifier) discoveredProvider(ctx context.Context) (*oidc.Provider, error) {
	v.once.Do(func() {
		v.provider, v.err = oidc.NewProvider(oidc.ClientContext(ctx, v.client), v.issuer)
	})
	return v.provider, v.err
}

package authorization_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"app/internal/authorization"
)

func TestAccessTokenVerifierAcceptsOnlySignedAtJWTWithAudienceAndScopes(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	issuer := "https://auth.example.test/auth/v1/"
	audience := "https://api.example.test"
	keys := jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: publicKey, KeyID: "test-key", Use: "sig", Algorithm: "EdDSA"}}}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/v1/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]string{
				"issuer": issuer, "authorization_endpoint": issuer + "oidc/authorize",
				"token_endpoint": issuer + "oidc/token", "jwks_uri": issuer + "oidc/certs",
			})
		case "/auth/v1/oidc/certs":
			_ = json.NewEncoder(w).Encode(keys)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	issuer = server.URL + "/auth/v1/"

	verifier := authorization.NewAccessTokenVerifierWithHTTPClient(issuer, audience, server.Client())
	valid := accessToken(t, privateKey, issuer, audience, "at+jwt", "dartsbox.identity.read dartsbox.profile.read")
	actor, err := verifier.Verify(context.Background(), valid)
	if err != nil {
		t.Fatal(err)
	}
	if actor.Subject != "user-123" || actor.ClientID != "external-app" || !actor.HasScope("dartsbox.profile.read") {
		t.Fatalf("unexpected verified actor: %+v", actor)
	}

	idToken := accessToken(t, privateKey, issuer, audience, "JWT", "dartsbox.profile.read")
	if _, err := verifier.Verify(context.Background(), idToken); err == nil {
		t.Fatal("ID token type was accepted as an API access token")
	}
	wrongAudience := accessToken(t, privateKey, issuer, "https://other.example.test", "at+jwt", "dartsbox.profile.read")
	if _, err := verifier.Verify(context.Background(), wrongAudience); err == nil {
		t.Fatal("token with another audience was accepted")
	}
}

func accessToken(t *testing.T, key ed25519.PrivateKey, issuer, audience, typ, scope string) string {
	t.Helper()
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.EdDSA, Key: key}, (&jose.SignerOptions{}).WithType(jose.ContentType(typ)).WithHeader(jose.HeaderKey("kid"), "test-key"))
	if err != nil {
		t.Fatal(err)
	}
	claims := struct {
		jwt.Claims
		ClientID string `json:"client_id"`
		Scope    string `json:"scope"`
	}{
		Claims:   jwt.Claims{Issuer: issuer, Subject: "user-123", Audience: jwt.Audience{audience}, Expiry: jwt.NewNumericDate(time.Now().Add(time.Minute)), IssuedAt: jwt.NewNumericDate(time.Now())},
		ClientID: "external-app", Scope: scope,
	}
	token, err := jwt.Signed(signer).
		Claims(claims).
		Serialize()
	if err != nil {
		t.Fatal(err)
	}
	return token
}

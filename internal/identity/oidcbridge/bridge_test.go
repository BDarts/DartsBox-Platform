package oidcbridge

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	jose "github.com/go-jose/go-jose/v4"
)

func TestAuthorizationURLUsesPKCEAndNonce(t *testing.T) {
	issuer := ""
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/v1/.well-known/openid-configuration" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer": issuer, "authorization_endpoint": issuer + "authorize",
			"token_endpoint": issuer + "token", "jwks_uri": issuer + "jwks",
			"response_types_supported": []string{"code"}, "subject_types_supported": []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	}))
	defer server.Close()

	issuer = server.URL + "/auth/v1/"

	bridge := NewWithHTTPClient(issuer, []string{"openid", "profile"}, server.Client())
	flow := Flow{State: "random-state", Nonce: "random-nonce", Verifier: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"}
	redirect, err := bridge.AuthorizationURL(context.Background(), Client{
		ID: "accounts", Secret: "test-secret", RedirectURL: "https://accounts.example.test/oidc/callback",
	}, flow)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := url.Parse(redirect)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	if query.Get("state") != flow.State || query.Get("nonce") != flow.Nonce || query.Get("code_challenge_method") != "S256" {
		t.Fatalf("authorization URL omitted state, nonce or S256: %s", parsed.Redacted())
	}
	if query.Get("code_challenge") == "" || query.Get("redirect_uri") != "https://accounts.example.test/oidc/callback" {
		t.Fatalf("authorization URL omitted challenge or exact redirect URI: %s", parsed.Redacted())
	}
}

func TestCompleteVerifiesIssuerAudienceAndNonce(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	issuer := ""
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/v1/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer": issuer, "authorization_endpoint": issuer + "authorize",
				"token_endpoint": issuer + "token", "jwks_uri": issuer + "jwks",
				"response_types_supported": []string{"code"}, "subject_types_supported": []string{"public"},
				"id_token_signing_alg_values_supported": []string{"RS256"},
			})
		case "/auth/v1/jwks":
			_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &privateKey.PublicKey, KeyID: "test-key", Algorithm: "RS256", Use: "sig"}}})
		case "/auth/v1/token":
			if r.FormValue("code_verifier") != "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-" {
				http.Error(w, "wrong verifier", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "opaque-test-token", "token_type": "Bearer", "expires_in": 300,
				"id_token": signedIDToken(t, privateKey, issuer, "accounts", "random-nonce"),
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	issuer = server.URL + "/auth/v1/"

	bridge := NewWithHTTPClient(issuer, []string{"openid", "profile"}, server.Client())
	client := Client{ID: "accounts", Secret: "test-secret", RedirectURL: "https://accounts.example.test/oidc/callback"}
	flow := Flow{State: "random-state", Nonce: "random-nonce", Verifier: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"}
	claims, err := bridge.Complete(context.Background(), client, flow, "test-code")
	if err != nil {
		t.Fatal(err)
	}
	if claims.Issuer != issuer || claims.Subject != "rauthy-subject" || claims.Email != "player@example.test" || !claims.EmailVerified {
		t.Fatalf("unexpected verified claims: %+v", claims)
	}
	wrongClient := client
	wrongClient.ID = "another-client"
	if _, err := bridge.Complete(context.Background(), wrongClient, flow, "test-code"); err == nil {
		t.Fatal("expected an ID token for another audience to fail")
	}

	flow.Nonce = "different-nonce"
	if _, err := bridge.Complete(context.Background(), client, flow, "test-code"); err == nil {
		t.Fatal("expected nonce mismatch to fail")
	}
}

func signedIDToken(t *testing.T, key *rsa.PrivateKey, issuer, clientID, nonce string) string {
	t.Helper()
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithHeader("kid", "test-key"))
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{
		"iss": issuer, "sub": "rauthy-subject", "aud": clientID,
		"exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix(), "nonce": nonce,
		"name": "Test Player", "email": "player@example.test", "email_verified": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	signed, err := signer.Sign(payload)
	if err != nil {
		t.Fatal(err)
	}
	compact, err := signed.CompactSerialize()
	if err != nil {
		t.Fatal(err)
	}
	return compact
}

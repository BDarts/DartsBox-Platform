package oidcbridge

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type Client struct {
	ID                string
	Secret            string
	RedirectURL       string
	LogoutRedirectURL string
}

type Flow struct {
	State    string `json:"state"`
	Nonce    string `json:"nonce"`
	Verifier string `json:"verifier"`
}

type Claims struct {
	Issuer            string
	Subject           string
	Name              string
	Email             string
	EmailVerified     bool
	Roles             []string
	IDToken           string
	AccessToken       string
	AccessTokenExpiry time.Time
}

type Bridge struct {
	issuer   string
	scopes   []string
	resource string
	client   *http.Client
}

func New(issuer string, scopes []string) *Bridge {
	return NewWithHTTPClient(issuer, scopes, &http.Client{Timeout: 8 * time.Second})
}

func NewWithHTTPClient(issuer string, scopes []string, client *http.Client) *Bridge {
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	return &Bridge{
		issuer: issuer,
		scopes: append([]string(nil), scopes...),
		client: client,
	}
}

func NewWithResource(issuer string, scopes []string, resource string) *Bridge {
	bridge := New(issuer, scopes)
	bridge.resource = resource
	return bridge
}

func (b *Bridge) AuthorizationURL(ctx context.Context, client Client, flow Flow) (string, error) {
	provider, err := b.provider(ctx)
	if err != nil {
		return "", err
	}
	if client.ID == "" || client.Secret == "" || client.RedirectURL == "" || flow.State == "" || flow.Nonce == "" || flow.Verifier == "" {
		return "", fmt.Errorf("OIDC client and flow values are required")
	}

	options := []oauth2.AuthCodeOption{
		oauth2.S256ChallengeOption(flow.Verifier),
		oidc.Nonce(flow.Nonce),
	}
	if b.resource != "" {
		options = append(options, oauth2.SetAuthURLParam("resource", b.resource))
	}
	return b.oauth(client, provider).AuthCodeURL(flow.State, options...), nil
}

func (b *Bridge) Complete(ctx context.Context, client Client, flow Flow, code string) (Claims, error) {
	provider, err := b.provider(ctx)
	if err != nil {
		return Claims{}, err
	}
	if client.ID == "" || client.Secret == "" || client.RedirectURL == "" || flow.Nonce == "" || flow.Verifier == "" || code == "" {
		return Claims{}, fmt.Errorf("OIDC callback is missing required values")
	}

	tokenCtx := oidc.ClientContext(ctx, b.client)
	options := []oauth2.AuthCodeOption{oauth2.VerifierOption(flow.Verifier)}
	if b.resource != "" {
		options = append(options, oauth2.SetAuthURLParam("resource", b.resource))
	}
	token, err := b.oauth(client, provider).Exchange(tokenCtx, code, options...)
	if err != nil {
		return Claims{}, fmt.Errorf("exchange OIDC authorization code: %w", err)
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return Claims{}, fmt.Errorf("OIDC token response has no ID token")
	}

	verifier := provider.VerifierContext(oidc.ClientContext(ctx, b.client), &oidc.Config{ClientID: client.ID})
	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return Claims{}, fmt.Errorf("verify OIDC ID token: %w", err)
	}
	if idToken.Nonce == "" || subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(flow.Nonce)) != 1 {
		return Claims{}, fmt.Errorf("OIDC nonce did not match the login session")
	}
	if idToken.Subject == "" || idToken.Issuer != b.issuer {
		return Claims{}, fmt.Errorf("OIDC ID token has an invalid issuer or subject")
	}

	var userClaims struct {
		Name            string   `json:"name"`
		Email           string   `json:"email"`
		EmailVerified   bool     `json:"email_verified"`
		AuthorizedParty string   `json:"azp"`
		Roles           []string `json:"roles"`
	}
	if err := idToken.Claims(&userClaims); err != nil {
		return Claims{}, fmt.Errorf("decode OIDC ID token claims: %w", err)
	}
	if userClaims.AuthorizedParty != "" && userClaims.AuthorizedParty != client.ID {
		return Claims{}, fmt.Errorf("OIDC authorized party did not match the client")
	}
	if len(idToken.Audience) > 1 && userClaims.AuthorizedParty != client.ID {
		return Claims{}, fmt.Errorf("OIDC token with multiple audiences has no matching authorized party")
	}
	if !userClaims.EmailVerified {
		userClaims.Email = ""
	}

	return Claims{
		Issuer: idToken.Issuer, Subject: idToken.Subject, Name: userClaims.Name,
		Email: userClaims.Email, EmailVerified: userClaims.EmailVerified, IDToken: rawIDToken,
		Roles:       userClaims.Roles,
		AccessToken: token.AccessToken, AccessTokenExpiry: token.Expiry,
	}, nil
}

func (b *Bridge) EndSessionURL(ctx context.Context, client Client, idToken string) (string, error) {
	if client.ID == "" || client.LogoutRedirectURL == "" || idToken == "" {
		return "", fmt.Errorf("OIDC logout needs a client, redirect URL and ID token")
	}
	request, err := http.NewRequestWithContext(oidc.ClientContext(ctx, b.client), http.MethodGet, b.issuer+".well-known/openid-configuration", nil)
	if err != nil {
		return "", fmt.Errorf("create OIDC discovery request: %w", err)
	}
	response, err := b.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("load OIDC logout metadata: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("OIDC discovery returned HTTP %d", response.StatusCode)
	}
	var metadata struct {
		Issuer             string `json:"issuer"`
		EndSessionEndpoint string `json:"end_session_endpoint"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&metadata); err != nil {
		return "", fmt.Errorf("decode OIDC logout metadata: %w", err)
	}
	if metadata.Issuer != b.issuer || metadata.EndSessionEndpoint == "" {
		return "", fmt.Errorf("OIDC logout endpoint is missing or issuer does not match")
	}
	endpoint, err := url.Parse(metadata.EndSessionEndpoint)
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Fragment != "" {
		return "", fmt.Errorf("OIDC logout endpoint is not a valid HTTPS URL")
	}
	query := endpoint.Query()
	query.Set("client_id", client.ID)
	query.Set("id_token_hint", idToken)
	query.Set("post_logout_redirect_uri", client.LogoutRedirectURL)
	endpoint.RawQuery = query.Encode()
	return endpoint.String(), nil
}

func (b *Bridge) provider(ctx context.Context) (*oidc.Provider, error) {
	if !strings.HasPrefix(b.issuer, "https://") {
		return nil, fmt.Errorf("OIDC issuer must use HTTPS")
	}
	discoveryCtx, cancel := context.WithTimeout(oidc.ClientContext(ctx, b.client), 8*time.Second)
	defer cancel()
	provider, err := oidc.NewProvider(discoveryCtx, b.issuer)
	if err != nil {
		return nil, fmt.Errorf("load OIDC discovery metadata: %w", err)
	}
	return provider, nil
}

func (b *Bridge) oauth(client Client, provider *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID: client.ID, ClientSecret: client.Secret, RedirectURL: client.RedirectURL,
		Endpoint: provider.Endpoint(), Scopes: b.scopes,
	}
}

func ParseScopes(raw string) ([]string, error) {
	scopes := strings.Fields(raw)
	for _, scope := range scopes {
		if strings.ContainsAny(scope, "\r\n\t") {
			return nil, fmt.Errorf("OIDC scopes contain invalid whitespace")
		}
	}
	for _, scope := range scopes {
		if scope == "openid" {
			return scopes, nil
		}
	}
	return nil, fmt.Errorf("OIDC login scopes must include openid")
}

package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheAPIRedirectsUnversionedEndpointsToTheCurrentVersion(t *testing.T) {
	client := tests.New(t)

	response := client.WithoutRedirects().Get("http://api.dartsbox.test/me?include=docs").AssertTemporaryRedirect()
	if got, want := response.Header.Get("Location"), "/v1/me?include=docs"; got != want {
		t.Fatalf("unexpected API alias redirect: got %q, want %q", got, want)
	}
}

func TestUnknownAPIEndpointsReturnJSONProblemDetails(t *testing.T) {
	client := tests.New(t)

	response := client.GetJSON("http://api.dartsbox.test/v1/unknown").AssertStatus(404).AssertJSON(map[string]any{
		"type":   "about:blank",
		"title":  "Not Found",
		"status": float64(404),
	})
	if got := response.Header.Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("unexpected API error content type: got %q", got)
	}

	client.GetJSON("http://api.dartsbox.test/unknown").AssertStatus(404).AssertJSON(map[string]any{
		"type":   "about:blank",
		"title":  "Not Found",
		"status": float64(404),
	})
}

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("http://api.dartsbox.test/v1/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}

func TestTheAPIAddsItsDocumentationLinkOnlyWhenRequested(t *testing.T) {
	client := tests.New(t)

	withoutDocs := client.GetJSON("http://api.dartsbox.test/v1/version").AssertOK()
	if got := withoutDocs.Header.Get("Link"); got != "" {
		t.Fatalf("expected no documentation link by default, got %q", got)
	}

	withDocs := client.GetJSON("http://api.dartsbox.test/v1/version?include=docs").AssertOK()
	if got, want := withDocs.Header.Get("Link"), `<http://docs.dartsbox.test/api>; rel="help"`; got != want {
		t.Fatalf("unexpected documentation link: got %q, want %q", got, want)
	}
}

func TestTheAPIRejectsItsRouteOnAnotherProductHost(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("http://accounts.dartsbox.test/v1/version").AssertNotFound()
}

package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheAPIHostHasItsOwnRoot(t *testing.T) {
	client := tests.New(t)

	response := client.GetJSON("http://api.dartsbox.test/").AssertOK().AssertJSON(map[string]string{
		"service":           "DartsBox API",
		"status":            "not_ready",
		"documentation_url": "http://docs.dartsbox.test/docs/api",
	})
	if got := response.Header.Get("Link"); got != "" {
		t.Fatalf("expected no documentation link by default, got %q", got)
	}

	response = client.GetJSON("http://api.dartsbox.test/?include=docs").AssertOK().AssertJSON(map[string]string{
		"service":           "DartsBox API",
		"status":            "not_ready",
		"documentation_url": "http://docs.dartsbox.test/docs/api",
	})
	if got, want := response.Header.Get("Link"), `<http://docs.dartsbox.test/docs/api>; rel="help"`; got != want {
		t.Fatalf("unexpected documentation link: got %q, want %q", got, want)
	}
}

func TestAccountsGuestsAreSentToTheOIDCLoginRouteOnTheirHost(t *testing.T) {
	client := tests.New(t)

	client.Get("http://accounts.dartsbox.test/").AssertRedirect("http://accounts.dartsbox.test/oidc/login")
}

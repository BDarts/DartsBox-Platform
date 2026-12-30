package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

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
	if got, want := withDocs.Header.Get("Link"), `<http://docs.dartsbox.test/docs/api>; rel="help"`; got != want {
		t.Fatalf("unexpected documentation link: got %q, want %q", got, want)
	}
}

func TestTheAPIRejectsItsRouteOnAnotherProductHost(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("http://accounts.dartsbox.test/v1/version").AssertNotFound()
}

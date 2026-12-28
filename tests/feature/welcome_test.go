package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheAPIHostHasItsOwnRoot(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("http://api.dartsbox.test/").AssertOK().AssertJSON(map[string]string{"service": "DartsBox API", "status": "not_ready"})
}

func TestAccountsGuestsAreSentToTheOIDCLoginRouteOnTheirHost(t *testing.T) {
	client := tests.New(t)

	client.Get("http://accounts.dartsbox.test/").AssertRedirect("http://accounts.dartsbox.test/oidc/login")
}

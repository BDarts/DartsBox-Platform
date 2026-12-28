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

func TestTheAPIRejectsItsRouteOnAnotherProductHost(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("http://accounts.dartsbox.test/v1/version").AssertNotFound()
}

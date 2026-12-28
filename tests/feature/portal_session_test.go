package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPortalRejectsAnAuthenticatedSessionFromTheOtherPortal(t *testing.T) {
	client := tests.New(t)
	user := models.User{Name: "Portal Test", Email: "portal-test@example.test"}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).WithSession(map[string]any{"platform.portal": "developers"}).
		Get("http://accounts.dartsbox.test/").AssertNotFound()
}

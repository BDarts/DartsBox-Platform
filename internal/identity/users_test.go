package identity_test

import (
	"testing"

	"app/internal/identity"
	"app/tests"
)

func TestUsersAreMappedOnlyByIssuerAndSubject(t *testing.T) {
	client := tests.New(t)

	first, err := identity.UserFor(client.Context(), "https://issuer.example.test/", "subject-one", "First Player", "same@example.test", true)
	if err != nil {
		t.Fatal(err)
	}
	repeat, err := identity.UserFor(client.Context(), "https://issuer.example.test/", "subject-one", "Changed Name", "same@example.test", true)
	if err != nil {
		t.Fatal(err)
	}
	second, err := identity.UserFor(client.Context(), "https://issuer.example.test/", "subject-two", "Second Player", "same@example.test", true)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != repeat.ID {
		t.Fatalf("same issuer and subject mapped to users %d and %d", first.ID, repeat.ID)
	}
	if first.ID == second.ID {
		t.Fatal("different subjects with the same email were linked automatically")
	}
}

package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/framebuffers/alexandria/tests"
)

func setupForm() map[string]any {
	return map[string]any{
		"name": "Owner", "email": setupEmail, "bcnKey": "key-one",
		"password": wrapPassword, "passwordConfirmation": wrapPassword,
	}
}

func assertNothingCreated(client *laraveltest.Client) {
	for _, table := range []string{"users", "key_wraps", "credentials", "audit_events"} {
		client.AssertDatabaseCount(table, 0)
	}
}

func TestFirstRunCreatesTheOwnerAndLogsIn(t *testing.T) {
	client := tests.New(t)
	client.Get("/login").AssertRedirect("/setup")
	client.Get("/setup").AssertOK().AssertInertia("Setup")

	client.PostJSON("/setup", setupForm()).AssertRedirect("/login")

	client.Get("/keys").AssertOK().AssertInertia("Keys").AssertDontSee("key-one")
	user, err := usersByEmail(client, setupEmail)
	if err != nil {
		t.Fatal(err)
	}
	login(client, setupEmail, wrapPassword).AssertRedirect("/login")
	client.AssertDatabaseCount("credentials", 1)
	client.AssertDatabaseHas("key_wraps", map[string]any{"user_ref": user.Ref})
}

func TestSetupIsClosedOnceAnAccountExists(t *testing.T) {
	client, _ := newLoginClient(t)

	client.Get("/setup").AssertRedirect("/login")
	form := setupForm()
	form["email"] = "intruder@example.com"
	client.PostJSON("/setup", form).AssertNotFound()
	client.AssertDatabaseCount("users", 1)
}

func TestAFailedSetupCreatesNothingAndKeepsNoSecret(t *testing.T) {
	client := tests.New(t)
	form := setupForm()

	form["passwordConfirmation"] = "something else entirely"
	client.PostJSON("/setup", form).AssertInvalid("passwordConfirmation").
		AssertSessionMissingInput("password").
		AssertSessionMissingInput("passwordConfirmation").
		AssertSessionMissingInput("bcnKey")

	form["password"], form["passwordConfirmation"] = "short", "short"
	client.PostJSON("/setup", form).AssertInvalid("password")
	assertNothingCreated(client)
}

package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
)

func TestTheUsagePageShowsOnlyYourOwnCalls(t *testing.T) {
	client, dataKey := newLoginClient(t, devBuild)
	fake := httpclienttest.New(client)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))
	user, err := usersByEmail(client, loginEmail)
	if err != nil {
		t.Fatal(err)
	}
	token, err := keyring.IssueToken(client.Context(), dataKey,
		keyring.NewTokenRequest{UserRef: user.Ref, Name: "laptop", Scopes: models.Scopes})
	if err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).GetJSON(guardedURL).AssertOK()

	// Someone else's request, which must not show up.
	_, other, _ := issueFor(t, client, nil, models.Scopes...)
	client.WithToken(other).GetJSON(guardedURL).AssertOK()
	client.WithToken(other).GetJSON(guardedURL).AssertOK()

	login(client, loginEmail, wrapPassword)
	client.Get("/usage").
		AssertInertia("Usage").
		AssertProp("days.0.calls", 1).
		AssertProp("requests.0.token", "laptop").
		AssertPropMissing("requests.1").
		AssertDontSee("prueba")
}

func TestTheUsagePageExistsOnlyInDevelopment(t *testing.T) {
	client, _ := newLoginClient(t, production)
	login(client, loginEmail, wrapPassword)

	client.Get("/usage").AssertNotFound()
}

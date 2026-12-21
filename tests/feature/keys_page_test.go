package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
)

func loggedIn(t *testing.T) (*laraveltest.Client, []byte) {
	t.Helper()
	client, dataKey := newLoginClient(t)
	login(client, loginEmail, wrapPassword).AssertRedirect("/login")
	return client, dataKey
}

func TestTheKeysPageNeedsALogin(t *testing.T) {
	client, _ := newLoginClient(t)

	client.Get("/keys").AssertRedirect("/login")
}

func TestReplacingTheKeyNeedsConfirmation(t *testing.T) {
	client, dataKey := loggedIn(t)
	user, err := usersByEmail(client, loginEmail)
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/keys").AssertOK().AssertInertia("Keys").AssertDontSee("key-one")

	client.Post("/keys", url.Values{"bcnKey": {"key-two"}}).AssertInvalid("replace")
	if got := openKey(t, client, user.Ref, dataKey); got != "key-one" {
		t.Fatalf("got %q", got)
	}

	client.Post("/keys", url.Values{"bcnKey": {" key-two "}, "replace": {"true"}}).AssertRedirect("/keys")
	if got := openKey(t, client, user.Ref, dataKey); got != "key-two" {
		t.Errorf("got %q", got)
	}
	client.Get("/keys").AssertDontSee("key-two")
}

func TestAFailedFormDoesNotKeepTheKeyInTheSession(t *testing.T) {
	client, _ := loggedIn(t)

	// note shows that input is kept at all, so the key's absence means something.
	client.Post("/keys", url.Values{"bcnKey": {"key-two"}, "note": {"kept"}}).
		AssertSessionHasInput("note", "kept").
		AssertSessionMissingInput("bcnKey")
}

func TestTheDateAndCountAreOnlyShownInDevelopment(t *testing.T) {
	for env, shown := range map[string]bool{"local": true, "production": false} {
		t.Run(env, func(t *testing.T) {
			client, _ := newLoginClient(t, appEnv(env))
			login(client, loginEmail, wrapPassword)

			page := client.Get("/keys").AssertInertia("Keys").AssertProp("stored.nearLimit", false)
			for _, field := range []string{"since", "recentCalls"} {
				if shown {
					page.AssertSee(field)
				} else {
					page.AssertDontSee(field)
				}
			}
		})
	}
}

// appEnv runs a test as that build. Production only answers requests for APP_URL's host.
func appEnv(env string) laraveltest.Option {
	return laraveltest.Env(map[string]string{"APP_ENV": env, "APP_URL": "http://example.com"})
}

var devBuild, production = appEnv("local"), appEnv("production")

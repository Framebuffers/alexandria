package feature_test

import (
	"encoding/hex"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"github.com/framebuffers/alexandria/cmd/alexandria/bootstrap"
	"github.com/framebuffers/alexandria/handlers/sessions"
	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/tests"
)

const loginEmail = "owner@example.com"

// newLoginClient adds a route that shows what a logged-in request can open.
func newLoginClient(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, []byte) {
	t.Helper()
	app := bootstrap.Options()
	routes := app.Routes.Web
	app.Routes.Web = func(route *routing.Router, cfg *config.Config) {
		route.Middleware(auth.Authenticate{}).Get("/_datakey", func(r *web.Request) *web.Response {
			key, err := sessions.DataKey(r)
			if err != nil {
				return web.Abort(403)
			}
			return web.Text(hex.EncodeToString(key))
		})
		routes(route, cfg)
	}

	client := tests.NewApp(t, app, with...)
	setupNewUser(client, "key-one").AssertSuccessful()
	user, err := usersByEmail(client, setupEmail)
	if err != nil {
		t.Fatal(err)
	}
	dataKey, err := keyring.Unlock(client.Context(), user.Ref, wrapPassword)
	if err != nil {
		t.Fatal(err)
	}
	return client, dataKey
}

func login(client *laraveltest.Client, email, password string) *webtest.Response {
	return client.PostJSON("/login", map[string]string{"email": email, "password": password})
}

func TestLoggingInKeepsTheDataKeyForLaterRequests(t *testing.T) {
	client, dataKey := newLoginClient(t)

	login(client, "Owner@Example.com", wrapPassword).AssertRedirect("/login").AssertCookiePresent("vault_key")

	client.GetJSON("/_datakey").AssertOK().AssertSee(hex.EncodeToString(dataKey))
}

func TestTheSessionAloneDoesNotOpenTheDataKey(t *testing.T) {
	client, _ := newLoginClient(t)
	login(client, loginEmail, wrapPassword).AssertRedirect("/login")

	client.WithCookie("vault_key", "c29tZXRoaW5nIGVsc2U=").GetJSON("/_datakey").AssertStatus(403)
}

func TestLoggingOutForgetsIt(t *testing.T) {
	client, _ := newLoginClient(t)
	login(client, loginEmail, wrapPassword)

	client.PostJSON("/logout", nil).AssertRedirect("/login").AssertCookieExpired("vault_key")

	client.GetJSON("/_datakey").AssertStatus(401)
	got, err := model.Query[models.AuditEvent]().Where("subject", "=", "browser").Count(client.Context())
	if err != nil || got != 2 {
		t.Errorf("got %d session events, %v", got, err)
	}
}

func TestAWrongPasswordAndAnUnknownEmailLookTheSame(t *testing.T) {
	client, _ := newLoginClient(t)

	for _, email := range []string{loginEmail, "nobody@example.com"} {
		login(client, email, "a wrong guess").AssertStatus(422).
			AssertSee("These credentials do not match our records.")
	}

	client.GetJSON("/_datakey").AssertStatus(401)
}

func TestRepeatedFailuresStartACooldown(t *testing.T) {
	client, _ := newLoginClient(t)
	for range 4 {
		login(client, loginEmail, "a wrong guess").AssertDontSee("retryAfter")
	}
	login(client, loginEmail, "a wrong guess").AssertSee("retryAfter")

	login(client, loginEmail, wrapPassword).AssertSee("Too many attempts")
	client.GetJSON("/_datakey").AssertStatus(401)

	client.Travel(13 * time.Second)
	login(client, loginEmail, wrapPassword).AssertRedirect("/login")
}

func TestTheLoginPageShowsWhoIsLoggedIn(t *testing.T) {
	client, _ := newLoginClient(t)

	client.Get("/login").AssertOK().AssertInertia("Login").AssertProp("account", nil)

	login(client, loginEmail, wrapPassword)

	client.Get("/login").AssertInertia("Login").AssertProp("account.email", loginEmail)
}

func TestAnEmailNeedsATopLevelDomain(t *testing.T) {
	client, _ := newLoginClient(t)

	for _, email := range []string{"owner@localhost", "owner@example.", "owner@example.c"} {
		login(client, email, wrapPassword).AssertStatus(422).AssertDontSee("do not match")
	}

	client.Command("vault:setup", laraveltest.Answer("Email", "owner@localhost")).AssertFailed()
}

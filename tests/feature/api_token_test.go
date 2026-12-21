package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/framebuffers/alexandria/database/factories"
	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
)

const guardedURL = "/api/v1/bcn/laws?query=prueba"

// issueFor gives a new user a vault and a token, without a BCN key.
func issueFor(t *testing.T, client *laraveltest.Client, expiresAt *time.Time, scopes ...models.Scope) (int64, string, []byte) {
	t.Helper()
	user := client.Create(factories.User)
	dataKey, err := keyring.Create(client.Context(), user.Ref, wrapPassword)
	if err != nil {
		t.Fatal(err)
	}
	token, err := keyring.IssueToken(client.Context(), dataKey,
		keyring.NewTokenRequest{UserRef: user.Ref, Name: "agent", Scopes: scopes, ExpiresAt: expiresAt})
	if err != nil {
		t.Fatal(err)
	}
	row, err := keyring.ActiveToken(client.Context(), user.Ref, "agent")
	if err != nil {
		t.Fatal(err)
	}
	storeKey(t, client, user.Ref, dataKey, "user-key")
	return row.ID, token, dataKey
}

func TestAGuardedRouteCallsBCNWithTheOwnersKey(t *testing.T) {
	client, fake := newAnonymousBCNClient(t)
	id, token, _ := issueFor(t, client, nil, models.ScopeLawsRead)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))

	client.WithToken(token).GetJSON(guardedURL).AssertOK()

	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("secret") == "user-key" })
	client.AssertDatabaseMissing("access_tokens", db.Values{"id": id, "last_used_at": nil})
}

func TestAGuardedRouteRefusesATokenThatIsNotUsable(t *testing.T) {
	client, fake := newAnonymousBCNClient(t)
	past := time.Now().Add(-time.Minute)
	_, expired, _ := issueFor(t, client, &past, models.ScopeLawsRead)
	id, revoked, _ := issueFor(t, client, nil, models.ScopeLawsRead)
	if _, err := db.Table("access_tokens").Where("id", "=", id).Update(client.Context(), db.Values{"revoked_at": time.Now()}); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(guardedURL).AssertStatus(401)
	for _, token := range []string{"alx_unknown", expired, revoked} {
		client.WithToken(token).GetJSON(guardedURL).AssertStatus(401)
	}

	fake.AssertNothingSent()
}

func TestAnAccountWithoutABCNKeyIsForbidden(t *testing.T) {
	client, fake := newAnonymousBCNClient(t)
	_, token, _ := issueFor(t, client, nil, models.ScopeLawsRead)
	if _, err := db.Table("credentials").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).GetJSON(guardedURL).AssertStatus(403)

	fake.AssertNothingSent()
}

func TestEveryBCNRouteNeedsAToken(t *testing.T) {
	client, fake := newAnonymousBCNClient(t)

	for _, path := range []string{
		"laws?query=ley", "laws/1", "laws/1/export/pdf", "laws/1/export/html", "laws/1/export/json", "laws/1/export/xml",
		"laws/list/all", "laws/list/byDateRange", "laws/list/latest", "laws/list/summaries", "laws/list/categories",
		"laws/1/tree", "laws/1/versions", "laws/1/relationships", "laws/1/articles/1", "laws/1/summary",
		"categories/1/groups", "groups/1/norms", "bills/14845-11/origin", "bills/14845-11/alterations",
		"committees/1/norms", "dof/1",
	} {
		client.GetJSON("/api/v1/bcn/" + path).AssertStatus(401)
	}

	fake.AssertNothingSent()
}

func TestATokenOnlyDoesWhatItsScopesAllow(t *testing.T) {
	client, fake := newAnonymousBCNClient(t)
	_, reader, _ := issueFor(t, client, nil, models.ScopeLawsRead)
	_, other, _ := issueFor(t, client, nil, models.ScopeUsageRead)

	client.WithToken(reader).GetJSON("/api/v1/bcn/laws/1/export/pdf").AssertStatus(403)
	client.WithToken(other).GetJSON(guardedURL).AssertStatus(403)

	fake.AssertNothingSent()
}

func TestAKeyThatBCNRejectsIsForbidden(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(401))

	client.GetJSON(guardedURL).AssertStatus(403).AssertSee("BCN rejected your stored key")
}

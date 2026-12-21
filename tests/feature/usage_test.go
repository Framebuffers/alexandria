package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
)

// useUp records n calls made today with the only stored key.
func useUp(t *testing.T, client *laraveltest.Client, n int) {
	t.Helper()
	var id int64
	id, err := db.Table("credentials").Max[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	for range n {
		if err := keyring.RecordCall(client.Context(), id, "earlier"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEveryCallToBCNIsCounted(t *testing.T) {
	client, fake := newBCNClient(t, devBuild)
	// An unknown category takes two calls to tell apart from an empty one.
	fake.Respond("bcn.cl/*", httpclienttest.Text("<Categorias/>"))

	client.GetJSON("/api/v1/bcn/categories/1/groups").AssertNotFound().AssertHeader("X-Bcn-Calls-24h", "2")

	client.AssertDatabaseCount("credential_usage", 2)
	client.Command("usage:list").AssertSuccessful().AssertOutputContains("bcn:")
}

func TestAFailedCallIsCounted(t *testing.T) {
	client, fake := newBCNClient(t, devBuild)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.GetJSON(guardedURL).AssertStatus(503).AssertHeader("X-Bcn-Calls-24h", "1")
}

func TestHeavyUsageWarnsAndNeverRefuses(t *testing.T) {
	client, fake := newBCNClient(t, devBuild)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))
	useUp(t, client, keyring.UsageWarningFrom-2)

	client.GetJSON(guardedURL).AssertOK().AssertHeaderMissing("X-Bcn-Usage-Warning")
	client.GetJSON(guardedURL).AssertOK().
		AssertHeader("X-Bcn-Usage-Warning", "400 BCN calls in the last 24 hours with this key. It may be close to its limit.")

	useUp(t, client, 200)
	client.GetJSON(guardedURL).AssertOK()
	fake.AssertSentCount(3)
}

func TestEachAccountCountsItsOwnCalls(t *testing.T) {
	client, fake := newBCNClient(t, devBuild)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))
	client.GetJSON(guardedURL).AssertHeader("X-Bcn-Calls-24h", "1")

	_, other, _ := issueFor(t, client, nil, models.ScopeLawsRead)

	client.WithToken(other).GetJSON(guardedURL).AssertHeader("X-Bcn-Calls-24h", "1")
}

func TestTheCountHeaderIsOnlySentInDevelopment(t *testing.T) {
	client, fake := newBCNClient(t, production)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))
	useUp(t, client, keyring.UsageWarningFrom)

	client.GetJSON(guardedURL).AssertOK().
		AssertHeaderMissing("X-Bcn-Calls-24h").
		AssertHeader("X-Bcn-Usage-Warning", "401 BCN calls in the last 24 hours with this key. It may be close to its limit.")
}

func TestCallsCountForTwentyFourHours(t *testing.T) {
	client, fake := newBCNClient(t, devBuild)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))
	age := func(by time.Duration) {
		if _, err := db.Table("credential_usage").Update(client.Context(), db.Values{"created_at": time.Now().Add(-by)}); err != nil {
			t.Fatal(err)
		}
	}

	client.GetJSON(guardedURL).AssertHeader("X-Bcn-Calls-24h", "1")
	age(23 * time.Hour)
	client.GetJSON(guardedURL).AssertHeader("X-Bcn-Calls-24h", "2")
	age(25 * time.Hour)
	client.GetJSON(guardedURL).AssertHeader("X-Bcn-Calls-24h", "1")
}

func TestAnswersFromBCNSayWhereAndWhenTheyCameFrom(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))

	res := client.GetJSON(guardedURL).AssertOK().
		AssertHeader("X-Bcn-Source", "Ley Chile - Biblioteca del Congreso Nacional")
	if at, err := time.Parse(time.RFC3339, res.Header.Get("X-Bcn-Retrieved-At")); err != nil || time.Since(at) > time.Minute {
		t.Error("retrieval time:", at, err)
	}
	client.GetJSON("/api/v1/bcn/laws").AssertHeaderMissing("X-Bcn-Source")
}

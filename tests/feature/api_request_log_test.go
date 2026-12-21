package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/models"
)

func loggedRequests(t *testing.T, client *laraveltest.Client) []models.APIRequest {
	t.Helper()
	requests, err := model.Query[models.APIRequest]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return requests
}

func TestEveryRequestWithATokenIsRecorded(t *testing.T) {
	client, fake := newAnonymousBCNClient(t)
	id, token, _ := issueFor(t, client, nil, models.ScopeLawsRead)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))
	// A caller's own request ID must not stop a second record.
	reader := client.WithToken(token).WithHeader("X-Request-ID", "same-every-time")

	reader.GetJSON(guardedURL).AssertOK()
	reader.GetJSON(guardedURL).AssertOK()
	reader.GetJSON("/api/v1/bcn/laws/1000001/export/pdf").AssertStatus(403)

	got := loggedRequests(t, client)
	if len(got) != 3 {
		t.Fatalf("got %d records", len(got))
	}
	for i, want := range []struct {
		route  string
		status int
		norm   int64
	}{
		{"/api/v1/bcn/laws", 200, 0},
		{"/api/v1/bcn/laws", 200, 0},
		{"/api/v1/bcn/laws/{id}/export/pdf", 403, 1000001},
	} {
		norm := int64(0)
		if got[i].NormID != nil {
			norm = *got[i].NormID
		}
		if got[i].Route != want.route || got[i].Status != want.status || norm != want.norm || got[i].TokenID != id {
			t.Errorf("record %d: got %+v, norm %d", i, got[i], norm)
		}
	}

	client.Command("audit:requests").AssertSuccessful().AssertOutputContains("403")
}

func TestARequestWithoutAUsableTokenIsNotRecorded(t *testing.T) {
	client, _ := newAnonymousBCNClient(t)

	client.WithToken("alx_unknown").GetJSON(guardedURL).AssertStatus(401)

	if got := loggedRequests(t, client); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

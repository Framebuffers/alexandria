package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/httpclienttest"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/services"
)

func TestWithKeyUsesThatKeyAndLeavesTheSharedClientWithoutOne(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))
	shared := services.From(client.Context()).BCN

	if _, err := shared.WithKey("some-key").Search(client.Context(), "prueba", 0); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("secret") == "some-key" })

	if _, err := shared.Search(client.Context(), "prueba", 0); !errors.Is(err, bcn.ErrNoKey) {
		t.Errorf("got %v", err)
	}
	fake.AssertSentCount(1)
}

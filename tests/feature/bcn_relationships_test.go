package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the relationships service.
const bcnRelationshipsXML = `<Vinculaciones idNorma="1000003">` +
	`<modifica_a><Norma idNorma="1000030" idParte="2000012"/><Norma idNorma="1000015" idParte=""/><Norma idNorma="1000030" idParte="2000013"/></modifica_a>` +
	`<modificada_por><Norma idNorma="1000016" idParte="2000014"/><Norma idNorma="1000012" idParte="2000015"/></modificada_por>` +
	`<refundida_por/><refunde_a/><reglamenta_a/>` +
	`<reglamentada_por><Norma idNorma="1000017" idParte=""/></reglamentada_por>` +
	`<concuerda_con><Norma idNorma="1000018" idParte=""/></concuerda_con>` +
	`<rectificada_por/><rectifica_a/></Vinculaciones>`

const bcnNoRelationshipsXML = `<Vinculaciones idNorma="1000003"><modifica_a/><modificada_por/><refundida_por/><refunde_a/><reglamenta_a/>` +
	`<reglamentada_por/><concuerda_con/><rectificada_por/><rectifica_a/></Vinculaciones>`

func TestRelationshipsReturnsTheNineListsInBCNsOrder(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnRelationshipsXML))

	client.GetJSON("/api/v1/bcn/laws/1000003/relationships").
		AssertOK().
		AssertJSONPath("data.normId", 1000003).
		AssertJSONCount("data.modifies", 3).
		AssertJSONPath("data.modifies.0.normId", 1000030).
		AssertJSONPath("data.modifies.0.partId", 2000012).
		AssertJSONMissingPath("data.modifies.1.partId").
		AssertJSONPath("data.modifies.2.normId", 1000030).
		AssertJSONPath("data.modifies.2.partId", 2000013).
		AssertJSONCount("data.modifiedBy", 2).
		AssertJSONPath("data.modifiedBy.1.normId", 1000012).
		AssertJSONCount("data.consolidatedBy", 0).
		AssertJSONCount("data.consolidates", 0).
		AssertJSONCount("data.regulates", 0).
		AssertJSONCount("data.regulatedBy", 1).
		AssertJSONPath("data.regulatedBy.0.normId", 1000017).
		AssertJSONCount("data.concordsWith", 1).
		AssertJSONCount("data.rectifiedBy", 0).
		AssertJSONCount("data.rectifies", 0)

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("idNorma") == "1000003" })
}

// A norm with no links and a norm BCN does not know look the same, so the client asks the versions service.
func TestRelationshipsReturnsNoContentForANormThatExistsAndHasNoLinks(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(bcnNoRelationshipsXML),
		httpclienttest.Text(bcnVersionsXML),
	))

	client.Get("/api/v1/bcn/laws/1000003/relationships").AssertNoContent()

	fake.AssertSentCount(2)
}

// An unknown norm: the ID echoed and nine empty lists.
func TestRelationshipsReturnsNotFoundForANormBCNDoesNotKnow(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(`<Vinculaciones idNorma="999999999"><modifica_a/><modificada_por/><refundida_por/><refunde_a/><reglamenta_a/><reglamentada_por/><concuerda_con/><rectificada_por/><rectifica_a/></Vinculaciones>`),
		httpclienttest.Text("Error").WithStatus(500),
	))

	client.Get("/api/v1/bcn/laws/999999999/relationships").AssertNotFound()
}

func TestRelationshipsReturnsUnavailableWhenTheNormCheckFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(bcnNoRelationshipsXML),
		httpclienttest.Status(500),
	))

	client.Get("/api/v1/bcn/laws/1000003/relationships").AssertStatus(503)
}

func TestRelationshipsRejectsAnInvalidIDWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/0/relationships").AssertNotFound()
	client.Get("/api/v1/bcn/laws/abc/relationships").AssertNotFound()

	fake.AssertNothingSent()
}

func TestRelationshipsReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/1000003/relationships").AssertStatus(503)
}

func TestRelationshipsReturnsUnavailableForABodyThatIsNotXML(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/laws/1000003/relationships").AssertStatus(503)
}

package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the bill origin service.
const bcnBillOriginXML = `<UrlsNorma xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" id_norma="1000007" norma="Ley 99004" fecha_publicacion="2025-05-24" nro_boletin="10001-11">` +
	`<status>ok</status>` +
	`<VersionOriginal><![CDATA[https://www.bcn.cl/leychile/navegar?idNorma=1000007&tipoVersion=0]]></VersionOriginal>` +
	`<VersionActualizada><![CDATA[https://www.bcn.cl/leychile/navegar?idNorma=1000007]]></VersionActualizada>` +
	`<mensaje><![CDATA[ok]]></mensaje></UrlsNorma>`

func TestBillOriginReturnsTheNormTheBillBecame(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnBillOriginXML))

	client.GetJSON("/api/v1/bcn/bills/10001-11/origin").
		AssertOK().
		AssertJSONPath("data.normId", 1000007).
		AssertJSONPath("data.name", "Ley 99004").
		AssertJSONPath("data.bill", "10001-11").
		AssertJSONPath("data.publishedOn", "2025-05-24").
		AssertJSONPath("data.originalUrl", "https://www.bcn.cl/leychile/navegar?idNorma=1000007&tipoVersion=0").
		AssertJSONPath("data.currentUrl", "https://www.bcn.cl/leychile/navegar?idNorma=1000007")

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("boletin") == "10001-11" })
}

// A bill with no norm: status ok, every field blank.
func TestBillOriginReturnsNotFoundWhenBCNHasNoNorm(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<UrlsNorma id_norma="" norma="" fecha_publicacion="" nro_boletin="10002-02"><status>ok</status>`+
		`<VersionOriginal/><VersionActualizada/><mensaje><![CDATA[not integrated]]></mensaje></UrlsNorma>`))

	client.Get("/api/v1/bcn/bills/10002-02/origin").AssertNotFound()
}

func TestBillRoutesRejectANumberThatIsNotABillWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	for _, n := range []string{"524", "abc", "10001-", "-11", "10001-11-2", "10.005-06", "12345678-11"} {
		client.Get("/api/v1/bcn/bills/" + n + "/origin").AssertNotFound()
		client.Get("/api/v1/bcn/bills/" + n + "/alterations").AssertNotFound()
	}
	fake.AssertNothingSent()
}

func TestBillOriginReturnsUnavailableForAStatusThatIsNotOK(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<UrlsNorma id_norma="1" nro_boletin="10001-11"><status>error</status></UrlsNorma>`))

	client.Get("/api/v1/bcn/bills/10001-11/origin").AssertStatus(503)
}

func TestBillOriginReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/bills/10001-11/origin").AssertStatus(503)
}

func TestBillOriginReturnsUnavailableForABodyThatIsNotXML(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/bills/10001-11/origin").AssertStatus(503)
}

// Invented data in the shape of the bill alterations service.
const bcnBillAlterationsJSON = `{"normas": [{"title": "FIJA EL TEXTO DE LA NORMA DE PRUEBA", ` +
	`"url": "https://www.bcn.cl/leychile/navegar?idNorma=1000005", "fechaPromulgacion": "2005-09-17T00:00:00Z", "id_norma": 1000005, ` +
	`"identificacion": "Decreto 999", "organismo": ["MINISTERIO DE PRUEBA"], "fechaPublicacion": "2005-09-22T00:00:00Z"}], "total": 1}`

func TestBillAlterationsReturnsTheNormsTheBillWouldAmend(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnBillAlterationsJSON))

	client.GetJSON("/api/v1/bcn/bills/10003-07/alterations").
		AssertOK().
		AssertHeaderMissing("X-Bcn-Notice").
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.normId", 1000005).
		AssertJSONPath("data.0.name", "Decreto 999").
		AssertJSONPath("data.0.promulgatedOn", "2005-09-17").
		AssertJSONPath("data.0.publishedOn", "2005-09-22").
		AssertJSONPath("data.0.agencies.0", "MINISTERIO DE PRUEBA").
		AssertJSONPath("meta.total", 1).
		AssertJSONMissingPath("meta.notice")

	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("boletin") == "10003-07" })
}

func TestBillAlterationsFlagsAnEmptyListAsAssumedEmpty(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`{"normas": [], "total": 0}`))

	client.GetJSON("/api/v1/bcn/bills/10001-11/alterations").
		AssertOK().
		AssertHeader("X-Bcn-Notice", "assumed-empty").
		AssertJSONCount("data", 0).
		AssertJSONPath("meta.total", 0).
		AssertJSONPath("meta.notice.code", "assumed-empty")
}

func TestBillAlterationsReturnsUnavailableForATotalWithNoNorms(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`{"normas": [], "total": 2}`))

	client.Get("/api/v1/bcn/bills/10003-07/alterations").AssertStatus(503)
}

func TestBillAlterationsReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/bills/10003-07/alterations").AssertStatus(503)
}

func TestBillAlterationsReturnsUnavailableForABodyThatIsNotJSON(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/bills/10003-07/alterations").AssertStatus(503)
}

package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the DOF service.
const bcnDOFJSON = `{"title": "ESTABLECE UNA NORMA DE PRUEBA CON ACENTUACIÓN", ` +
	`"url": "https://www.bcn.cl/leychile/navegar?idNorma=1000008", "url_original": "https://www.bcn.cl/leychile/navegar?idNorma=1000008&tipoVersion=0", ` +
	`"fechaPromulgacion": "2025-05-23", "id_norma": 1000008, "actualizada": true, "numero_cve": 3000001, "identificacion": "Ley 99005", ` +
	`"organismo": ["MINISTERIO DE PRUEBA"], "fechaPublicacion": "2025-05-29"}`

func TestDOFReturnsTheNormPublishedUnderACVE(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnDOFJSON))

	client.GetJSON("/api/v1/bcn/dof/3000001").
		AssertOK().
		AssertJSONPath("data.normId", 1000008).
		AssertJSONPath("data.name", "Ley 99005").
		AssertJSONPath("data.cve", 3000001).
		AssertJSONPath("data.promulgatedOn", "2025-05-23").
		AssertJSONPath("data.publishedOn", "2025-05-29").
		AssertJSONPath("data.current", true).
		AssertJSONPath("data.agencies.0", "MINISTERIO DE PRUEBA").
		AssertJSONPath("data.originalUrl", "https://www.bcn.cl/leychile/navegar?idNorma=1000008&tipoVersion=0")

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("cve") == "3000001" })
}

// An unknown CVE: 200 and an empty object.
func TestDOFReturnsNotFoundForAnEmptyObject(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`{}`))

	client.Get("/api/v1/bcn/dof/999999999").AssertNotFound()
}

func TestDOFRejectsACVEThatIsNotANumberWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	for _, v := range []string{"abc", "0", "-5", "12x"} {
		client.Get("/api/v1/bcn/dof/" + v).AssertNotFound()
	}
	fake.AssertNothingSent()
}

func TestDOFReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/dof/3000001").AssertStatus(503)
}

func TestDOFReturnsUnavailableForABodyThatIsNotJSON(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/dof/3000001").AssertStatus(503)
}

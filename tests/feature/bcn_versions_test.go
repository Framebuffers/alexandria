package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the versions service.
const bcnVersionsXML = `<?xml version='1.0' encoding='UTF-8'?><Versiones id_norma='1000003'>` +
	`<Version tipoVersion='Última Versión' vigenteDesde='2022-12-30'><UrlVersion>https://www.leychile.cl/N?i=1000003&amp;f=2022-12-30</UrlVersion></Version>` +
	`<Version vigenteHasta='2022-12-29' tipoVersion='Intermedio' vigenteDesde='2017-11-03'><UrlVersion>https://www.leychile.cl/N?i=1000003&amp;f=2017-11-03</UrlVersion>` +
	`<Modificatorias><Modificatoria tipoModificacion='MODIFICACION' tipoNorma='LEY' idNorma='1000012' nroNorma='99008' titulo='AGREGA TEXTO DE PRUEBA' ` +
	`fechaPublicacion='30-DIC-2022' inicioVigencia='2022-12-30' organismo='MINISTERIO DE PRUEBA'>` +
	`<UrlModificatoria>https://www.leychile.cl/N?i=1000012&amp;f=2022-12-30</UrlModificatoria></Modificatoria></Modificatorias></Version>` +
	`<Version vigenteHasta='2017-11-02' tipoVersion='Texto Original' vigenteDesde='2003-01-04'><UrlVersion>https://www.leychile.cl/N?i=1000003&amp;f=2003-01-04</UrlVersion></Version>` +
	`</Versiones>`

func TestVersionsReturnsThemNewestFirstWithWhatEndedThem(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnVersionsXML))

	client.GetJSON("/api/v1/bcn/laws/1000003/versions").
		AssertOK().
		AssertJSONPath("meta.normId", 1000003).
		AssertJSONCount("data", 3).
		AssertJSONPath("data.0.kind", "Última Versión").
		AssertJSONPath("data.0.deferred", false).
		AssertJSONPath("data.0.from", "2022-12-30").
		AssertJSONMissingPath("data.0.to").
		AssertJSONCount("data.0.endedBy", 0).
		AssertJSONPath("data.1.to", "2022-12-29").
		AssertJSONPath("data.1.endedBy.0.id", 1000012).
		AssertJSONPath("data.1.endedBy.0.type", "LEY").
		AssertJSONPath("data.1.endedBy.0.number", "99008").
		AssertJSONPath("data.1.endedBy.0.kind", "MODIFICACION").
		AssertJSONPath("data.1.endedBy.0.publishedOn", "2022-12-30").
		AssertJSONPath("data.1.endedBy.0.startsOn", "2022-12-30").
		AssertJSONPath("data.2.kind", "Texto Original").
		AssertHeaderMissing("X-Bcn-Notice").
		AssertJSONMissingPath("meta.notice")

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("idNorma") == "1000003" && q.Get("idParte") == ""
	})
}

// Seen 2026-12-15: an ending norm with every attribute blank but its ID and date.
func TestVersionsFlagsAnEndingNormBCNSentBlank(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Versiones id_norma='1000003'>`+
		`<Version tipoVersion='Última Versión' vigenteDesde='2017-11-03'><UrlVersion>https://www.leychile.cl/N?i=1000003&amp;f=2017-11-03</UrlVersion></Version>`+
		`<Version vigenteHasta='2017-11-02' tipoVersion='Texto Original' vigenteDesde='2003-01-04'><UrlVersion>https://www.leychile.cl/N?i=1000003&amp;f=2003-01-04</UrlVersion>`+
		`<Modificatorias><Modificatoria tipoModificacion='MODIFICACION' tipoNorma='' idNorma='1000011' nroNorma='' titulo='' fechaPublicacion='' inicioVigencia='2017-11-03' organismo=''>`+
		`<UrlModificatoria>https://www.leychile.cl/N?i=1000011&amp;f=2017-11-03</UrlModificatoria></Modificatoria></Modificatorias></Version></Versiones>`))

	client.GetJSON("/api/v1/bcn/laws/1000003/versions").
		AssertOK().
		AssertHeader("X-Bcn-Notice", "blank-fields").
		AssertJSONPath("meta.notice.code", "blank-fields").
		AssertJSONPath("meta.notice.detail", "BCN sent no number or title for the ending norm(s): 1000011").
		AssertJSONCount("data", 2).
		AssertJSONPath("data.1.endedBy.0.id", 1000011).
		AssertJSONPath("data.1.endedBy.0.startsOn", "2017-11-03")
}

func TestVersionsPassesThePartToBCN(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Versiones id_norma='1000003'><Version tipoVersion='Única' vigenteDesde='2003-01-04'>`+
		`<UrlVersion>https://www.leychile.cl/N?i=1000003&amp;f=2003-01-04&amp;p=2000003</UrlVersion></Version></Versiones>`))

	client.GetJSON("/api/v1/bcn/laws/1000003/versions?part=2000003").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.kind", "Única")

	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("idParte") == "2000003" })
}

func TestVersionsRejectsAPartThatIsNotAPositiveNumber(t *testing.T) {
	client, fake := newBCNClient(t)

	for _, part := range []string{"abc", "-1", "1.5"} {
		client.Get("/api/v1/bcn/laws/1000003/versions?part=" + part).AssertStatus(http.StatusBadRequest)
	}
	fake.AssertNothingSent()
}

// An unknown norm: HTTP 500 with the body "Error".
func TestVersionsReturnsNotFoundForANormBCNDoesNotKnow(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("Error").WithStatus(500))

	client.Get("/api/v1/bcn/laws/999999999/versions").AssertNotFound()
}

// An unknown part: the same 500 "Error" as an unknown norm.
func TestVersionsReturnsNotFoundForAPartBCNDoesNotKnow(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("Error").WithStatus(500))

	client.Get("/api/v1/bcn/laws/1000003/versions?part=999999").AssertNotFound()
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("idParte") == "999999" })
}

func TestVersionsRejectsAnInvalidIDWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/0/versions").AssertNotFound()
	client.Get("/api/v1/bcn/laws/abc/versions").AssertNotFound()

	fake.AssertNothingSent()
}

func TestVersionsReturnsUnavailableForAnEmptyList(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Versiones id_norma='1000003'/>`))

	client.Get("/api/v1/bcn/laws/1000003/versions").AssertStatus(503)
}

func TestVersionsReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/1000003/versions").AssertStatus(503)
}

func TestVersionsReturnsUnavailableForABodyThatIsNotXML(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/laws/1000003/versions").AssertStatus(503)
}

// Seen 2026-12-15: the newest version waits for an event and has a placeholder date.
const bcnDeferredVersionsXML = `<?xml version='1.0' encoding='UTF-8'?><Versiones id_norma='1000009'>` +
	`<Version tipoVersion='Con Vigencia Diferida por Evento' vigenteDesde='2222-02-02'><UrlVersion>https://www.leychile.cl/N?i=1000009&amp;f=2222-02-02</UrlVersion></Version>` +
	`<Version vigenteHasta='2222-02-01' tipoVersion='Última Versión' vigenteDesde='2023-05-30'><UrlVersion>https://www.leychile.cl/N?i=1000009&amp;f=2023-05-30</UrlVersion>` +
	`<Modificatorias><Modificatoria tipoModificacion='MODIFICACION' tipoNorma='LEY' idNorma='1000010' nroNorma='99009' titulo='MODIFICA' ` +
	`fechaPublicacion='28-JUN-2025' inicioVigencia='2025-06-28' organismo='MINISTERIO DE ENSAYOS'>` +
	`<UrlModificatoria>https://www.leychile.cl/N?i=1000010&amp;f=2025-06-28</UrlModificatoria></Modificatoria></Modificatorias></Version>` +
	`<Version vigenteHasta='2023-05-29' tipoVersion='Texto Original' vigenteDesde='2017-04-01'><UrlVersion>https://www.leychile.cl/N?i=1000009&amp;f=2017-04-01</UrlVersion></Version>` +
	`</Versiones>`

func TestVersionsMarksAVersionThatIsListedButNotInForceYet(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnDeferredVersionsXML))

	client.GetJSON("/api/v1/bcn/laws/1000009/versions").
		AssertOK().
		AssertJSONCount("data", 3).
		AssertJSONPath("data.0.deferred", true).
		AssertJSONPath("data.0.from", "2222-02-02").
		AssertJSONCount("data.0.endedBy", 0).
		AssertJSONPath("data.1.deferred", false).
		AssertJSONPath("data.1.kind", "Última Versión").
		AssertJSONPath("data.1.to", "2222-02-01").
		AssertJSONPath("data.2.deferred", false).
		AssertHeaderMissing("X-Bcn-Notice")
}

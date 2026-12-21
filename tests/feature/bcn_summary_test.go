package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of one row of the summaries service, as an answer for one norm.
const bcnOneSummaryXML = `<Resultados total='1' ahora='1' pagina='1' items_x_pag = '10'>` +
	`<fila><titulo_ciudadano_l><![CDATA[Título ciudadano de la ley de prueba número uno]]></titulo_ciudadano_l>` +
	`<fecha_publicacion><![CDATA[27-11-2026]]></fecha_publicacion>` +
	`<historia_ley><![CDATA[<RELACION clase="1" id_relacion="1"></RELACION>]]></historia_ley>` +
	`<nro_norma><![CDATA[99.001]]></nro_norma>` +
	"<resumen><![CDATA[    Primera línea del resumen de prueba.\n    Segunda línea, con acentuación.  ]]></resumen>" +
	`<titulo_largo><![CDATA[ESTABLECE LA LEY DE PRUEBA NÚMERO UNO]]></titulo_largo>` +
	`<id_norma><![CDATA[1000001]]></id_norma>` +
	`<titulo_ciudadano><![CDATA[Título ciudadano de la ley de prueba número uno]]></titulo_ciudadano>` +
	`<resumen_string><![CDATA[  Primera línea del resumen...]]></resumen_string></fila></Resultados>`

func TestSummaryReturnsTheNormsSummaryInOurShape(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnOneSummaryXML))

	client.GetJSON("/api/v1/bcn/laws/1000001/summary").
		AssertOK().
		AssertJSONPath("data.id", 1000001).
		AssertJSONPath("data.number", "99.001").
		AssertJSONPath("data.title", "ESTABLECE LA LEY DE PRUEBA NÚMERO UNO").
		AssertJSONPath("data.citizenTitle", "Título ciudadano de la ley de prueba número uno").
		AssertJSONPath("data.publishedOn", "2026-11-27").
		AssertJSONPath("data.summary", "Primera línea del resumen de prueba.\nSegunda línea, con acentuación.").
		AssertDontSee("RELACION")
	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("idNorma") == "1000001" && q.Get("n") == "" && q.Get("i") == "" && q.Get("o") == ""

	})
}

// BCN answers a total of 0 for a norm with no summary and for one that does not exist.
func TestSummaryReturnsNotFoundWhenBCNHasNoSummary(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Resultados total='0' ahora='0' pagina='1' items_x_pag = '10'></Resultados>`))

	client.Get("/api/v1/bcn/laws/1000003/summary").AssertNotFound()
}

func TestSummaryRejectsAnInvalidIDWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/0/summary").AssertNotFound()
	client.Get("/api/v1/bcn/laws/abc/summary").AssertNotFound()
	client.Get("/api/v1/bcn/laws/-5/summary").AssertNotFound()

	fake.AssertNothingSent()
}

func TestSummaryReturnsUnavailableForATotalWithoutRows(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Resultados total='1' ahora='0' pagina='1' items_x_pag = '10'></Resultados>`))

	client.Get("/api/v1/bcn/laws/1000001/summary").AssertStatus(503)
}

func TestSummaryReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/1000001/summary").AssertStatus(503)
}

func TestSummaryReturnsUnavailableForABodyThatIsNotASummary(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/laws/1000001/summary").AssertStatus(503)
}

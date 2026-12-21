package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the summaries service, spacing around items_x_pag included.
const bcnSummariesXML = `<Resultados total='1500' ahora='2' pagina='1' items_x_pag = '2'>` +
	`<fila><titulo_ciudadano_l><![CDATA[Título ciudadano de la ley de prueba número uno]]></titulo_ciudadano_l>` +
	`<fecha_publicacion><![CDATA[27-11-2026]]></fecha_publicacion>` +
	`<historia_ley><![CDATA[<RELACION clase="1" id_relacion="1"><HIPERVINCULO tipo="0"><ENLACE>http://www.bcn.cl/historiadelaley/nc/historia-de-la-ley/1/</ENLACE></HIPERVINCULO></RELACION>]]></historia_ley>` +
	`<nro_norma><![CDATA[99.001]]></nro_norma>` +
	"<resumen><![CDATA[    Primera línea del resumen de prueba.\n    Segunda línea, con acentuación.  ]]></resumen>" +
	`<tiutlo_corto><![CDATA[LEY DE PRUEBA UNO]]></tiutlo_corto>` +
	`<titulo_largo><![CDATA[ESTABLECE LA LEY DE PRUEBA NÚMERO UNO]]></titulo_largo>` +
	`<id_norma><![CDATA[1000001]]></id_norma>` +
	`<titulo_ciudadano><![CDATA[Título ciudadano de la ley de prueba número uno]]></titulo_ciudadano>` +
	`<resumen_string><![CDATA[  Primera línea del resumen...]]></resumen_string></fila>` +
	`<fila><fecha_publicacion><![CDATA[23-11-2026]]></fecha_publicacion><nro_norma><![CDATA[99.002]]></nro_norma>` +
	`<resumen><![CDATA[Resumen de prueba número dos.]]></resumen>` +
	`<titulo_largo><![CDATA[MODIFICA LA LEY DE PRUEBA N° 99.001]]></titulo_largo><id_norma><![CDATA[1000002]]></id_norma>` +
	`<titulo_ciudadano><![CDATA[Título ciudadano de la ley de prueba número dos]]></titulo_ciudadano></fila></Resultados>`

func summariesXML(total, page, size int) string {
	return fmt.Sprintf(`<Resultados total='%d' ahora='0' pagina='%d' items_x_pag = '%d'></Resultados>`, total, page, size)
}

func TestListSummariesReturnsNormsInOurShape(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSummariesXML))

	client.GetJSON("/api/v1/bcn/laws/list/summaries").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.id", 1000001).
		AssertJSONPath("data.0.number", "99.001").
		AssertJSONPath("data.0.title", "ESTABLECE LA LEY DE PRUEBA NÚMERO UNO").
		AssertJSONPath("data.0.citizenTitle", "Título ciudadano de la ley de prueba número uno").
		AssertJSONPath("data.0.publishedOn", "2026-11-27").
		AssertJSONPath("data.0.summary", "Primera línea del resumen de prueba.\nSegunda línea, con acentuación.").
		AssertJSONPath("data.1.id", 1000002).
		AssertJSONPath("data.1.publishedOn", "2026-11-23").
		AssertJSONPath("meta.page", 1).
		AssertJSONPath("meta.perPage", 2).
		AssertJSONPath("meta.total", 1500).
		AssertDontSee("historiadelaley")

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("n") == "" && q.Get("i") == "" && q.Get("o") == ""
	})
}

func TestListSummariesSendsOnlyWhatTheCallerAsked(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSummariesXML))

	client.GetJSON("/api/v1/bcn/laws/list/summaries?page=3&perPage=2&order=oldest").AssertOK()
	client.GetJSON("/api/v1/bcn/laws/list/summaries?order=number").AssertOK()
	client.GetJSON("/api/v1/bcn/laws/list/summaries?order=title&page=0").AssertOK()

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("n") == "3" && q.Get("i") == "2" && q.Get("o") == "2"
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("o") == "3" && q.Get("n") == "" && q.Get("i") == ""
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("o") == "4" && q.Get("n") == ""
	})
}

// QueryInto would drop these values and keep the blank one, which BCN answers with its default.
func TestListSummariesRejectsInvalidParamsWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/list/summaries?page=-1").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/summaries?page=abc").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/summaries?perPage=1.5").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/summaries?perPage=05").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/summaries?order=bogus").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/summaries?order=NEWEST").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/summaries?order=1").AssertBadRequest()

	fake.AssertNothingSent()
}

func TestListSummariesReturnsNoContentPastTheLastPage(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(summariesXML(1500, 999, 5)))

	client.Get("/api/v1/bcn/laws/list/summaries?page=999&perPage=5").AssertNoContent()
}

// BCN has hundreds of norms with a summary, so these empty answers are BCN failing.
func TestListSummariesReturnsUnavailableForAnEmptyAnswerBCNsTotalContradicts(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(summariesXML(0, 1, 10)))
	client.Get("/api/v1/bcn/laws/list/summaries").AssertStatus(503)

	client, fake = newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(summariesXML(1500, 1, 10)))
	client.Get("/api/v1/bcn/laws/list/summaries").AssertStatus(503)
}

func TestListSummariesReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/list/summaries").AssertStatus(503)
}

func TestListSummariesReturnsUnavailableForABodyThatIsNotAList(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/laws/list/summaries").AssertStatus(503)
}

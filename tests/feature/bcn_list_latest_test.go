package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the latest norms service.
const bcnLatestXML = `<?xml version='1.0' encoding='UTF-8'?><NORMAS creado='2026-12-11 15:06:45'>` +
	`<NORMA idNorma='1000001' fecha_version='2026-11-27' nro_bcn='1000001'>` +
	`<TIPOS_NUMEROS><TIPO_NUMERO><TIPO>XX1</TIPO><NUMERO>99001</NUMERO><DESCRIPCION>Ley</DESCRIPCION><COMPUESTO>Ley-99001</COMPUESTO></TIPO_NUMERO></TIPOS_NUMEROS>` +
	`<FECHA_PUBLICACION>2026-11-27</FECHA_PUBLICACION><FECHA_PROMULGACION>2026-11-24</FECHA_PROMULGACION>` +
	`<TITULO>ESTABLECE LA LEY DE PRUEBA NÚMERO UNO</TITULO>` +
	`<ORGANISMOS><ORGANISMO>MINISTERIO DE PRUEBA</ORGANISMO></ORGANISMOS><HISTORIASLEY/>` +
	`<TEXTO>LEY NÚM. 99.001 Texto omitido de la lista</TEXTO></NORMA>` +
	`<NORMA idNorma='1000002' fecha_version='2026-11-23' nro_bcn='1000002'>` +
	`<TIPOS_NUMEROS><TIPO_NUMERO><TIPO>XX1</TIPO><NUMERO>99002</NUMERO><DESCRIPCION>Ley</DESCRIPCION><COMPUESTO>Ley-99002</COMPUESTO></TIPO_NUMERO></TIPOS_NUMEROS>` +
	`<FECHA_PUBLICACION>2026-11-23</FECHA_PUBLICACION><FECHA_PROMULGACION>2026-11-19</FECHA_PROMULGACION>` +
	`<TITULO>MODIFICA LA LEY DE PRUEBA N° 99.001</TITULO>` +
	`<ORGANISMOS><ORGANISMO>MINISTERIO DE PRUEBA; SUBSECRETARÍA DE PRUEBA</ORGANISMO></ORGANISMOS><HISTORIASLEY/>` +
	`<TEXTO>LEY NÚM. 99.002</TEXTO></NORMA></NORMAS>`

func TestListLatestReturnsLawsInOurShape(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnLatestXML))

	client.GetJSON("/api/v1/bcn/laws/list/latest").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.id", 1000001).
		AssertJSONPath("data.0.number", "Ley-99001").
		AssertJSONPath("data.0.title", "ESTABLECE LA LEY DE PRUEBA NÚMERO UNO").
		AssertJSONPath("data.0.publishedOn", "2026-11-27").
		AssertJSONPath("data.0.promulgatedOn", "2026-11-24").
		AssertJSONPath("data.0.versionDate", "2026-11-27").
		AssertJSONPath("data.0.agencies.0", "MINISTERIO DE PRUEBA").
		AssertJSONPath("data.1.id", 1000002).
		AssertDontSee("Texto omitido")

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool { return strings.Contains(req.URL, "/servicio/test-latest/") })
}

func TestListLatestSendsALimitOnlyWhenAsked(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnLatestXML))

	client.GetJSON("/api/v1/bcn/laws/list/latest").AssertOK()
	client.GetJSON("/api/v1/bcn/laws/list/latest?limit=2").AssertOK()
	client.GetJSON("/api/v1/bcn/laws/list/latest?limit=0").AssertOK()

	fake.AssertSentCount(3)
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("cantidad") == "2" })
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("cantidad") == "" })
}

// QueryInto would drop these values and keep zero, which would silently become BCN's default of 10.
func TestListLatestRejectsAnInvalidLimitWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/list/latest?limit=-1").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/latest?limit=abc").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/latest?limit=1.5").AssertBadRequest()

	fake.AssertNothingSent()
}

// BCN holds hundreds of thousands of norms, so an empty list is BCN failing, not a real answer.
func TestListLatestReturnsUnavailableForAnEmptyList(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<?xml version='1.0' encoding='UTF-8'?><NORMAS creado='2026-12-11 15:06:45'/>`))

	client.Get("/api/v1/bcn/laws/list/latest").AssertStatus(503)
}

func TestListLatestReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/list/latest").AssertStatus(503)
}

func TestListLatestReturnsUnavailableForABodyThatIsNotAList(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/laws/list/latest").AssertStatus(503)
}

package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented text in the shape of the articles service: indented lines and accents as XML entities.
const bcnArticlesXML = `<Partes total="1" id_norma="1000003" parte="2">` +
	`<Parte id_parte="2000004" numero_parte="2" otra_numeracion="" nombre_parte="00002" inicio_vigencia="2003-01-04" fin_vigencia="" transitorio="no transitorio">` +
	"     Art&#237;culo 2&#186;.- Texto de prueba con acentuaci&#243;n:\n\n" +
	"     a) Primera: definici&#243;n de prueba.\n" +
	"     b) Segunda: descripci&#243;n de prueba.</Parte></Partes>"

func TestArticlesReturnsThePartWithItsText(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnArticlesXML))

	client.GetJSON("/api/v1/bcn/laws/1000003/articles/2").
		AssertOK().
		AssertJSONPath("meta.normId", 1000003).
		AssertJSONPath("meta.total", 1).
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.partId", 2000004).
		AssertJSONPath("data.0.number", "2").
		AssertJSONPath("data.0.name", "00002").
		AssertJSONPath("data.0.startsOn", "2003-01-04").
		AssertJSONMissingPath("data.0.endsOn").
		AssertJSONPath("data.0.transitory", false).
		AssertJSONPath("data.0.text", "Artículo 2º.- Texto de prueba con acentuación:\n\na) Primera: definición de prueba.\nb) Segunda: descripción de prueba.")

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("idNorma") == "1000003" && q.Get("nroParte") == "2"
	})
}

// One part in several versions, newest first (seen 2026-12-15).
func TestArticlesReturnsEveryVersionOfTheArticle(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Partes total="2" id_norma="1000004" parte="1">`+
		`<Parte id_parte="2000011" numero_parte="1" otra_numeracion="" nombre_parte="" inicio_vigencia="2025-03-01" fin_vigencia="" transitorio="no transitorio">Art&#237;culo 1&#186;.- nuevo</Parte>`+
		`<Parte id_parte="2000011" numero_parte="1" otra_numeracion="" nombre_parte="" inicio_vigencia="2023-04-25" fin_vigencia="2025-02-28" transitorio="no transitorio">Art&#237;culo 1&#186;.- anterior</Parte>`+
		`</Partes>`))

	client.GetJSON("/api/v1/bcn/laws/1000004/articles/1").
		AssertOK().
		AssertJSONPath("meta.total", 2).
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.partId", 2000011).
		AssertJSONPath("data.0.startsOn", "2025-03-01").
		AssertJSONMissingPath("data.0.endsOn").
		AssertJSONPath("data.0.text", "Artículo 1º.- nuevo").
		AssertJSONPath("data.1.partId", 2000011).
		AssertJSONPath("data.1.endsOn", "2025-02-28").
		AssertJSONPath("data.1.name", "")
}

// "11" also returns "11 bis" (seen 2026-12-15), a different part
// that has the same number and "BIS" as its other numbering.
func TestArticlesReturnsASiblingThatSharesTheNumber(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Partes total="2" id_norma="1000003" parte="11">`+
		`<Parte id_parte="2000005" numero_parte="11" otra_numeracion="" nombre_parte="00011" inicio_vigencia="2003-01-04" fin_vigencia="" transitorio="no transitorio">Art&#237;culo 11.- Texto once</Parte>`+
		`<Parte id_parte="2000006" numero_parte="11" otra_numeracion="BIS" nombre_parte="" inicio_vigencia="2014-06-09" fin_vigencia="" transitorio="no transitorio">Art&#237;culo 11 bis.- Texto once bis, con acentuaci&#243;n</Parte>`+
		`</Partes>`))

	client.GetJSON("/api/v1/bcn/laws/1000003/articles/11").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.partId", 2000005).
		AssertJSONPath("data.0.name", "00011").
		AssertJSONMissingPath("data.0.otherNumber").
		AssertJSONPath("data.1.partId", 2000006).
		AssertJSONPath("data.1.number", "11").
		AssertJSONPath("data.1.otherNumber", "BIS").
		AssertJSONPath("data.1.text", "Artículo 11 bis.- Texto once bis, con acentuación")
}

// Seen 2026-12-15: nroParte="11 bis" gave total 0 and an echo of "11 bi", and "PRIMERO" gave "PRIME":
// BCN reads 5 characters and matches numero_parte only. So a longer number is a 400 and is never sent;
// callers ask for "11" and read otherNumber.
func TestArticlesRejectsANumberLongerThanBCNReads(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/1000003/articles/11%20bis").AssertStatus(400)
	client.Get("/api/v1/bcn/laws/1000003/articles/PRIMERO").AssertStatus(400)
	client.Get("/api/v1/bcn/laws/1000003/articles/123456").AssertStatus(400)

	fake.AssertNothingSent()
}

func TestArticlesSendsANumberOfFiveCharacters(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Partes total="0" id_norma="1000003" parte="12345"/>`))

	client.Get("/api/v1/bcn/laws/1000003/articles/12345").AssertNotFound()

	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("nroParte") == "12345" })
}

// BCN answers an unknown norm with 200 and total 0, the same as an unknown number.
func TestArticlesReturnsNotFoundWhenBCNFindsNone(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Partes total="0" id_norma="999999999" parte="2"/>`))

	client.Get("/api/v1/bcn/laws/999999999/articles/2").AssertNotFound()
}

// BCN treats "abc" as a number nothing matches, not as a fallback to the whole norm.
func TestArticlesReturnsNotFoundForANumberThatIsNotAnArticle(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Partes total="0" id_norma="1000003" parte="abc"/>`))

	client.Get("/api/v1/bcn/laws/1000003/articles/abc").AssertNotFound()
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("nroParte") == "abc" })
}

func TestArticlesRejectsAnInvalidIDWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/0/articles/2").AssertNotFound()
	client.Get("/api/v1/bcn/laws/abc/articles/2").AssertNotFound()
	client.Get("/api/v1/bcn/laws/1000003/articles/" + strings.Repeat("9", 31)).AssertStatus(400)

	fake.AssertNothingSent()
}

func TestArticlesReturnsUnavailableForATotalWithoutParts(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Partes total="2" id_norma="1000003" parte="2"/>`))

	client.Get("/api/v1/bcn/laws/1000003/articles/2").AssertStatus(503)
}

func TestArticlesReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/1000003/articles/2").AssertStatus(503)
}

func TestArticlesReturnsUnavailableForABodyThatIsNotXML(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/laws/1000003/articles/2").AssertStatus(503)
}

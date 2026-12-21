package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the norm tree service, namespace included.
const bcnTreeXML = `<?xml version="1.0" encoding="UTF-8"?>` +
	`<Norma xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns="http://www.leychile.cl/esquemas">` +
	`<Identificador normaId="1000003">Ley 99003</Identificador>` +
	`<Encabezado idParte="2000001" tipoParte="Encabezado">Encabezado</Encabezado>` +
	`<PartesHijas>` +
	`<Parte idParte="2000003"><Identificador tipoParte="Párrafo" tituloParte="Párrafo 1º Título de prueba"><Compuesto>PÁRRAFO 1º TÍTULO DE PRUEBA</Compuesto></Identificador>` +
	`<PartesHijas><Parte idParte="2000002"><Identificador tipoParte="Artículo" numeroParte="1"><Compuesto>ARTíCULO 1</Compuesto></Identificador><PartesHijas/></Parte>` +
	`<Parte idParte="2000006"><Identificador tipoParte="Artículo" numeroParte="11" otraNumeracion="BIS"><Compuesto>ARTíCULO 11 BIS</Compuesto></Identificador><PartesHijas/></Parte></PartesHijas></Parte>` +
	`<Parte idParte="2000008"><Identificador tipoParte="Disposición Transitoria" tituloParte="Disposiciones transitorias " transitorio="transitorio"><Compuesto>DISPOSICIONES TRANSITORIAS</Compuesto></Identificador>` +
	`<PartesHijas><Parte idParte="2000007"><Identificador tipoParte="Artículo" otraNumeracion="PRIMERO" transitorio="transitorio"><Compuesto>ARTíCULO PRIMERO TRANSITORIO</Compuesto></Identificador><PartesHijas/></Parte></PartesHijas></Parte>` +
	`</PartesHijas>` +
	`<Promulgacion idParte="2000009" tipoParte="Promulgación">Promulgación</Promulgacion>` +
	`<Anexos><Anexo idParte="2000010" tipoParte="Anexo" tituloParte="ANEXO DE PRUEBA">ANEXO DE PRUEBA</Anexo></Anexos>` +
	`</Norma>`

func TestTreeReturnsTheStructureNestedInBCNsOrder(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnTreeXML))

	client.GetJSON("/api/v1/bcn/laws/1000003/tree").
		AssertOK().
		AssertJSONPath("data.normId", 1000003).
		AssertJSONPath("data.name", "Ley 99003").
		AssertJSONPath("data.header.partId", 2000001).
		AssertJSONCount("data.parts", 2).
		AssertJSONPath("data.parts.0.partId", 2000003).
		AssertJSONPath("data.parts.0.type", "Párrafo").
		AssertJSONPath("data.parts.0.title", "Párrafo 1º Título de prueba").
		AssertJSONCount("data.parts.0.parts", 2).
		AssertJSONPath("data.parts.0.parts.0.number", "1").
		AssertJSONPath("data.parts.0.parts.0.label", "ARTíCULO 1").
		AssertJSONPath("data.parts.0.parts.0.transitory", false).
		AssertJSONPath("data.parts.0.parts.1.number", "11").
		AssertJSONPath("data.parts.0.parts.1.otherNumber", "BIS").
		AssertJSONPath("data.parts.1.transitory", true).
		AssertJSONPath("data.parts.1.title", "Disposiciones transitorias").
		AssertJSONPath("data.parts.1.parts.0.partId", 2000007).
		AssertJSONPath("data.parts.1.parts.0.otherNumber", "PRIMERO").
		AssertJSONMissingPath("data.parts.1.parts.0.number").
		AssertJSONPath("data.parts.1.parts.0.transitory", true).
		AssertJSONPath("data.promulgation.partId", 2000009).
		AssertJSONCount("data.annexes", 1).
		AssertJSONPath("data.annexes.0.partId", 2000010)

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("idNorma") == "1000003" && q.Get("idVersion") == ""
	})
}

func TestTreePassesTheVersionToBCN(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnTreeXML))

	client.Get("/api/v1/bcn/laws/1000003/tree?version=2003-01-04").AssertOK()

	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("idVersion") == "2003-01-04" })
}

func TestTreeRejectsAVersionThatIsNotADateWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	for _, v := range []string{"abc", "2003-13-01", "04-01-2003", "2003-1-4", "2003-01-04x"} {
		client.Get("/api/v1/bcn/laws/1000003/tree?version=" + v).AssertStatus(http.StatusBadRequest)
	}
	fake.AssertNothingSent()
}

// An unknown norm: 200, labelled XML, a sentence.
func TestTreeReturnsNotFoundForANormOrADateBCNDoesNotHave(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("Error al obtener la norma. Puede ser que no exista en la BD o la fecha ingresada no coincide.5"))

	client.Get("/api/v1/bcn/laws/999999999/tree").AssertNotFound()
}

func TestTreeRejectsAnInvalidIDWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/0/tree").AssertNotFound()
	client.Get("/api/v1/bcn/laws/abc/tree").AssertNotFound()

	fake.AssertNothingSent()
}

func TestTreeReturnsUnavailableForATreeWithNoParts(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Norma xmlns="http://www.leychile.cl/esquemas"><Identificador normaId="1000003">Ley 99003</Identificador><PartesHijas/></Norma>`))

	client.Get("/api/v1/bcn/laws/1000003/tree").AssertStatus(503)
}

func TestTreeReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/1000003/tree").AssertStatus(503)
}

func TestTreeReturnsUnavailableForABodyThatIsNotXML(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/laws/1000003/tree").AssertStatus(503)
}

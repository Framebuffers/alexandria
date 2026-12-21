package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/tests"
)

const bcnSearchXML = `<?xml version="1.0" encoding="UTF-8"?>
<Normas fechaGeneracion="2026-12-09">
  <Norma>
    <IdNorma>1000001</IdNorma>
    <TiposNumeros><TipoNumero><Tipo>XX1</Tipo><Numero>99001</Numero><Descripcion>Ley</Descripcion><Abreviacion>L</Abreviacion><Compuesto>Ley-99001</Compuesto></TipoNumero></TiposNumeros>
    <FechaPublicacion>2026-11-27</FechaPublicacion>
    <TituloNorma>ESTABLECE LA LEY DE PRUEBA NÚMERO UNO</TituloNorma>
    <InicioDeVigencia>2026-11-27</InicioDeVigencia>
    <Url>https://www.bcn.cl/leychile/navegar?idNorma=1000001</Url>
  </Norma>
</Normas>`

// newAnonymousBCNClient fakes BCN, so nothing can reach it, and sends no token.
func newAnonymousBCNClient(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, *httpclienttest.Fake) {
	client := tests.New(t, with...)
	return client, httpclienttest.New(client)
}

// newBCNClient sends the token of a user whose stored BCN key is "user-key".
func newBCNClient(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client, fake := newAnonymousBCNClient(t, with...)
	_, token, _ := issueFor(t, client, nil, models.Scopes...)
	return client.WithToken(token), fake
}

func TestSearchReturnsLawsInOurShape(t *testing.T) {
	client, bcn := newBCNClient(t)
	bcn.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))

	client.GetJSON("/api/v1/bcn/laws?query=prueba&limit=5").
		AssertOK().
		AssertJSONPath("data.0.id", 1000001).
		AssertJSONPath("data.0.number", "Ley-99001").
		AssertJSONPath("data.0.title", "ESTABLECE LA LEY DE PRUEBA NÚMERO UNO").
		AssertJSONPath("data.0.publishedOn", "2026-11-27").
		AssertJSONPath("data.0.effectiveFrom", "2026-11-27")

	bcn.AssertSentCount(1)
}

func TestSearchRequiresAQuery(t *testing.T) {
	client, bcn := newBCNClient(t)

	client.GetJSON("/api/v1/bcn/laws").AssertBadRequest()

	bcn.AssertNothingSent()
}

func TestSearchReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, bcn := newBCNClient(t)
	bcn.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.GetJSON("/api/v1/bcn/laws?query=ley").AssertStatus(503)
}

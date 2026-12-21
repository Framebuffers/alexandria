package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the categories service. The second Observacion ends in line breaks.
const bcnCategoriesXML = `<Categorias>` +
	`<Categoria idCategoria="1" idTipCat="0" idTipCatHija="-1" Posicion="1"><Descripcion>Primera categor&#237;a</Descripcion>` +
	`<Observacion>Descripci&#243;n m&#225;s larga de prueba. Segunda frase.</Observacion></Categoria>` +
	`<Categoria idCategoria="2" idTipCat="0" idTipCatHija="-1" Posicion="2"><Descripcion>Categor&#237;a tem&#225;tica</Descripcion>` +
	"<Observacion>Selecci&#243;n de prueba.&#13;\n&#13;\n</Observacion></Categoria>" +
	`<Categoria idCategoria="1389" idTipCat="0" idTipCatHija="-1" Posicion="0"><Descripcion>Per&#237;odo de prueba</Descripcion>` +
	`<Observacion>Descripci&#243;n del per&#237;odo de prueba</Observacion></Categoria>` +
	`</Categorias>`

func TestListCategoriesReturnsThemInOurShapeInBCNsOrder(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnCategoriesXML))

	client.GetJSON("/api/v1/bcn/laws/list/categories").
		AssertOK().
		AssertJSONCount("data", 3).
		AssertJSONPath("data.0.id", 1).
		AssertJSONPath("data.0.name", "Primera categoría").
		AssertJSONPath("data.0.description", "Descripción más larga de prueba. Segunda frase.").
		AssertJSONPath("data.0.position", 1).
		AssertJSONPath("data.1.name", "Categoría temática").
		AssertJSONPath("data.1.description", "Selección de prueba.").
		AssertJSONPath("data.2.id", 1389).
		AssertJSONPath("data.2.position", 0).
		AssertDontSee("idTipCat")

	fake.AssertSentCount(1)
}

func TestListCategoriesReturnsUnavailableForAnEmptyList(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Categorias/>`))

	client.Get("/api/v1/bcn/laws/list/categories").AssertStatus(503)
}

func TestListCategoriesReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/list/categories").AssertStatus(503)
}

func TestListCategoriesReturnsUnavailableForABodyThatIsNotAList(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/laws/list/categories").AssertStatus(503)
}

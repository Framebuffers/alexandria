package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the groups service: a group that holds a group.
const bcnGroupsXML = `<Categorias>` +
	`<Categoria idAgrupador="1370" idCategoria="2" Posicion="0"><Descripcion>Categor&#237;a padre</Descripcion><Observacion></Observacion>` +
	`<Categoria idAgrupador="7001" idCategoria="2" Posicion="0"><Descripcion> Hija </Descripcion><Observacion>Normas hijas de prueba.</Observacion></Categoria>` +
	`</Categoria>` +
	`<Categoria idAgrupador="355" idCategoria="2" Posicion="1"><Descripcion>Segunda categor&#237;a</Descripcion><Observacion></Observacion></Categoria>` +
	`</Categorias>`

func TestCategoryGroupsReturnsThemNestedInBCNsOrder(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnGroupsXML))

	client.GetJSON("/api/v1/bcn/categories/2/groups").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.id", 1370).
		AssertJSONPath("data.0.name", "Categoría padre").
		AssertJSONCount("data.0.groups", 1).
		AssertJSONPath("data.0.groups.0.id", 7001).
		AssertJSONPath("data.0.groups.0.name", "Hija").
		AssertJSONPath("data.0.groups.0.description", "Normas hijas de prueba.").
		AssertJSONCount("data.0.groups.0.groups", 0).
		AssertJSONPath("data.1.id", 355).
		AssertJSONPath("data.1.position", 1)

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("agr") == "2" })
}

// BCN answers <Categorias/> for the committees and agreements categories, which have no groups.
func TestCategoryGroupsReturnsNoContentForACategoryWithNoGroups(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(`<Categorias/>`),
		httpclienttest.Text(bcnCategoriesXML),
	))

	// bcnCategoriesXML lists 1, 2 and 1389: use one of them as the empty category.
	client.Get("/api/v1/bcn/categories/1389/groups").AssertNoContent()
	fake.AssertSentCount(2)
}

// BCN answers <Categorias/> for an id it does not have (agr=999999, 2026-12-15), the same as for
// a real category with no groups, so the id is checked against the categories service.
func TestCategoryGroupsReturnsNotFoundForACategoryBCNDoesNotList(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(`<Categorias/>`),
		httpclienttest.Text(bcnCategoriesXML),
	))

	client.Get("/api/v1/bcn/categories/999999/groups").AssertNotFound()
}

func TestCategoryGroupsReturnsUnavailableWhenTheCategoryCheckFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(`<Categorias/>`),
		httpclienttest.Status(500),
	))

	client.Get("/api/v1/bcn/categories/1389/groups").AssertStatus(503)
}

func TestCategoryGroupsRejectsAnInvalidIDWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/categories/0/groups").AssertNotFound()
	client.Get("/api/v1/bcn/categories/abc/groups").AssertNotFound()

	fake.AssertNothingSent()
}

func TestCategoryGroupsReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/categories/2/groups").AssertStatus(503)
}

func TestCategoryGroupsReturnsUnavailableForABodyThatIsNotXML(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/categories/2/groups").AssertStatus(503)
}

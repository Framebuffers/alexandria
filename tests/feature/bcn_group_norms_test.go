package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the group norms service.
const bcnGroupNormsXML = `<NormasDestacadas idCategoria='2' fechaGeneracion='2026-12-11'>` +
	`<Norma idNorma='1000006' nroBcn='1000006' fechaVersion='2024-10-17'><Grupo idGrupo='7001'>Grupo de prueba</Grupo>` +
	`<Materia>APRUEBA LA NORMA DE PRUEBA</Materia><TiposNumeros><TipoNumero><Tipo>2</Tipo><Numero>999</Numero>` +
	`<Descripcion>Decreto</Descripcion><Abreviacion>DTO</Abreviacion><Compuesto>DTO-999</Compuesto></TipoNumero></TiposNumeros>` +
	`<FechaPublicacion>2024-10-17</FechaPublicacion><FechaPromulgacion>2023-01-27</FechaPromulgacion>` +
	`<Titulo>APRUEBA LA NORMA DE PRUEBA</Titulo>` +
	`<Organismos><Organismo>MINISTERIO DE PRUEBA; SUBSECRETARÍA DE PRUEBA</Organismo></Organismos>` +
	`<TituloParte></TituloParte><Url>https://www.leychile.cl/Navegar?idNorma=1000006</Url>` +
	`<ExtractoTexto>APRUEBA LA NORMA DE PRUEBA Núm. 999.- Ciudad</ExtractoTexto>` +
	`<Relaciones><Relacion tipoRelacion='Proyectos'><Enlace>https://tramitacion.senado.cl/x?boletin_ini=10004-12</Enlace>` +
	`<Categoria>Proyecto original</Categoria><Informacion>Proyecto de prueba</Informacion><NroBoletin>10004-12</NroBoletin></Relacion></Relaciones></Norma>` +
	`</NormasDestacadas>`

func TestGroupNormsReturnsThemInOurShape(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnGroupNormsXML))

	client.GetJSON("/api/v1/bcn/groups/7001/norms").
		AssertOK().
		AssertHeaderMissing("X-Bcn-Notice").
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", 1000006).
		AssertJSONPath("data.0.group.id", 7001).
		AssertJSONPath("data.0.group.name", "Grupo de prueba").
		AssertJSONPath("data.0.number", "DTO-999").
		AssertJSONPath("data.0.publishedOn", "2024-10-17").
		AssertJSONPath("data.0.promulgatedOn", "2023-01-27").
		AssertJSONPath("data.0.versionDate", "2024-10-17").
		AssertJSONPath("data.0.agencies.0", "MINISTERIO DE PRUEBA; SUBSECRETARÍA DE PRUEBA").
		AssertJSONPath("data.0.excerpt", "APRUEBA LA NORMA DE PRUEBA Núm. 999.- Ciudad").
		AssertJSONCount("data.0.relations", 1).
		AssertJSONPath("data.0.relations.0.kind", "Proyectos").
		AssertJSONPath("data.0.relations.0.billNumber", "10004-12").
		AssertJSONPath("meta.categoryId", 2).
		AssertJSONPath("meta.generatedOn", "2026-12-11").
		AssertJSONMissingPath("meta.notice")

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("idAgrupador") == "7001" })
}

// A norm that is in two groups comes twice, once per group.
func TestGroupNormsKeepsANormThatIsInTwoGroups(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<NormasDestacadas idCategoria='2' fechaGeneracion='2026-12-11'>`+
		`<Norma idNorma='7' fechaVersion='2024-10-17'><Grupo idGrupo='1'>A</Grupo></Norma>`+
		`<Norma idNorma='7' fechaVersion='2024-10-17'><Grupo idGrupo='2'>B</Grupo></Norma></NormasDestacadas>`))

	client.GetJSON("/api/v1/bcn/groups/3/norms").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.group.id", 1).
		AssertJSONPath("data.1.group.id", 2)
}

// An unknown group: 200 with no idCategoria and no norms.
func TestGroupNormsReturnsNotFoundForAGroupBCNDoesNotKnow(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<?xml version='1.0' encoding='UTF-8'?><NormasDestacadas fechaGeneracion='2026-12-15'/>`))

	client.Get("/api/v1/bcn/groups/999999/norms").AssertNotFound()
}

func TestGroupNormsFlagsAKnownGroupWithNoNormsAsAssumedEmpty(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<NormasDestacadas idCategoria='2' fechaGeneracion='2026-12-15'/>`))

	client.GetJSON("/api/v1/bcn/groups/7001/norms").
		AssertOK().
		AssertHeader("X-Bcn-Notice", "assumed-empty").
		AssertJSONCount("data", 0).
		AssertJSONPath("meta.notice.code", "assumed-empty")
}

func TestGroupNormsRejectsAnInvalidIDWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/groups/0/norms").AssertNotFound()
	client.Get("/api/v1/bcn/groups/abc/norms").AssertNotFound()

	fake.AssertNothingSent()
}

func TestGroupNormsReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/groups/7001/norms").AssertStatus(503)
}

func TestGroupNormsReturnsUnavailableForABodyThatIsNotXML(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/groups/7001/norms").AssertStatus(503)
}

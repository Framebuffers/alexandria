package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented data in the shape of the committee norms service. The inner <Norma> is the label.
const bcnCommitteeXML = `<Normas comision="Comisión de Ensayos y Verificación">` +
	`<Norma> <IdNorma>1000013</IdNorma> <Norma>Ley 99006</Norma> <FechaPublicacion>17-ENE-2006</FechaPublicacion> ` +
	`<Organismo>MINISTERIO DE PRUEBA</Organismo> <Materia>ESTABLECE NORMA DE PRUEBA</Materia> ` +
	`<Url>https://www.leychile.cl/N?i=1000013</Url> </Norma>` +
	`<Norma> <IdNorma>1000014</IdNorma> <Norma>Ley 99007</Norma> <FechaPublicacion>19-NOV-2003</FechaPublicacion> ` +
	`<Organismo>MINISTERIO DE ENSAYOS</Organismo> <Materia>MODIFICA NORMA DE PRUEBA</Materia> ` +
	`<Url>https://www.leychile.cl/N?i=1000014</Url> </Norma></Normas>`

func TestCommitteeNormsReturnsThemInOurShape(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnCommitteeXML))

	client.GetJSON("/api/v1/bcn/committees/1032/norms").
		AssertOK().
		AssertJSONPath("data.committee", "Comisión de Ensayos y Verificación").
		AssertJSONCount("data.norms", 2).
		AssertJSONPath("data.norms.0.id", 1000013).
		AssertJSONPath("data.norms.0.label", "Ley 99006").
		AssertJSONPath("data.norms.0.publishedOn", "2006-01-17").
		AssertJSONPath("data.norms.0.organism", "MINISTERIO DE PRUEBA").
		AssertJSONPath("data.norms.1.id", 1000014).
		AssertHeaderMissing("X-Bcn-Notice").
		AssertJSONMissingPath("meta")

	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("id") == "1032" })
}

func TestCommitteeNormsReturnsNotFoundForAnIDThatIsNotValid(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/committees/0/norms").AssertNotFound()
	client.Get("/api/v1/bcn/committees/abc/norms").AssertNotFound()
	fake.AssertNothingSent()
}

// An unknown committee: 200 with a blank name.
func TestCommitteeNormsReturnsNotFoundForACommitteeBCNDoesNotKnow(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Normas comision=""/>`))

	client.Get("/api/v1/bcn/committees/999999/norms").AssertNotFound()
}

func TestCommitteeNormsFlagsANamedCommitteeWithNoNormsAsAssumedEmpty(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Normas comision="Comisión de Prueba"/>`))

	client.GetJSON("/api/v1/bcn/committees/1032/norms").
		AssertOK().
		AssertHeader("X-Bcn-Notice", "assumed-empty").
		AssertJSONPath("data.committee", "Comisión de Prueba").
		AssertJSONCount("data.norms", 0).
		AssertJSONPath("meta.notice.code", "assumed-empty")
}

func TestCommitteeNormsReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/committees/1032/norms").AssertStatus(503)
}

func TestCommitteeNormsReturnsUnavailableForABodyThatIsNotXML(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/committees/1032/norms").AssertStatus(503)
}

package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	"github.com/framebuffers/alexandria/bcn"
)

// Made-up text in the shape of the norm JSON service.
const bcnNormJSON = `{
  "html": [{"t": "<div>Artículo 1º.- Texto de prueba.</div>", "i": 11, "h": [{"t": "<p>hijo</p>", "i": 12}]}],
  "estructura": [{"n": "Encabezado", "i": 10, "t": 4, "h": []}],
  "metadatos": {
    "id_norma": "1000001",
    "titulo_norma": "LEY DE PRUEBA",
    "tipos_numeros": [{"tipo": "1", "numero": "99001", "abreviacion": "LEY", "descripcion": "Ley", "compuesto": "LEY-99001"}],
    "organismos": ["MINISTERIO DE PRUEBA"],
    "materias": ["Una", "Otra"],
    "fecha_publicacion": "2026-11-27",
    "fecha_version": "2026-11-27",
    "vigencia": {"inicio_vigencia": "2027-01-02", "fin_vigencia": ""},
    "derogado": false,
    "tiene_notas": true
  }
}`

func TestNormDocumentReadsBCNsJSON(t *testing.T) {
	var doc bcn.NormDocument
	if err := json.Unmarshal([]byte(bcnNormJSON), &doc); err != nil {
		t.Fatal(err)
	}
	if n := doc.Metadata.Numbers; len(n) != 1 || n[0].Compound != "LEY-99001" || n[0].Number != "99001" || n[0].Description != "Ley" {
		t.Errorf("numbers: %+v", n)
	}
	if doc.Content[0].Children[0].PartID != 12 || doc.Structure[0].Type != 4 {
		t.Errorf("content or structure: %+v %+v", doc.Content, doc.Structure)
	}
}

func TestJSONExportReturnsTheNormInOurShape(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnNormJSON))

	client.GetJSON("/api/v1/bcn/laws/1000001/export/json").
		AssertOK().
		AssertJSONPath("data.id", 1000001).
		AssertJSONPath("data.title", "LEY DE PRUEBA").
		AssertJSONPath("data.agencies.0", "MINISTERIO DE PRUEBA").
		AssertJSONPath("data.publishedOn", "2026-11-27").
		AssertJSONPath("data.versionDate", "2027-01-02").
		AssertJSONPath("data.repealed", false)

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "/servicio/test-normJson/") && strings.Contains(req.URL, "idNorma=1000001") &&
			!strings.Contains(req.URL, "idVersion") && !strings.Contains(req.URL, "tipoVersion")
	})
}

func TestJSONExportSendsTheVersionOptionsToBCN(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnNormJSON))

	client.GetJSON("/api/v1/bcn/laws/1000001/export/json?version=2017-11-03").AssertOK()
	client.GetJSON("/api/v1/bcn/laws/1000001/export/json?original=true").AssertOK()

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "idVersion=2017-11-03")
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "tipoVersion=0")
	})
}

func TestJSONExportRejectsBadOptionsWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.GetJSON("/api/v1/bcn/laws/1000001/export/json?version=not-a-date").AssertBadRequest()
	client.GetJSON("/api/v1/bcn/laws/1000001/export/json?original=maybe").AssertBadRequest()
	client.GetJSON("/api/v1/bcn/laws/1000001/export/json?version=2017-02-30").AssertBadRequest()
	client.GetJSON("/api/v1/bcn/laws/1000001/export/json?version=2017-11-03&original=true").AssertBadRequest()
	client.GetJSON("/api/v1/bcn/laws/0/export/json").AssertNotFound()

	fake.AssertNothingSent()
}

// BCN answers an unknown norm with HTTP 500 and a plain sentence instead of JSON.
func TestJSONExportReturnsNotFoundForAnUnknownNorm(t *testing.T) {
	client, bcn := newBCNClient(t)
	bcn.Respond("bcn.cl/*", httpclienttest.Text("El id de la Norma proporcionado (999999999) no se encuentra en nuestra Base de Datos.").
		WithStatus(500).WithHeader("Content-Type", "application/json; charset=utf-8"))

	client.GetJSON("/api/v1/bcn/laws/999999999/export/json").
		AssertNotFound().
		AssertDontSee("Base de Datos")
	client.AssertNothingReported()
}

func TestJSONExportReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.GetJSON("/api/v1/bcn/laws/1000001/export/json").AssertStatus(503)
}

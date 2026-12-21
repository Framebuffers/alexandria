package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	"github.com/framebuffers/alexandria/bcn"
)

func TestXMLExportSendsBCNsXMLUnchanged(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnNormXML))

	client.Get("/api/v1/bcn/laws/1000001/export/xml").
		AssertOK().
		AssertHeader("Content-Type", "application/xml; charset=utf-8").
		AssertSee(`normaId="1000001"`).
		AssertSee("Artículo 1.- Texto de")

	// Clean text is the default: BCN's own default mixes the margin notes into the sentences.
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "/servicio/test-normXml/") && strings.Contains(req.URL, "idNorma=1000001") &&
			strings.Contains(req.URL, "conNotas=False") && !strings.Contains(req.URL, "esquemaTipo")
	})
}

func TestXMLExportSendsTheOptionsToBCN(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnNormXML))

	client.Get("/api/v1/bcn/laws/1000001/export/xml?notes=inline").AssertOK()
	client.Get("/api/v1/bcn/laws/1000001/export/xml?version=2017-11-03").AssertOK()
	client.Get("/api/v1/bcn/laws/1000001/export/xml?original=true").AssertOK()

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "esquemaTipo=cNotas") && !strings.Contains(req.URL, "conNotas")
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool { return strings.Contains(req.URL, "idVersion=2017-11-03") })
	fake.AssertSent(func(req *httpclienttest.Request) bool { return strings.Contains(req.URL, "tipoVersion=0") })
}

func TestXMLExportRejectsBadOptionsWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/1000001/export/xml?version=not-a-date").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/1000001/export/xml?version=2017-02-30").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/1000001/export/xml?original=maybe").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/1000001/export/xml?notes=mixed").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/1000001/export/xml?version=2017-11-03&original=true").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/0/export/xml").AssertNotFound()

	fake.AssertNothingSent()
}

// BCN answers 200 with an empty body for a norm that does not exist.
func TestXMLExportReturnsNotFoundForAnEmptyBody(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(""))

	client.Get("/api/v1/bcn/laws/999999999/export/xml").AssertNotFound()
}

func TestXMLExportReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/1000001/export/xml").AssertStatus(503)
}

// A failure on BCN's side is a 503 with nothing from BCN in it. The real error goes to our reports.
func TestBCNFailuresAreReportedButNotSent(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("Traceback in /usr/local/lib/python2.7/conexion.py").WithStatus(500))

	client.Get("/api/v1/bcn/laws/1000001/export/xml").
		AssertStatus(503).
		AssertHeader("Retry-After", "30").
		AssertDontSee("Traceback").
		AssertDontSee("python")

	client.AssertReported(bcn.ErrUnavailable)
}

// A norm BCN does not hold is not a failure, so nothing is reported.
func TestAnUnknownNormIsNotReported(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(""))

	client.Get("/api/v1/bcn/laws/999999999/export/xml").AssertNotFound()

	client.AssertNothingReported()
}

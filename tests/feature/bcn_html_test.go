package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	"github.com/framebuffers/alexandria/tests"
)

// Made-up text in the shape of the HTML export service: all of it sits in nested elements.
const bcnHTML = `<html xmlns="http://www.w3.org/1999/xhtml">
<head><title>LEY DE PRUEBA</title></head>
<body><div><p>Artículo 1º.- Texto de prueba.</p></div></body>
</html>`

func TestHTMLExportReturnsBCNsPageUnchanged(t *testing.T) {
	client, bcn := newBCNClient(t)
	bcn.Respond("bcn.cl/*", httpclienttest.Text(bcnHTML))

	client.Get("/api/v1/bcn/laws/1000001/export/html").
		AssertOK().
		AssertHeader("Content-Type", "text/html; charset=utf-8").
		AssertHeader("Content-Security-Policy", "sandbox").
		AssertSee(bcnHTML)

	bcn.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "/servicio/test-normHtml/") && strings.Contains(req.URL, "idNorma=1000001")
	})
}

func TestHTMLExportReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, bcn := newBCNClient(t)
	bcn.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/1000001/export/html").AssertStatus(503)
}

// BCN answers an unknown norm with HTTP 500 and the body "Error" (seen once, 2026-12-11).
func TestHTMLExportReturnsNotFoundForAnUnknownNorm(t *testing.T) {
	client, bcn := newBCNClient(t)
	bcn.Respond("bcn.cl/*", httpclienttest.Text("Error").WithStatus(500))

	client.Get("/api/v1/bcn/laws/999999999/export/html").AssertNotFound()
}

func TestHTMLExportRejectsAnIDThatIsNotPositive(t *testing.T) {
	client := tests.New(t)

	for _, id := range []string{"0", "-5", "abc"} {
		client.Get("/api/v1/bcn/laws/" + id + "/export/html").AssertNotFound()
	}
}

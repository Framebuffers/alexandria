package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	"github.com/framebuffers/alexandria/tests"
)

func TestPDFExportSendsTheFileAsADownload(t *testing.T) {
	client, bcn := newBCNClient(t)
	bcn.Respond("bcn.cl/*", httpclienttest.Text("%PDF-1.4 fake").WithHeader("Content-Type", "application/pdf"))

	client.Get("/api/v1/bcn/laws/1000001/export/pdf").
		AssertOK().
		AssertHeader("Content-Type", "application/pdf").
		AssertSee("%PDF-1.4")

	// The ID must reach BCN as digits, not as a converted character.
	bcn.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "/servicio/test-normPdf/") && strings.Contains(req.URL, "idNorma=1000001")
	})
}

func TestPDFExportRejectsAnIDThatIsNotANumber(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/v1/bcn/laws/abc/export/pdf").AssertNotFound()
}

// For an unknown norm BCN answers 200, labelled as a PDF, with a Python traceback as the body.
func TestPDFExportDoesNotPassOnABodyThatIsNotAPDF(t *testing.T) {
	client, bcn := newBCNClient(t)
	bcn.Respond("bcn.cl/*", httpclienttest.Text("Traceback (most recent call last):\n  File \"/srv/example/module.py\", line 1").
		WithHeader("Content-Type", "application/pdf"))

	client.Get("/api/v1/bcn/laws/999999999/export/pdf").
		AssertNotFound().
		AssertDontSee("Traceback").
		AssertDontSee("python")
}

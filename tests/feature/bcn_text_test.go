package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	"github.com/framebuffers/alexandria/bcn"
)

func TestTextKeepsTheLawAndDropsBCNsNotes(t *testing.T) {
	// Made-up text with the markup of the norm JSON service.
	doc := bcn.NormDocument{Content: []bcn.ContentNode{{
		HTML: `<div><div class="p">&nbsp; &nbsp;  Art&#xED;culo 1.- El <span class="n" id="n_0"><a href="x">Ley 1<br>Art. 2</a></span>Ministerio</div>` +
			`<br><br><div class="p">de <a href="y">prueba</a>.<div class="n rnp"><a href="#np1">NOTA</a></div></div>` +
			`<div class="np" id="np1">NOTA <br> Una nota al pie.</div></div>`,
		Children: []bcn.ContentNode{{HTML: `<div class="p">hijo</div>`}},
	}}}

	got, err := doc.Text()

	want := "Artículo 1.- El Ministerio\n\nde prueba.\n\nhijo\n"
	if err != nil || got != want {
		t.Errorf("got %q, want %q (%v)", got, want, err)
	}
}

func TestALawIsServedAsPlainText(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnNormJSON))

	client.GetJSON("/api/v1/bcn/laws/1000001").
		AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertSee("Texto de prueba.").
		AssertSee("hijo").
		AssertDontSee("<div>").
		AssertDontSee("MINISTERIO DE PRUEBA")

	client.GetJSON("/api/v1/bcn/laws/1000001?version=not-a-date").AssertBadRequest()
}

package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/catalog"
	"github.com/framebuffers/alexandria/models"
)

const catalogURL = "/api/v1/catalog/norms"

func TestWhatASearchReturnsCanBeFoundInTheCatalogueWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))
	client.GetJSON(guardedURL).AssertOK()
	client.GetJSON(guardedURL).AssertOK()
	client.AssertDatabaseCount("catalog_norms", 1)

	client.GetJSON(catalogURL+"?q=prueba+n%C3%BAmero").
		AssertOK().
		AssertJSONPath("data.0.id", 1000001).
		AssertJSONPath("data.0.number", "Ley-99001").
		AssertJSONPath("meta.source", "Ley Chile - Biblioteca del Congreso Nacional").
		AssertSee("retrievedAt")
	client.GetJSON(catalogURL+"?q=ley-99001").AssertJSONPath("data.0.id", 1000001)
	client.GetJSON(catalogURL + "?q=%25").AssertDontSee("1000001")
	client.GetJSON(catalogURL + "?limit=many").AssertBadRequest()

	// Two searches, and the catalogue added nothing to the count.
	client.AssertDatabaseCount("credential_usage", 2)
}

func TestAFetchedLawIsRememberedForItsOwnerOnly(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnNormJSON))
	client.GetJSON("/api/v1/bcn/laws/1000001").AssertOK()

	client.GetJSON(catalogURL).AssertJSONPath("data.0.title", "LEY DE PRUEBA").AssertDontSee("Texto de prueba")

	_, other, _ := issueFor(t, client, nil, models.ScopeCatalogRead)
	client.WithToken(other).GetJSON(catalogURL).AssertOK().AssertDontSee("LEY DE PRUEBA")
}

func TestTheCatalogueNeedsItsScope(t *testing.T) {
	client, _ := newAnonymousBCNClient(t)
	_, token, _ := issueFor(t, client, nil, models.ScopeLawsRead)

	client.GetJSON(catalogURL).AssertStatus(401)
	client.WithToken(token).GetJSON(catalogURL).AssertStatus(403)
}

// The search service writes dates with Spanish month codes. Other services do not.
func TestSearchDatesAreRewrittenLikeTheRest(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(strings.ReplaceAll(bcnSearchXML, "2026-11-27", "27-DIC-2026")))

	client.GetJSON(guardedURL).AssertJSONPath("data.0.publishedOn", "2026-12-27")
	client.GetJSON(catalogURL).AssertJSONPath("data.0.publishedOn", "2026-12-27")
}

func TestAPoorerAnswerDoesNotBlankWhatIsKnown(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))
	client.GetJSON(guardedURL).AssertOK()
	user, err := model.Query[models.CatalogNorm]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	blank := models.CatalogNorm{NormID: 1000001, Title: "UN TÍTULO NUEVO"}
	if err := catalog.Record(client.Context(), user.UserRef, []models.CatalogNorm{blank}); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(catalogURL).
		AssertJSONPath("data.0.title", "UN TÍTULO NUEVO").
		AssertJSONPath("data.0.number", "Ley-99001").
		AssertJSONPath("data.0.publishedOn", "2026-11-27")
}

func TestListsOfNormsFillTheCatalogue(t *testing.T) {
	for url, answer := range map[string]string{
		"/api/v1/bcn/laws/list/latest":  bcnLatestXML,
		"/api/v1/bcn/groups/7001/norms": bcnGroupNormsXML,
	} {
		t.Run(url, func(t *testing.T) {
			client, fake := newBCNClient(t)
			fake.Respond("bcn.cl/*", httpclienttest.Text(answer))
			client.GetJSON(url).AssertOK()

			if n, err := model.Query[models.CatalogNorm]().Count(client.Context()); err != nil || n == 0 {
				t.Error("nothing was catalogued", err)
			}
		})
	}
}

func TestTheCatalogueCanBeFiltered(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnNormJSON))
	client.GetJSON("/api/v1/bcn/laws/1000001").AssertOK()

	for query, found := range map[string]bool{
		"type=ley": true, "type=decreto": false, "type=le": false,
		"agency=prueba": true, "agency=hacienda": false,
		"subject=otra": true, "subject=%25": false,
		"from=2026-11-27&to=2026-11-27": true, "from=2026-11-28": false, "to=2026-11-26": false,
	} {
		res := client.GetJSON(catalogURL + "?" + query).AssertOK()
		if found {
			res.AssertSee("LEY DE PRUEBA")
		} else {
			res.AssertDontSee("LEY DE PRUEBA")
		}
	}
	client.GetJSON(catalogURL + "?from=yesterday").AssertBadRequest()
}

func TestOneNormOfTheCatalogueCanBeRead(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnNormJSON))
	client.GetJSON("/api/v1/bcn/laws/1000001").AssertOK()

	client.GetJSON(catalogURL+"/1000001").
		AssertOK().
		AssertJSONPath("data.type", "Ley").
		AssertJSONPath("data.agencies.0", "MINISTERIO DE PRUEBA").
		AssertJSONPath("data.subjects.1", "Otra")
	client.GetJSON(catalogURL + "/2").AssertNotFound()

	_, other, _ := issueFor(t, client, nil, models.ScopeCatalogRead)
	client.WithToken(other).GetJSON(catalogURL + "/1000001").AssertNotFound()
}

func TestWhetherANormStillAppliesComesOnlyFromFetchingIt(t *testing.T) {
	client, fake := newBCNClient(t)
	ending := strings.Replace(bcnNormJSON, `"fin_vigencia": ""`, `"fin_vigencia": "2027-03-14"`, 1)
	// BCN's answers to the four requests below, in order.
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(bcnSearchXML),
		httpclienttest.Text(ending),
		httpclienttest.Text(bcnSearchXML),
		httpclienttest.Text(bcnNormJSON),
	))
	client.GetJSON(guardedURL).AssertOK()
	// Unknown is null, never false.
	client.GetJSON(catalogURL+"/1000001").AssertJSONPath("data.repealed", nil).AssertJSONPath("data.statusRetrievedAt", nil)

	client.GetJSON("/api/v1/bcn/laws/1000001").AssertOK()
	client.GetJSON(catalogURL+"/1000001").
		AssertJSONPath("data.repealed", false).
		AssertJSONPath("data.validUntil", "2027-03-14")

	// A search says nothing about either, so they stay.
	client.GetJSON(guardedURL).AssertOK()
	client.GetJSON(catalogURL+"/1000001").AssertJSONPath("data.validUntil", "2027-03-14")

	// Fetching again clears an end BCN no longer gives.
	client.GetJSON("/api/v1/bcn/laws/1000001").AssertOK()
	client.GetJSON(catalogURL+"/1000001").AssertJSONPath("data.validUntil", "")
}

package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"

	"github.com/framebuffers/alexandria/handlers/bcn/list"
)

// idsXML builds the norm IDs service's answer: a root with the page, the total and the page size in
// effect, then one <i> per norm ID.
func idsXML(page, total, size int, ids ...int) string {
	var items strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&items, "<i>%d</i>", id)
	}
	return fmt.Sprintf(`<Normas pagina="%d" total="%d" cantidad="%d">%s</Normas>`, page, total, size, items.String())
}

// fastRetries keeps the wait between attempts out of the test run.
func fastRetries(t *testing.T) {
	old := list.RetryDelays
	list.RetryDelays = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { list.RetryDelays = old })
}

func sentQuery(req *httpclienttest.Request) url.Values {
	u, _ := url.Parse(req.URL)
	return u.Query()
}

func TestListAllReturnsEveryNormWhenPageAndPerPageAreBlank(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(idsXML(1, 3, 1, 11)),
		httpclienttest.Text(idsXML(1, 3, 1003, 11, 12, 13)),
	))

	client.GetJSON("/api/v1/bcn/laws/list/all").
		AssertOK().
		AssertJSONCount("data", 3).
		AssertJSONPath("data.0", 11).
		AssertJSONPath("data.2", 13).
		AssertJSONPath("meta.page", 1).
		AssertJSONPath("meta.perPage", 1003).
		AssertJSONPath("meta.total", 3)

	// One ID to learn the total, then the total plus the slack for norms added in between.
	fake.AssertSentCount(2)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return strings.Contains(req.URL, "/servicio/test-normIds/") && q.Get("cantidad") == "1" && q.Get("pagina") == "1"
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("cantidad") == "1003" })
}

func TestListAllTreatsZeroAsBlank(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(idsXML(1, 1, 1, 11)),
		httpclienttest.Text(idsXML(1, 1, 1001, 11)),
	))

	client.GetJSON("/api/v1/bcn/laws/list/all?page=0&perPage=0").AssertOK().AssertJSONCount("data", 1)

	fake.AssertSentCount(2)
}

func TestListAllSendsOnlyWhatTheCallerAsked(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(idsXML(2, 418482, 5, 21, 22, 23, 24, 25)))

	client.GetJSON("/api/v1/bcn/laws/list/all?page=2&perPage=5").
		AssertOK().
		AssertJSONCount("data", 5).
		AssertJSONPath("meta.page", 2).
		AssertJSONPath("meta.perPage", 5).
		AssertJSONPath("meta.total", 418482).
		AssertHeaderMissing("X-Bcn-Notice").
		AssertJSONMissingPath("meta.notice")

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("pagina") == "2" && q.Get("cantidad") == "5" && q.Get("tipo_norma") == ""
	})
}

func TestListAllLeavesBCNsDefaultsWhenOnlyOneOfPageAndPerPageIsGiven(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(idsXML(3, 418482, 100, 31)))

	client.GetJSON("/api/v1/bcn/laws/list/all?page=3").AssertOK()

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("pagina") == "3" && q.Get("cantidad") == ""
	})
}

func TestListAllFiltersByType(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(idsXML(1, 78, 5, 41, 42)))

	client.GetJSON("/api/v1/bcn/laws/list/all?type=Lei&perPage=5").AssertOK().AssertJSONPath("meta.total", 78)

	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("tipo_norma") == "Lei" })
}

// QueryInto would drop these values and keep zero, which here means "everything".
func TestListAllRejectsInvalidParamsWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/list/all?perPage=-1").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/all?perPage=abc").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/all?page=-1&perPage=5").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/all?page=abc&perPage=5").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/all?page=1.5").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/all?type=" + strings.Repeat("x", 101)).AssertBadRequest()

	fake.AssertNothingSent()
}

func TestListAllReturnsNoContentForAnUnknownTypeAfterOneRequest(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(idsXML(1, 0, 1)))

	client.Get("/api/v1/bcn/laws/list/all?type=Xyzzy").AssertNoContent()

	fake.AssertSentCount(1)
}

func TestListAllReturnsNoContentPastTheLastPage(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(idsXML(99, 78, 5)))

	client.Get("/api/v1/bcn/laws/list/all?type=Lei&page=99&perPage=5").AssertNoContent()

	fake.AssertSentCount(1)
}

func TestListAllReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/list/all").AssertStatus(503)
	client.Get("/api/v1/bcn/laws/list/all?perPage=5").AssertStatus(503)
}

// An empty list with no type filter cannot be real: BCN holds hundreds of thousands of norms.
func TestListAllReturnsUnavailableForAnEmptyUnfilteredList(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(idsXML(1, 0, 1)))

	client.Get("/api/v1/bcn/laws/list/all").AssertStatus(503)
	client.Get("/api/v1/bcn/laws/list/all?perPage=5").AssertStatus(503)
}

func TestListAllReturnsUnavailableWhenBCNsTotalContradictsAnEmptyPage(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(idsXML(1, 78, 5)))

	client.Get("/api/v1/bcn/laws/list/all?type=Lei&perPage=5").AssertStatus(503)
	client.Get("/api/v1/bcn/laws/list/all?type=Lei&page=2&perPage=5").AssertStatus(503)
}

func TestListAllReturnsUnavailableWhenTheFullFetchComesBackEmpty(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(idsXML(1, 78, 1, 41)),
		httpclienttest.Text(idsXML(1, 78, 1078)),
	))

	client.Get("/api/v1/bcn/laws/list/all?type=Lei").AssertStatus(503)

	fake.AssertSentCount(2)
}

func TestListAllReturnsUnavailableWhenTheProbeHasATotalButNoItems(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(idsXML(1, 78, 1)))

	client.Get("/api/v1/bcn/laws/list/all?type=Lei").AssertStatus(503)

	fake.AssertSentCount(1)
}

func TestListAllReturnsUnavailableForAnEmptyBody(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(""))

	client.Get("/api/v1/bcn/laws/list/all?perPage=5").AssertStatus(503)
}

func TestListAllReturnsUnavailableForABodyThatIsNotXMLOfAList(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/laws/list/all?perPage=5").AssertStatus(503)
}

func TestListAllRetriesAShortListAndReturnsItWithoutANoticeOnceComplete(t *testing.T) {
	fastRetries(t)
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(idsXML(1, 3, 1, 11)),            // probe
		httpclienttest.Text(idsXML(1, 5, 1003, 11, 12, 13)), // 5 norms exist now, 3 listed
		httpclienttest.Text(idsXML(1, 5, 1005, 11, 12, 13, 14, 15)),
	))

	client.GetJSON("/api/v1/bcn/laws/list/all").
		AssertOK().
		AssertJSONCount("data", 5).
		AssertJSONPath("meta.total", 5).
		AssertHeaderMissing("X-Bcn-Notice").
		AssertJSONMissingPath("meta.notice")

	// The retry uses the total from the short answer, not the probe's.
	fake.AssertSentCount(3)
	fake.AssertSent(func(req *httpclienttest.Request) bool { return sentQuery(req).Get("cantidad") == "1005" })
}

func TestListAllReturnsWhatItHasWithANoticeWhenEveryAttemptIsShort(t *testing.T) {
	fastRetries(t)
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(idsXML(1, 3, 1, 11)),
		httpclienttest.Text(idsXML(1, 5, 1003, 11, 12)),
		httpclienttest.Text(idsXML(1, 6, 1005, 11, 12, 13)),
		httpclienttest.Text(idsXML(1, 7, 1006, 11, 12)),
	))

	client.GetJSON("/api/v1/bcn/laws/list/all").
		AssertOK().
		AssertJSONCount("data", 3).
		AssertJSONPath("meta.total", 6).
		AssertHeader("X-Bcn-Notice", "incomplete-list").
		AssertJSONPath("meta.notice.code", "incomplete-list").
		AssertJSONPath("meta.notice.detail", "BCN listed 3 of 6 norms after 3 attempts")

	fake.AssertSentCount(4)
}

func TestListAllKeepsWhatItHasWhenARetryFails(t *testing.T) {
	fastRetries(t)
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.NewSequence(
		httpclienttest.Text(idsXML(1, 3, 1, 11)),
		httpclienttest.Text(idsXML(1, 5, 1003, 11, 12, 13)),
		httpclienttest.Status(500),
	))

	client.GetJSON("/api/v1/bcn/laws/list/all").
		AssertOK().
		AssertJSONCount("data", 3).
		AssertHeader("X-Bcn-Notice", "incomplete-list").
		AssertJSONPath("meta.notice.detail", "BCN listed 3 of 5 norms after 1 attempts")

	fake.AssertSentCount(3)
}

func TestListAllDoesNotRetryAPagedRequest(t *testing.T) {
	fastRetries(t)
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(idsXML(1, 418482, 2, 11, 12)))

	client.GetJSON("/api/v1/bcn/laws/list/all?perPage=2").AssertOK().AssertHeaderMissing("X-Bcn-Notice").
		AssertJSONMissingPath("meta.notice")

	fake.AssertSentCount(1)
}

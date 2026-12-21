package feature_test

// Note on real references: the norm IDs, law numbers and bill numbers here identify public
// records, cited to document how BCN's API behaves. No BCN text is reproduced. Source:
// Biblioteca del Congreso Nacional de Chile, Ley Chile (CC BY-NC-ND 4.0).

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

// Invented IDs in the shape of the changes service.
const bcnChangedXML = `<Ids><Id>1000019</Id><Id>1000020</Id><Id>1000021</Id><Id>1000022</Id></Ids>`

func TestListByDateRangeReturnsTheChangedIDs(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnChangedXML))

	client.GetJSON("/api/v1/bcn/laws/list/byDateRange?from=2026-12-09&to=2026-12-10").
		AssertOK().
		AssertJSONCount("data", 4).
		AssertJSONPath("data.0", 1000019).
		AssertJSONPath("data.3", 1000022)

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("desde") == "2026-12-09" && q.Get("hasta") == "2026-12-10"
	})
}

func TestListByDateRangeLeavesBCNsDefaultsForABlankDate(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnChangedXML))

	client.GetJSON("/api/v1/bcn/laws/list/byDateRange").AssertOK()
	client.GetJSON("/api/v1/bcn/laws/list/byDateRange?from=2026-12-09").AssertOK()
	client.GetJSON("/api/v1/bcn/laws/list/byDateRange?to=2026-12-10").AssertOK()

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("desde") == "" && q.Get("hasta") == ""
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("desde") == "2026-12-09" && q.Get("hasta") == ""
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		q := sentQuery(req)
		return q.Get("desde") == "" && q.Get("hasta") == "2026-12-10"
	})
}

func TestListByDateRangeAcceptsASingleDay(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnChangedXML))

	client.GetJSON("/api/v1/bcn/laws/list/byDateRange?from=2026-12-09&to=2026-12-09").AssertOK()
}

// QueryInto would drop an invalid date and keep blank, which BCN answers with yesterday and today.
func TestListByDateRangeRejectsInvalidDatesWithoutCallingBCN(t *testing.T) {
	client, fake := newBCNClient(t)

	client.Get("/api/v1/bcn/laws/list/byDateRange?from=abc").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/byDateRange?to=2026-02-30").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/byDateRange?from=09-12-2026").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/byDateRange?from=2026-1-5").AssertBadRequest()
	client.Get("/api/v1/bcn/laws/list/byDateRange?from=2026-12-10&to=2026-12-09").AssertBadRequest()

	fake.AssertNothingSent()
}

func TestListByDateRangeReturnsNoContentForARangeWithNoChanges(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Ids></Ids>`))

	client.Get("/api/v1/bcn/laws/list/byDateRange?from=2026-12-12&to=2026-12-13").AssertNoContent()
}

// BCN ends every answer with the ID 216948, which is not a change. A range with nothing in it
// (1900, 2030, 2031 and a quiet weekend were tried) comes back as that ID alone.
func TestListByDateRangeTreatsBCNsTrailingIDAloneAsNoChanges(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Ids><Id>216948</Id></Ids>`))

	client.Get("/api/v1/bcn/laws/list/byDateRange?from=2026-12-12&to=2026-12-13").AssertNoContent()
}

func TestListByDateRangeDropsBCNsTrailingID(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Ids><Id>1000019</Id><Id>1000020</Id><Id>216948</Id></Ids>`))

	client.GetJSON("/api/v1/bcn/laws/list/byDateRange?from=2026-12-09&to=2026-12-10").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.1", 1000020)
}

// On a day when that norm really changed (2025-10-14) BCN listed it twice: at its own place and last.
func TestListByDateRangeKeepsTheRealChangeOfTheTrailingID(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Ids><Id>1000023</Id><Id>216948</Id><Id>1000024</Id><Id>216948</Id></Ids>`))

	client.GetJSON("/api/v1/bcn/laws/list/byDateRange?from=2025-10-14&to=2025-10-14").
		AssertOK().
		AssertJSONCount("data", 3).
		AssertJSONPath("data.1", 216948)
}

func TestListByDateRangeKeepsTheRealChangeWhenItIsTheOnlyOne(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Ids><Id>216948</Id><Id>216948</Id></Ids>`))

	client.GetJSON("/api/v1/bcn/laws/list/byDateRange?from=2025-10-14&to=2025-10-14").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0", 216948)
}

// Only the last ID is BCN's trailer: the same ID anywhere else is left alone.
func TestListByDateRangeKeepsThatIDWhenItIsNotLast(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text(`<Ids><Id>216948</Id><Id>1000019</Id></Ids>`))

	client.GetJSON("/api/v1/bcn/laws/list/byDateRange?from=2026-12-09&to=2026-12-10").
		AssertOK().
		AssertJSONCount("data", 2)
}

func TestListByDateRangeReturnsUnavailableWhenBCNFails(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Status(500))

	client.Get("/api/v1/bcn/laws/list/byDateRange").AssertStatus(503)
}

func TestListByDateRangeReturnsUnavailableForABodyThatIsNotAList(t *testing.T) {
	client, fake := newBCNClient(t)
	fake.Respond("bcn.cl/*", httpclienttest.Text("<html>Maintenance</html>"))

	client.Get("/api/v1/bcn/laws/list/byDateRange").AssertStatus(503)
}

package list

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
	"github.com/framebuffers/alexandria/models"
)

/*
LatestRequest holds the query string of GET /api/v1/bcn/laws/list/latest.

NOTE: A blank Limit is not sent, so BCN's default (10) applies.
*/
type LatestRequest struct {
	Limit int `json:"limit"` // maps to cantidad
}

func (f *LatestRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Limit, rule.Min(0)),
	)
}

/*
latestLaw is what callers get.

BCN's TEXTO is left out, as the latest norms service sends only the opening of each law,
which would read as the whole text.
*/
type latestLaw struct {
	ID            int      `json:"id"`
	Number        string   `json:"number"`
	Title         string   `json:"title"`
	PublishedOn   string   `json:"publishedOn,omitempty"`
	PromulgatedOn string   `json:"promulgatedOn,omitempty"`
	VersionDate   string   `json:"versionDate,omitempty"`
	Agencies      []string `json:"agencies"`
}

// Latest serves BCN's latest norms service.
func Latest(r *web.Request) *web.Response {
	var req LatestRequest
	if err := r.QueryInto(&req); err != nil {
		return web.Fail(err)
	}

	/*
		BCN has inconsistent behaviour when it comes to handling invalid params.
		If an invalid parameter is passed, it returns the default result of the 10 last entries.

		Whenever an invalid parameter is passed to r.QueryInto(), it sets the param value as 0.
		Because the BCN API handles errors this way, it masks errors as valid values. e.g. if
		`?limit=xd` is passed, even if the specs say it should be an int, it returns the latest 10
		items instead.

		This check compares what the caller sent, with what Laravel's QueryInto got:
			- `?limit=5`: 		it's a raw "5", equals kept "5", so it passes.
			- `?limit=xd`: 		kept value is 0, "xd" != 0, throws 400.
			- `?limit=0`: 		raw "0" equals 0, so it passes as asking for the default behaviour.
			- (a blank value): 	skips the check.

	*/
	if v := r.URL.Query().Get("limit"); v != "" && v != strconv.Itoa(req.Limit) {
		return web.Abort(http.StatusBadRequest)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	norms, err := client.GetLatest(r, req.Limit)
	if err != nil {
		return fail.Client(r, err)
	}

	/*
		An empty value means that there's no items inside the BCN DB--which is wrong, since there's
		hundreds of thousands of items at the time of development (2026-12); so this is an error.
	*/
	if len(norms.Norms) == 0 {
		return fail.Contradiction(r, "an empty list of the latest laws")
	}

	laws := make([]latestLaw, 0, len(norms.Norms))
	found := make([]models.CatalogNorm, 0, len(norms.Norms))
	for _, n := range norms.Norms {
		law := toLatestLaw(n)
		laws = append(laws, law)
		norm := models.CatalogNorm{
			NormID: int64(law.ID), Number: law.Number, Title: law.Title, PublishedOn: law.PublishedOn,
		}
		norm.Agencies.V = law.Agencies
		if len(n.Numbers) > 0 {
			norm.Type = n.Numbers[0].Description
		}
		found = append(found, norm)
	}
	apitoken.Remember(r, found...)
	return web.JSON(map[string]any{"data": laws})
}

func toLatestLaw(n bcn.Norm) latestLaw {
	law := latestLaw{
		ID:            n.ID,
		Title:         n.Title,
		PublishedOn:   dateOnly(n.PublicationDate),
		PromulgatedOn: dateOnly(n.PromulgationDate),
		VersionDate:   dateOnly(n.VersionDate),
		Agencies:      n.Agencies,
	}
	if len(n.Numbers) > 0 {
		law.Number = n.Numbers[0].Compound
	}
	if law.Agencies == nil {
		law.Agencies = []string{}
	}
	return law
}

func dateOnly(d bcn.Date) string {
	if d.IsZero() {
		return ""
	}
	return d.Format(time.DateOnly)
}

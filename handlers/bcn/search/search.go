package search

import (
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
	"github.com/framebuffers/alexandria/models"
)

// Request holds the query string of GET /api/v1/bcn/laws, in our own English names.
// Index maps it to BCN's parameters (cadena, cantidad).
type Request struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Query, rule.Required, rule.Max(200)),
		rule.Field(&f.Limit, rule.Min(1), rule.Max(100)),
	)
}

// lawResponse is what callers get. It is not bcn.SearchResult, so a change in
// BCN's XML does not change our API.
type lawResponse struct {
	ID            int    `json:"id"`
	Number        string `json:"number"`
	Title         string `json:"title"`
	PublishedOn   string `json:"publishedOn"`
	EffectiveFrom string `json:"effectiveFrom,omitempty"`
	URL           string `json:"url"`
}

func Index(r *web.Request) *web.Response {
	req := Request{Limit: 20}
	if err := r.QueryInto(&req); err != nil {
		return web.Fail(err)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	results, err := client.Search(r, req.Query, req.Limit)
	if err != nil {
		// Never pass err on: it is built not to hold the key, but callers don't need it.
		return fail.Client(r, err)
	}

	laws := make([]lawResponse, 0, len(results))
	found := make([]models.CatalogNorm, 0, len(results))
	for _, result := range results {
		law := toResponse(result)
		laws = append(laws, law)
		norm := models.CatalogNorm{
			NormID: int64(law.ID), Number: law.Number, Title: law.Title, PublishedOn: law.PublishedOn,
		}
		if len(result.Numbers) > 0 {
			norm.Type = result.Numbers[0].Description
		}
		found = append(found, norm)
	}
	apitoken.Remember(r, found...)
	return web.JSON(map[string]any{"data": laws})
}

func toResponse(r bcn.SearchResult) lawResponse {
	law := lawResponse{
		ID:          r.ID,
		Title:       r.Title,
		PublishedOn: isoDate(r.PublicationDate),
		URL:         r.URL,
	}
	if len(r.Numbers) > 0 {
		law.Number = r.Numbers[0].Compound
	}
	if !r.EffectiveFrom.IsZero() {
		law.EffectiveFrom = r.EffectiveFrom.Format(time.DateOnly)
	}
	return law
}

// isoDate rewrites a date in BCN's forms, such as "09-DIC-2023", as "2023-12-09". An unknown form is
// passed on as it came, so that one odd date does not fail a whole search.
func isoDate(text string) string {
	var date bcn.Date
	if date.UnmarshalText([]byte(text)) != nil || date.IsZero() {
		return text
	}
	return date.Format(time.DateOnly)
}

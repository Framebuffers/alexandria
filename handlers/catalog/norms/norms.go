// Package norms searches the caller's own catalogue. It never calls BCN.
package norms

import (
	"net/http"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/catalog"
	"github.com/framebuffers/alexandria/handlers/apitoken"
)

// Request holds the query string of GET /api/v1/catalog/norms.
type Request struct {
	Q       string `json:"q"`
	Type    string `json:"type"`
	Agency  string `json:"agency"`
	Subject string `json:"subject"`
	From    string `json:"from"`
	To      string `json:"to"`
	Limit   int    `json:"limit"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Q, rule.Max(200)),
		rule.Field(&f.Type, rule.Max(100)),
		rule.Field(&f.Agency, rule.Max(200)),
		rule.Field(&f.Subject, rule.Max(200)),
		rule.Field(&f.From, rule.Date),
		rule.Field(&f.To, rule.Date),
		rule.Field(&f.Limit, rule.Min(1), rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	req := Request{Limit: 20}
	if err := r.QueryInto(&req); err != nil {
		return web.Fail(err)
	}
	// QueryInto drops an invalid optional value instead of failing, so compare with what was sent.
	query := r.URL.Query()
	kept := map[string]string{"limit": strconv.Itoa(req.Limit), "from": req.From, "to": req.To}
	for name, value := range kept {
		if sent := query.Get(name); sent != "" && sent != value {
			return web.Abort(http.StatusBadRequest)
		}
	}

	userRef, ok := apitoken.Owner(r)
	if !ok {
		return web.Abort(http.StatusUnauthorized)
	}
	found, err := catalog.Search(r, userRef, catalog.Filters{
		Text: req.Q, Type: req.Type, Agency: req.Agency, Subject: req.Subject, From: req.From, To: req.To,
	}, req.Limit)
	if err != nil {
		return web.Fail(err)
	}
	return answer(found)
}

// Show sends one norm of the catalogue. A norm the caller never retrieved is a 404.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	userRef, ok := apitoken.Owner(r)
	if !ok {
		return web.Abort(http.StatusUnauthorized)
	}
	norm, err := catalog.Find(r, userRef, id)
	if err != nil {
		return web.Fail(err)
	}
	if norm == nil {
		return web.Abort(http.StatusNotFound)
	}
	return answer(norm)
}

// answer cites the source, which reuse of BCN's data has to do. Each norm carries its own date.
func answer(data any) *web.Response {
	return web.JSON(map[string]any{
		"data": data,
		"meta": map[string]string{"source": apitoken.Source},
	})
}

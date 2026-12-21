package list

import (
	"net/http"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

// DateRangeRequest holds the query string of GET /api/v1/bcn/laws/list/byDateRange, as YYYY-MM-DD.
// A blank date is not sent, so BCN uses yesterday for From and today for To.
type DateRangeRequest struct {
	From string `json:"from"` // maps to desde
	To   string `json:"to"`   // maps to hasta
}

func (f *DateRangeRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.From, rule.Date),
		rule.Field(&f.To, rule.Date),
	)
}

// ByDateRange serves BCN's changes service: the IDs of norms that are new or changed in a range.
func ByDateRange(r *web.Request) *web.Response {
	var req DateRangeRequest
	if err := r.QueryInto(&req); err != nil {
		return web.Fail(err)
	}
	// QueryInto drops an invalid optional value and keeps blank, which would silently
	// become BCN's default of yesterday or today.
	query := r.URL.Query()
	if v := query.Get("from"); v != "" && v != req.From {
		return web.Abort(http.StatusBadRequest)
	}
	if v := query.Get("to"); v != "" && v != req.To {
		return web.Abort(http.StatusBadRequest)
	}
	if req.From != "" && req.To != "" {
		from, errFrom := time.Parse(time.DateOnly, req.From)
		to, errTo := time.Parse(time.DateOnly, req.To)
		if errFrom != nil || errTo != nil || from.After(to) {
			return web.Abort(http.StatusBadRequest)
		}
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	ids, err := client.ListChanges(r, req.From, req.To)
	if err != nil {
		return fail.Client(r, err)
	}
	if len(ids) == 0 {
		return web.NoContent()
	}
	return web.JSON(map[string]any{"data": ids})
}

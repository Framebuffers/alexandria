package list

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
	"github.com/framebuffers/alexandria/handlers/bcn/notice"
)

/*
allSlack is added to any request for the total amount, because each time
a new request is done, there's a chance that new laws have been uploaded.

BCN has no "return everything" option. Its default is returning 100 items.

Therefore, in order to get *everything*, two requests are done: 1. `cantidad=1` reads
the total, 2. `cantidad={the amount obtained before + this slack}`.

This is because the amount can drift in between the two requests, as new laws
can be added in the meantime, and it could miss something in the middle without
any alert about truncation.
*/
const allSlack = 1000

/*
Request holds the query string of `GET /api/v1/bcn/laws/list/all`.

Behaviour: no blank value is sent to BCN, therefore, its default applies.
Having both Page and PerPage blank, All() will return every norm inside the BCN DB.
*/
type Request struct {
	Page    int    `json:"page"`
	PerPage int    `json:"perPage"`
	Type    string `json:"type"` // maps to tipo_norma
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(0)),
		rule.Field(&f.PerPage, rule.Min(0)),
		rule.Field(&f.Type, rule.Max(100)),
	)
}

type idsResponse struct {
	Data []int `json:"data"`
	Meta struct {
		Page    int `json:"page"`
		PerPage int `json:"perPage"`
		Total   int `json:"total"`

		// Notice is set only when the list is known to be incomplete.
		Notice *notice.Notice `json:"notice,omitempty"`
	} `json:"meta"`
}

// All serves BCN's norm IDs service.
func All(r *web.Request) *web.Response {
	var req Request
	if err := r.QueryInto(&req); err != nil {
		return web.Fail(err)
	}

	/*
		The default behaviour of the BCN API is a bit unpredictable and needs special handling to avoid
		expensive requests.

		Using QueryInto drops invalid optional values and keeps zero. Because
		a zero page/perPage, as well as any typo inside the request, means geting *everything*,
		any one of these cases would start a full fetch.
	*/
	query := r.URL.Query()
	for name, kept := range map[string]int{"page": req.Page, "perPage": req.PerPage} {
		if v := query.Get(name); v != "" && v != strconv.Itoa(kept) {
			return web.Abort(http.StatusBadRequest)
		}
	}
	if t := query.Get("type"); t != "" && t != req.Type {
		return web.Abort(http.StatusBadRequest)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}
	normType := bcn.NormType(req.Type)
	perPage := req.PerPage
	everything := req.Page == 0 && perPage == 0

	if everything {
		// One ID is the cheapest way to learn the total.
		head, err := client.ListNormIDs(r, 1, 1, normType)
		if err != nil {
			return fail.Client(r, err)
		}
		if len(head.IDs) == 0 {
			if unexplainedEmpty(head, 1, req.Type) {
				return fail.Contradiction(r, "an empty list that its own total contradicts")
			}
			return web.NoContent()
		}
		perPage = head.Total + allSlack
	}

	list, err := client.ListNormIDs(r, req.Page, perPage, normType)
	if err != nil {
		return fail.Client(r, err)
	}

	/*
		A 204 deviates a bit from BCN's own spec:
		Because BCN answers back 200 even in cases where the query is, indeed, malformed or invalid,
		a couple extra checks have to be introduced (`unexplainedEmpty`). Logically, there shouldn't be
		*zero* laws available (at the time of development, there were 400k+ items available).

		A 204 tries to really narrow down everything to: "there's nothing there, and I double checked"
	*/
	if len(list.IDs) == 0 {
		if unexplainedEmpty(list, req.Page, req.Type) {
			return fail.Contradiction(r, "an empty list that its own total contradicts")
		}
		return web.NoContent()
	}

	var detail string
	if everything && len(list.IDs) < list.Total {
		list, detail = retryShortList(r, client, normType, list)
	}

	out := idsResponse{Data: list.IDs}
	out.Meta.Page = list.Page
	out.Meta.PerPage = list.PerPage
	out.Meta.Total = list.Total

	if detail == "" {
		return web.JSON(out)
	}
	n := notice.Notice{Code: notice.IncompleteList, Detail: detail}
	out.Meta.Notice = &n
	return n.Mark(web.JSON(out))
}

/*
unexplainedEmpty reports an empty page that cannot be a real answer:
  - no type filter and a total of 0, because BCN holds hundreds of thousands of norms, or
  - a total that says this page should hold norms (page 1 of a non-empty list, or any page
    that starts before the last norm).

An empty page past the end of a list, or an empty list for a type filter, is a real answer.
*/
func unexplainedEmpty(list *bcn.SearchNormID, page int, normType string) bool {
	if normType == "" && list.Total == 0 {
		return true
	}
	return list.Total > (max(page, 1)-1)*list.PerPage
}

// RetryDelays are the waits before each new attempt at a full list that came back short.
// It is a variable so tests can shorten it.
var RetryDelays = []time.Duration{5 * time.Second, 30 * time.Second}

/*
retryShortList runs when a request for everything returned fewer IDs than BCN's own total,
which means norms were added after the total was read, by more than allSlack. Each retry
asks for the newest total plus allSlack. It returns the longest list it got, and the detail of
a notice unless one attempt was complete. A failed retry, or a caller who left, ends the loop and
keeps what it has.
*/
func retryShortList(r *web.Request, client *bcn.Client, normType bcn.NormType, list *bcn.SearchNormID) (*bcn.SearchNormID, string) {
	best, latest, attempts := list, list, 1

	for _, delay := range RetryDelays {
		select {
		case <-r.Done():
			return best, incompleteWarning(best, attempts)
		case <-time.After(delay):
		}

		next, err := client.ListNormIDs(r, 0, latest.Total+allSlack, normType)
		if err != nil {
			break
		}
		attempts++
		if len(next.IDs) == 0 {
			continue
		}
		if len(next.IDs) >= next.Total {
			return next, ""
		}
		latest = next
		if len(next.IDs) > len(best.IDs) {
			best = next
		}
	}
	return best, incompleteWarning(best, attempts)
}

func incompleteWarning(list *bcn.SearchNormID, attempts int) string {
	return fmt.Sprintf("BCN listed %d of %d norms after %d attempts", len(list.IDs), list.Total, attempts)
}

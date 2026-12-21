package bills

import (
	"strings"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
	"github.com/framebuffers/alexandria/handlers/bcn/notice"
)

type alterationResponse struct {
	NormID        int      `json:"normId"`
	Name          string   `json:"name"`
	Title         string   `json:"title"`
	URL           string   `json:"url"`
	PromulgatedOn string   `json:"promulgatedOn,omitempty"`
	PublishedOn   string   `json:"publishedOn,omitempty"`
	Agencies      []string `json:"agencies"`
}

// Alterations serves BCN's bill alterations service: the norms a bill still in progress would amend, as BCN's team
// lists them by hand. An empty list is a 200 with the notice assumed-empty, not a 204: BCN answers
// the same for a bill that amends nothing, one it does not know, and one that is already law.
func Alterations(r *web.Request) *web.Response {
	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	res, err := client.ListBillAlterations(r, r.PathValue("boletin"))
	if err != nil {
		return fail.Client(r, err)
	}
	// A total that says there are norms and a list with none is a failure on BCN's side.
	if len(res.Norms) == 0 && res.Total > 0 {
		return fail.Contradiction(r, "a total of bill alterations with no norms")
	}

	norms := make([]alterationResponse, 0, len(res.Norms))
	for _, n := range res.Norms {
		agencies := make([]string, 0, len(n.Agencies))
		for _, a := range n.Agencies {
			agencies = append(agencies, strings.TrimSpace(a))
		}
		norms = append(norms, alterationResponse{
			NormID:        n.NormID,
			Name:          strings.TrimSpace(n.Name),
			Title:         strings.TrimSpace(n.Title),
			URL:           strings.TrimSpace(n.URL),
			PromulgatedOn: dateOnly(n.PromulgatedOn),
			PublishedOn:   dateOnly(n.PublishedOn),
			Agencies:      agencies,
		})
	}

	meta := map[string]any{"total": res.Total}
	body := map[string]any{"data": norms, "meta": meta}
	if len(norms) == 0 {
		n := notice.Notice{Code: notice.AssumedEmpty, Detail: "BCN lists no norms for this bill: it may amend none, may not exist, or may already be a law (see /origin)"}
		meta["notice"] = n
		return n.Mark(web.JSON(body))
	}
	return web.JSON(body)
}

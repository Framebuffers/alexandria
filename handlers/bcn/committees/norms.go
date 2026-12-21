package committees

import (
	"strings"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
	"github.com/framebuffers/alexandria/handlers/bcn/notice"
)

type normResponse struct {
	ID          int    `json:"id"`
	Label       string `json:"label"`
	PublishedOn string `json:"publishedOn"`
	Organism    string `json:"organism"`
	Subject     string `json:"subject"`
	URL         string `json:"url"`
}

// Norms serves BCN's committee norms service: the norms a committee picked, in BCN's order. A named committee with
// no norms is a 200 with an empty list and a notice, not a 204: only a notice can say it is a guess.
func Norms(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	res, err := client.GetCommitteeNorms(r, int(id))
	if err != nil {
		return fail.Client(r, err)
	}

	norms := make([]normResponse, 0, len(res.Items))
	for _, n := range res.Items {
		norms = append(norms, normResponse{
			ID:          n.ID,
			Label:       strings.TrimSpace(n.Label),
			PublishedOn: n.Published.Format("2006-01-02"),
			Organism:    strings.TrimSpace(n.Organism),
			Subject:     strings.TrimSpace(n.Subject),
			URL:         n.URL,
		})
	}
	body := map[string]any{"data": map[string]any{"committee": strings.TrimSpace(res.Name), "norms": norms}}

	// A named committee with no norms has never been seen, so we cannot say BCN means it.
	if len(norms) == 0 {
		n := notice.Notice{Code: notice.AssumedEmpty, Detail: "BCN names this committee but lists no norms for it"}
		body["meta"] = map[string]any{"notice": n}
		return n.Mark(web.JSON(body))
	}
	return web.JSON(body)
}

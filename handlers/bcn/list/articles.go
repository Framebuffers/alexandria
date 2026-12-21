package list

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

type articleResponse struct {
	PartID      int    `json:"partId"`
	Number      string `json:"number"`
	OtherNumber string `json:"otherNumber,omitempty"`
	Name        string `json:"name"`
	StartsOn    string `json:"startsOn,omitempty"`
	EndsOn      string `json:"endsOn,omitempty"` // blank while it is in force
	Transitory  bool   `json:"transitory"`
	Text        string `json:"text"`
}

// Articles serves BCN's articles service: the parts of a norm that carry a number, as BCN sends them. A row
// is a version of one part (the open one has no endsOn) or a sibling that shares the number: "11"
// also returns "11 bis", which has number "11" and otherNumber "BIS"; asking for "11 bis" itself
// finds nothing. BCN answers an unknown norm and an unknown number alike, so both are 404. A number
// longer than bcn.MaxArticleNumber characters is a 400: BCN cuts it, so it can never match.
func Articles(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	number := strings.TrimSpace(r.PathValue("number"))
	if utf8.RuneCountInString(number) > bcn.MaxArticleNumber {
		return web.Abort(http.StatusBadRequest)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	res, err := client.FindArticles(r, int(id), number)
	if err != nil {
		return fail.Client(r, err)
	}

	out := make([]articleResponse, 0, len(res.Items))
	for _, a := range res.Items {
		out = append(out, articleResponse{
			PartID:      a.PartID,
			Number:      strings.TrimSpace(a.Number),
			OtherNumber: strings.TrimSpace(a.OtherNumber),
			Name:        strings.TrimSpace(a.Name),
			StartsOn:    dateOnly(a.StartsOn),
			EndsOn:      dateOnly(a.EndsOn),
			Transitory:  bool(a.Transitory),
			Text:        tidyText(a.Text),
		})
	}
	return web.JSON(map[string]any{"data": out, "meta": map[string]any{"normId": res.NormID, "total": res.Total}})
}

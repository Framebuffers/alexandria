package list

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
	"github.com/framebuffers/alexandria/models"
)

/*
SummariesRequest holds the query string of `GET /api/v1/bcn/laws/list/summaries`

NOTE: A blank value is not sent, so BCN's default applies (page 1, 10 per page, newest first).
*/
type SummariesRequest struct {
	Page    int    `json:"page"`    // maps to n
	PerPage int    `json:"perPage"` // maps to i
	Order   string `json:"order"`   // maps to o: newest, oldest, number or title
}

func (f *SummariesRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(0)),
		rule.Field(&f.PerPage, rule.Min(0)),
		rule.Field(&f.Order, rule.In("", "newest", "oldest", "number", "title")),
	)
}

/*
summaryResponse is what callers get.

NOTE: BCN's historia_ley and its truncated resumen_string are left out.
*/
type summaryResponse struct {
	ID           int    `json:"id"`
	Number       string `json:"number"`
	Title        string `json:"title"`
	CitizenTitle string `json:"citizenTitle"`
	PublishedOn  string `json:"publishedOn,omitempty"`
	Summary      string `json:"summary"`
}

type summariesResponse struct {
	Data []summaryResponse `json:"data"`
	Meta struct {
		Page    int `json:"page"`
		PerPage int `json:"perPage"`
		Total   int `json:"total"`
	} `json:"meta"`
}

// Summaries serves BCN's summaries service.
func Summaries(r *web.Request) *web.Response {
	var req SummariesRequest
	if err := r.QueryInto(&req); err != nil {
		return web.Fail(err)
	}
	/*
		Just like all BCN's endpoints, its behaviour treats zero values as defaults,
		the normal behaviour of Laravel (turning invalid params into 0)
		the default instead of an error that needs to be handled.
	*/
	query := r.URL.Query()
	kept := map[string]string{"page": strconv.Itoa(req.Page), "perPage": strconv.Itoa(req.PerPage), "order": req.Order}
	for name, value := range kept {
		if v := query.Get(name); v != "" && v != value {
			return web.Abort(http.StatusBadRequest)
		}
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	results, err := client.ListSummaries(r, bcn.SummaryOptions{
		Page:    req.Page,
		PerPage: req.PerPage,
		Order:   bcn.SummaryOrder(req.Order),
	})
	if err != nil {
		return fail.Client(r, err)
	}

	if len(results.Rows) == 0 {

		/*
			At the time of development (2026-12), BCN has hundreds of norms with a summary. A value of 0 is
			a server-side failure, as well an empty page that should have results.

			Only a page past the end is real.
		*/
		if results.Total == 0 || results.Total > (max(req.Page, 1)-1)*results.PerPage {
			return fail.Contradiction(r, "an empty page that its own total contradicts")
		}
		return web.NoContent()
	}

	out := summariesResponse{Data: make([]summaryResponse, 0, len(results.Rows))}
	found := make([]models.CatalogNorm, 0, len(results.Rows))
	for _, row := range results.Rows {
		out.Data = append(out.Data, toSummaryResponse(row))
		found = append(found, catalogued(row))
	}
	apitoken.Remember(r, found...)
	out.Meta.Page = results.Page
	out.Meta.PerPage = results.PerPage
	out.Meta.Total = results.Total

	return web.JSON(out)
}

func toSummaryResponse(row bcn.SummaryRow) summaryResponse {
	return summaryResponse{
		ID:           row.ID,
		Number:       row.Number,
		Title:        row.Title,
		CitizenTitle: row.CitizenTitle,
		PublishedOn:  dateOnly(row.PublicationDate),
		Summary:      tidyText(row.Summary),
	}
}

// tidyText drops the indentation BCN puts in front of every line of a summary.
func tidyText(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Join(lines, "\n")
}

// catalogued leaves the number out: the summaries service sends it bare, such as "21.856", and the others send
// it with its type, such as "Ley-21856".
func catalogued(row bcn.SummaryRow) models.CatalogNorm {
	return models.CatalogNorm{NormID: int64(row.ID), Title: row.Title, PublishedOn: dateOnly(row.PublicationDate)}
}

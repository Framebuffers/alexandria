package dof

import (
	"strings"
	"time"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

type normResponse struct {
	NormID        int      `json:"normId"`
	Name          string   `json:"name"`
	Title         string   `json:"title"`
	CVE           int      `json:"cve"`
	PromulgatedOn string   `json:"promulgatedOn,omitempty"`
	PublishedOn   string   `json:"publishedOn,omitempty"`
	Current       bool     `json:"current"`
	URL           string   `json:"url"`
	OriginalURL   string   `json:"originalUrl"`
	Agencies      []string `json:"agencies"`
}

// Show serves BCN's DOF service: the norm published under a Diario Oficial number.
func Show(r *web.Request) *web.Response {
	cve, err := r.PathInt("cve")
	if err != nil {
		return web.Abort(404)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	res, err := client.GetDOF(r, int(cve))
	if err != nil {
		return fail.Client(r, err)
	}

	agencies := make([]string, 0, len(res.Agencies))
	for _, a := range res.Agencies {
		agencies = append(agencies, strings.TrimSpace(a))
	}
	return web.JSON(map[string]any{"data": normResponse{
		NormID:        res.NormID,
		Name:          strings.TrimSpace(res.Name),
		Title:         strings.TrimSpace(res.Title),
		CVE:           res.CVE,
		PromulgatedOn: dateOnly(res.PromulgatedOn),
		PublishedOn:   dateOnly(res.PublishedOn),
		Current:       res.Current,
		URL:           strings.TrimSpace(res.URL),
		OriginalURL:   strings.TrimSpace(res.OriginalURL),
		Agencies:      agencies,
	}})
}

func dateOnly(d bcn.Date) string {
	if d.IsZero() {
		return ""
	}
	return d.Format(time.DateOnly)
}

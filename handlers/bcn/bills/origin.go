package bills

import (
	"strings"
	"time"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

type originResponse struct {
	NormID      int    `json:"normId"`
	Name        string `json:"name"`
	Bill        string `json:"bill"`
	PublishedOn string `json:"publishedOn,omitempty"`
	OriginalURL string `json:"originalUrl"`
	CurrentURL  string `json:"currentUrl,omitempty"` // blank when the norm has one version
}

// Origin serves BCN's bill origin service: the norm a bill became. BCN has an answer only for bills that are
// already law, and says "ok" with blank fields for any other number, which is a 404 here.
func Origin(r *web.Request) *web.Response {
	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	res, err := client.GetBillOrigin(r, r.PathValue("boletin"))
	if err != nil {
		return fail.Client(r, err)
	}
	return web.JSON(map[string]any{"data": originResponse{
		NormID:      res.NormID,
		Name:        strings.TrimSpace(res.Name),
		Bill:        strings.TrimSpace(res.Bill),
		PublishedOn: dateOnly(res.PublishedOn),
		OriginalURL: strings.TrimSpace(res.Original),
		CurrentURL:  strings.TrimSpace(res.Current),
	}})
}

func dateOnly(d bcn.Date) string {
	if d.IsZero() {
		return ""
	}
	return d.Format(time.DateOnly)
}

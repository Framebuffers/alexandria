package list

// Note on real references: the norm IDs, law numbers and bill numbers here identify public
// records, cited to document how BCN's API behaves. No BCN text is reproduced. Source:
// Biblioteca del Congreso Nacional de Chile, Ley Chile (CC BY-NC-ND 4.0).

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
	"github.com/framebuffers/alexandria/handlers/bcn/notice"
)

// VersionsRequest holds the query string of GET /api/v1/bcn/laws/{id}/versions.
// Part is an idParte from the norm's text; blank lists the versions of the whole norm.
type VersionsRequest struct {
	Part int `json:"part"` // maps to idParte
}

func (f *VersionsRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Part, rule.Min(0)))
}

type versionEnd struct {
	ID          int    `json:"id"`
	Type        string `json:"type"`
	Number      string `json:"number"`
	Title       string `json:"title"`
	Kind        string `json:"kind"`
	PublishedOn string `json:"publishedOn,omitempty"`
	StartsOn    string `json:"startsOn,omitempty"`
	Agency      string `json:"agency"`
	URL         string `json:"url"`
}

type versionResponse struct {
	Kind string `json:"kind"`
	// Deferred is true for a version that is listed but not in force yet; its `from` is a placeholder date.
	Deferred bool         `json:"deferred"`
	From     string       `json:"from"`
	To       string       `json:"to,omitempty"` // blank for the newest version
	URL      string       `json:"url"`
	EndedBy  []versionEnd `json:"endedBy"`
}

// Versions serves BCN's versions service: the versions of a norm, newest first as BCN sends them, and the
// norms that created each one.
func Versions(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	var req VersionsRequest
	if err := r.QueryInto(&req); err != nil {
		return web.Fail(err)
	}
	// QueryInto drops a bad value and keeps 0, so compare with what was sent (see /list/latest).
	if v := r.URL.Query().Get("part"); v != "" && v != strconv.Itoa(req.Part) {
		return web.Abort(http.StatusBadRequest)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	res, err := client.ListVersions(r, int(id), req.Part)
	if err != nil {
		return fail.Client(r, err)
	}
	// Every norm has a version, so an empty list is a failure on BCN's side.
	if len(res.Items) == 0 {
		return fail.Contradiction(r, "an empty list of versions")
	}

	out := make([]versionResponse, 0, len(res.Items))
	var blank []string
	for _, v := range res.Items {
		out = append(out, toVersionResponse(v))
		for _, o := range v.EndedBy {
			if strings.TrimSpace(o.Number) == "" && strings.TrimSpace(o.Title) == "" {
				blank = append(blank, strconv.Itoa(o.NormID))
			}
		}
	}

	meta := map[string]any{"normId": res.NormID}
	body := map[string]any{"data": out, "meta": meta}

	// Seen on 2026-12-15: BCN sent norm 1110097 with no number, title, type or agency, though it had
	// them on 2026-12-11. The versions are right; what ended them is only an ID.
	if len(blank) > 0 {
		n := notice.Notice{Code: notice.BlankFields, Detail: "BCN sent no number or title for the ending norm(s): " + strings.Join(blank, ", ")}
		meta["notice"] = n
		return n.Mark(web.JSON(body))
	}
	return web.JSON(body)
}

func toVersionResponse(v bcn.Version) versionResponse {
	out := versionResponse{
		Kind:     strings.TrimSpace(v.Kind),
		Deferred: v.Deferred(),
		From:     dateOnly(v.From),
		To:       dateOnly(v.To),
		URL:      strings.TrimSpace(v.URL),
		EndedBy:  []versionEnd{},
	}
	for _, o := range v.EndedBy {
		out.EndedBy = append(out.EndedBy, versionEnd{
			ID:          o.NormID,
			Type:        strings.TrimSpace(o.NormType),
			Number:      strings.TrimSpace(o.Number),
			Title:       strings.TrimSpace(o.Title),
			Kind:        strings.TrimSpace(o.Kind),
			PublishedOn: dateOnly(o.PublishedOn),
			StartsOn:    dateOnly(o.StartsOn),
			Agency:      strings.TrimSpace(o.Agency),
			URL:         strings.TrimSpace(o.URL),
		})
	}
	return out
}

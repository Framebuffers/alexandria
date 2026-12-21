package xml

import (
	"net/http"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

// Request holds the query string of GET /api/v1/bcn/laws/{id}/export/xml, in our own names.
type Request struct {
	Version  string `json:"version"`  // BCN's idVersion
	Original bool   `json:"original"` // BCN's tipoVersion=0
	Notes    string `json:"notes"`    // "" or "none" (default): clean text; "inline": each note in a <Nota>
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Date),
		rule.Field(&f.Notes, rule.In("", "none", "inline")),
	)
}

// Show sends BCN's XML for a norm exactly as it arrives.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	var req Request
	if err := r.QueryInto(&req); err != nil {
		return web.Fail(err)
	}
	// QueryInto drops an invalid optional value instead of failing, which would silently
	// change what the caller asked for, so compare with what was sent.
	query := r.URL.Query()
	if v := query.Get("version"); v != "" && v != req.Version {
		return web.Abort(http.StatusBadRequest)
	}
	if n := query.Get("notes"); n != req.Notes {
		return web.Abort(http.StatusBadRequest)
	}
	if o := query.Get("original"); o != "" {
		if _, err := strconv.ParseBool(o); err != nil {
			return web.Abort(http.StatusBadRequest)
		}
	}
	if req.Version != "" && req.Original {
		return web.Abort(http.StatusBadRequest)
	}

	opts := bcn.VersionXMLOptions{VersionOptions: bcn.VersionOptions{Date: req.Version, Original: req.Original}}
	if req.Notes == "inline" {
		opts.Notes = bcn.NotesInline
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	body, err := client.GetXMLBytes(r, int(id), opts)
	if err != nil {
		return fail.Client(r, err)
	}
	return web.Text(string(body)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}

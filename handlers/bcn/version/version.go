// Package version reads which version of a norm a request asks for.
package version

import (
	"net/http"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
)

type query struct {
	Version  string `json:"version"`
	Original bool   `json:"original"`
}

func (f *query) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Version, rule.Date))
}

// From returns the version asked for with ?version= or ?original=, or the response to send instead.
func From(r *web.Request) (bcn.VersionOptions, *web.Response) {
	var none bcn.VersionOptions
	var req query
	if err := r.QueryInto(&req); err != nil {
		return none, web.Fail(err)
	}
	// QueryInto drops an invalid optional value instead of failing, which would silently return the
	// current version, so compare with what was sent.
	sent := r.URL.Query()
	if v := sent.Get("version"); v != "" && v != req.Version {
		return none, web.Abort(http.StatusBadRequest)
	}
	if o := sent.Get("original"); o != "" {
		if _, err := strconv.ParseBool(o); err != nil {
			return none, web.Abort(http.StatusBadRequest)
		}
	}
	if req.Version != "" && req.Original {
		return none, web.Abort(http.StatusBadRequest)
	}
	return bcn.VersionOptions{Date: req.Version, Original: req.Original}, nil
}

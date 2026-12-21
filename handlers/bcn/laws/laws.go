// Package laws serves a norm itself.
package laws

import (
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
	"github.com/framebuffers/alexandria/handlers/bcn/version"
)

// Show sends the norm's text as plain text: GET /api/v1/bcn/laws/{id}.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	options, response := version.From(r)
	if response != nil {
		return response
	}
	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	doc, err := client.GetJSON(r, int(id), options)
	if err != nil {
		return fail.Client(r, err)
	}
	version.Remember(r, options, doc.Metadata)
	text, err := doc.Text()
	if err == nil && text == "" {
		err = bcn.ErrUnavailable
	}
	if err != nil {
		return fail.Client(r, err)
	}
	return web.Text(text).WithHeader("Content-Type", "text/plain; charset=utf-8")
}

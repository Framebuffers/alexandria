// Package try shows a page for calling the API from the browser, in development builds only. The
// page sends a token the person pastes; the API itself never accepts the login cookie.
package try

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Index(*web.Request) *web.Response {
	return inertia.Render("Try", inertia.Props{})
}

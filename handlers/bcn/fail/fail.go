// Package fail answers what goes wrong between us and BCN, the same way for every route.
//
// A norm BCN does not hold is a 404, and a key BCN refuses is a 403. Anything else on BCN's side is a 503 with no detail and
// a Retry-After, so a caller learns to try later and nothing about BCN or our infrastructure.
// The real error is reported on our side and never sent.
package fail

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
)

// retryAfter is the seconds a caller is told to wait after a 503.
const retryAfter = "30"

// Client answers an error from a bcn.Client method.
func Client(r *web.Request, err error) *web.Response {
	if errors.Is(err, bcn.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	// Not reported: it is the caller's key, and nothing is wrong on our side.
	if errors.Is(err, bcn.ErrKeyRejected) {
		return web.Abortf(http.StatusForbidden, "BCN rejected your stored key. It may be wrong, expired or over its limit.")
	}
	return unavailable(r, err)
}

// Contradiction answers a BCN answer that cannot be true, like an empty list with a total above
// zero. reason is for our logs only.
func Contradiction(r *web.Request, reason string) *web.Response {
	return unavailable(r, fmt.Errorf("%w: %s", bcn.ErrUnavailable, reason))
}

func unavailable(r *web.Request, err error) *web.Response {
	r.Report(err)
	return web.Abort(http.StatusServiceUnavailable).WithHeader("Retry-After", retryAfter)
}

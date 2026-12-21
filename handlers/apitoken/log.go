package apitoken

import (
	"cmp"
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/audit"
	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
)

// Headers about how much of the caller's BCN key was used in the last 24 hours. The count is only
// sent by a development build (APP_ENV=local).
const (
	RecentCallsHeader  = "X-Bcn-Calls-24h"
	UsageWarningHeader = "X-Bcn-Usage-Warning"
)

// BCN's terms require anything reused from it to cite the source and the date it was retrieved.
const (
	SourceHeader      = "X-Bcn-Source"
	RetrievedAtHeader = "X-Bcn-Retrieved-At"
	Source            = "Ley Chile - Biblioteca del Congreso Nacional"
)

type stateKey struct{}

// requestState is what a request's handler passes back to Log.
type requestState struct {
	callKey    string
	credential *models.Credential
}

func warnAboutUsage(r *web.Request, res *web.Response, credential models.Credential) {
	calls, err := keyring.RecentCalls(context.WithoutCancel(r.Context()), credential)
	if err != nil {
		r.Report(err)
		return
	}
	// The exact count is for development; the warning is for everyone.
	if config.From(r).App.Env == config.Local {
		res.WithHeader(RecentCallsHeader, strconv.Itoa(calls))
	}
	if calls >= keyring.UsageWarningFrom {
		res.WithHeader(UsageWarningHeader, fmt.Sprintf(
			"%d BCN calls in the last 24 hours with this key. It may be close to its limit.", calls))
	}
}

// Log records every request made with a usable token, including the ones refused after it. It goes
// after auth.Via and before Require. A request that cannot be recorded is still answered, and the
// failure is reported.
var Log web.Middleware = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	token, err := usableToken(r)
	if err != nil {
		return web.Fail(err)
	}
	if token == nil {
		return next(r)
	}

	start := time.Now()
	// Not r.ID(): a caller can choose that, and repeating one would hide requests.
	state := &requestState{callKey: rand.Text()}
	res := next(r.WithContext(context.WithValue(r.Context(), stateKey{}, state)))
	if state.credential != nil {
		warnAboutUsage(r, res, *state.credential)
		// A handler that reached for the key answers with BCN's data when it succeeds.
		if status := cmp.Or(res.Status, http.StatusOK); status < http.StatusMultipleChoices {
			res.WithHeader(SourceHeader, Source)
			res.WithHeader(RetrievedAtHeader, start.UTC().Format(time.RFC3339))
		}
	}

	record := models.APIRequest{
		UserRef:    token.UserRef,
		TokenID:    token.ID,
		Route:      r.Route().URI,
		NormID:     normID(r),
		Status:     cmp.Or(res.Status, http.StatusOK),
		DurationMs: time.Since(start).Milliseconds(),
		CallKey:    state.callKey,
	}
	// A caller who hangs up is still recorded.
	if err := audit.Request(context.WithoutCancel(r.Context()), record); err != nil {
		r.Report(err)
	}
	return res
})

// normID is the norm a /laws/{id} route is about, or nil. Other routes' ids are not norms.
func normID(r *web.Request) *int64 {
	if !strings.Contains(r.Route().URI, "/laws/{id}") {
		return nil
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return nil
	}
	return &id
}

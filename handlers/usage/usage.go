// Package usage shows a person their own calls, in development builds only.
package usage

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
)

const (
	daysShown     = 14
	requestsShown = 50
)

type day struct {
	Day   string `json:"day"`
	Calls int64  `json:"calls"`
}

type request struct {
	models.APIRequest
	Token string `json:"token"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	totals, err := keyring.CallsByDay(r, user.Ref, daysShown)
	if err != nil {
		return web.Fail(err)
	}
	days := make([]day, len(totals))
	for i, total := range totals {
		// Sent as text, so the browser's time zone cannot move it to another day.
		days[i] = day{total.Day.Format(time.DateOnly), total.Calls}
	}

	requests, err := latestRequests(r, user)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Usage", inertia.Props{"days": days, "requests": requests})
}

// latestRequests names the token of each request, including tokens revoked since.
func latestRequests(r *web.Request, user *models.User) ([]request, error) {
	logged, err := model.Query[models.APIRequest]().
		Where("user_ref", "=", user.Ref).
		OrderByDesc("id").
		Limit(requestsShown).
		Get(r)
	if err != nil {
		return nil, err
	}
	tokens, err := model.Query[models.AccessToken]().Where("user_ref", "=", user.Ref).Get(r)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, token := range tokens {
		names[token.ID] = token.Name
	}

	requests := make([]request, len(logged))
	for i, entry := range logged {
		requests[i] = request{entry, names[entry.TokenID]}
	}
	return requests, nil
}

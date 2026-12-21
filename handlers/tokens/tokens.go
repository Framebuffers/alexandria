// Package tokens lets a logged-in person issue and revoke their API tokens.
package tokens

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/handlers/sessions"
	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
)

// Token is the form of POST /tokens. Days is how long the token lasts, and 0 is no end.
type Token struct {
	Name     string   `json:"name"`
	Scopes   []string `json:"scopes"`
	Days     int      `json:"days"`
	Replace  bool     `json:"replace"`
	Password string   `json:"password"`
}

func (f *Token) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Scopes, rule.Required),
		rule.Field(&f.Days, rule.Min(0), rule.Max(3650)),
		rule.Field(&f.Password, rule.Required, rule.Max(200)),
	)
}

func Index(r *web.Request) *web.Response {
	return page(r, "")
}

// Store issues a token. The page it answers with is the only place the token is ever shown: a
// redirect would have to keep it in the session, which lives in the database.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Token]()
	if err != nil {
		return web.Fail(err)
	}
	scopes, err := models.ParseScopes(strings.Join(form.Scopes, ","))
	if err != nil {
		return web.Invalid("scopes", "Choose from the listed scopes.")
	}
	user := models.CurrentUser(r)
	name := strings.TrimSpace(form.Name)
	old, err := keyring.ActiveToken(r, user.Ref, name)
	if err != nil {
		return web.Fail(err)
	}
	if old != nil && !form.Replace {
		return web.Invalid("replace", "A token has this name. Confirm that you want to replace it.")
	}

	// A token outlives the session, so being logged in is not enough to make one.
	dataKey, response := sessions.ConfirmPassword(r, form.Password)
	if response != nil {
		return response
	}

	request := keyring.NewTokenRequest{UserRef: user.Ref, Name: name, Scopes: scopes, Replaces: old}
	if form.Days > 0 {
		end := time.Now().AddDate(0, 0, form.Days)
		request.ExpiresAt = &end
	}
	token, err := keyring.IssueToken(r, dataKey, request)
	if errors.Is(err, keyring.ErrTokenChanged) {
		return web.Invalid("name", "That token changed while this one was being issued. Try again.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return page(r, token)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("token")
	if err != nil {
		return web.Fail(err)
	}
	found, err := keyring.RevokeTokenByID(r, models.CurrentUser(r).Ref, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}
	return web.Redirect("/tokens")
}

// page lists the tokens. issued is the token just made, or empty.
func page(r *web.Request, issued string) *web.Response {
	active, err := keyring.ActiveTokens(r, models.CurrentUser(r).Ref)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Tokens", inertia.Props{"tokens": active, "scopes": models.Scopes, "issued": issued})
}

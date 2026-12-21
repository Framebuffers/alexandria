// Package sessions logs a person in and out of the browser.
package sessions

import (
	"crypto/rand"
	"errors"
	"strings"
	"sync"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/audit"
	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/vault"
)

// Login is the form of POST /login.
type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Regex(models.EmailPattern), rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Max(200)),
	)
}

// Store logs in by opening the vault: there is no login hash. Every guess costs 64 MiB of Argon2,
// so attempts are limited per account and per address.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limits := limitsFor(r, form.Email)
	if response := attempt(r, limits, "email"); response != nil {
		return response
	}

	user, dataKey, err := openVault(r, form.Email, form.Password)
	if errors.Is(err, vault.ErrOpen) {
		return refused(r, limits, "email", "These credentials do not match our records.")
	}
	if err != nil {
		return web.Fail(err)
	}
	clearAccount(r, limits)

	return Start(r, user, dataKey)
}

// Start logs the person in, keeping their data key for the session.
func Start(r *web.Request, user *models.User, dataKey []byte) *web.Response {
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	cookie, err := keepDataKey(r, user.Ref, dataKey)
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, user.Ref, models.AuditSessionStarted, "browser", rand.Text()); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("login").WithCookie(cookie)
}

// Destroy logs out and forgets the key.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, user.Ref, models.AuditSessionEnded, "browser", rand.Text()); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.RedirectRoute("login").WithoutCookie(keyCookie)
}

// decoy is a wrap nothing opens. An unknown email is checked against it, so it takes as long as a
// wrong password and does not show which emails have accounts.
var decoy = sync.OnceValues(func() (vault.PasswordWrap, error) {
	return vault.WrapWithPassword(vault.NewKey(), rand.Text(), "decoy")
})

// openVault returns the user and their data key. An unknown email, a user without a vault and a
// wrong password are all vault.ErrOpen.
func openVault(r *web.Request, email, password string) (*models.User, []byte, error) {
	users, err := model.Query[models.User]().Where("email", "=", strings.ToLower(email)).Get(r)
	if err != nil {
		return nil, nil, err
	}
	hasVault := false
	if len(users) > 0 {
		if hasVault, err = keyring.HasVault(r, users[0].Ref); err != nil {
			return nil, nil, err
		}
	}
	if !hasVault {
		wrap, err := decoy()
		if err != nil {
			return nil, nil, err
		}
		_, _ = wrap.Unwrap(password, "decoy")
		return nil, nil, vault.ErrOpen
	}

	dataKey, err := keyring.Unlock(r, users[0].Ref, password)
	if err != nil {
		return nil, nil, err
	}
	return &users[0], dataKey, nil
}

// Package setup creates the first account from the browser. It only works while there is none, so
// until then whoever reaches it becomes the owner.
package setup

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/handlers/sessions"
	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
)

// Setup is the form of POST /setup. PasswordConfirmation and BcnKey are in DontFlash (bootstrap).
type Setup struct {
	Name                 string `json:"name"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"passwordConfirmation"`
	BcnKey               string `json:"bcnKey"`
}

func (f *Setup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Regex(models.EmailPattern), rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(models.MinPasswordLength), rule.Max(200)),
		rule.Field(&f.PasswordConfirmation, rule.Required),
		rule.Field(&f.BcnKey, rule.Required, rule.Max(200)),
	)
}

var errAlreadySetUp = errors.New("setup: an account already exists")

// lockKey names the database lock that lets one setup run at a time.
const lockKey = 725_301

func Create(r *web.Request) *web.Response {
	done, err := HasAccount(r)
	if err != nil {
		return web.Fail(err)
	}
	if done {
		return web.RedirectRoute("login")
	}
	return inertia.Render("Setup", inertia.Props{"minPasswordLength": models.MinPasswordLength})
}

func Store(r *web.Request) *web.Response {
	// Checked before anything is read, so that a set up app answers the same to any form.
	done, err := HasAccount(r)
	if err != nil {
		return web.Fail(err)
	}
	if done {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[Setup]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Password != form.PasswordConfirmation {
		return web.Invalid("passwordConfirmation", "The passwords do not match.")
	}

	user, dataKey, err := createOwner(r, form)
	if errors.Is(err, errAlreadySetUp) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return sessions.Start(r, &user, dataKey)
}

// HasAccount says whether the app has been set up.
func HasAccount(ctx context.Context) (bool, error) {
	return model.Query[models.User]().Exists(ctx)
}

// createOwner makes the account, its vault and its stored key, or nothing at all.
func createOwner(ctx context.Context, form Setup) (models.User, []byte, error) {
	var user models.User
	var dataKey []byte
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Held until the transaction ends. Without it, two requests could both find no account.
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?)", lockKey); err != nil {
			return err
		}
		done, err := HasAccount(ctx)
		if err != nil {
			return err
		}
		if done {
			return errAlreadySetUp
		}

		if err := keyring.CreateUser(ctx, form.Name, form.Email); err != nil {
			return err
		}
		if user, err = model.Query[models.User]().Where("email", "=", form.Email).First(ctx); err != nil {
			return err
		}
		if dataKey, err = keyring.Create(ctx, user.Ref, form.Password); err != nil {
			return err
		}
		_, err = keyring.StoreKey(ctx, user.Ref, dataKey, models.ProviderBCN, models.DefaultLabel, strings.TrimSpace(form.BcnKey))
		return err
	})
	return user, dataKey, err
}

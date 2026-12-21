// Package keys lets a logged-in person store their BCN key. No page or route ever shows it.
package keys

import (
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/handlers/sessions"
	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
)

// Key is the form of POST /keys. BcnKey is in DontFlash (bootstrap), so a failed form never
// leaves it in the session.
type Key struct {
	BcnKey  string `json:"bcnKey"`
	Replace bool   `json:"replace"`
}

func (f *Key) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.BcnKey, rule.Required, rule.Max(200)))
}

// stored is what the page shows about the key: never the key itself. Since and RecentCalls are
// only sent by a development build (APP_ENV=local).
type stored struct {
	NearLimit   bool       `json:"nearLimit"`
	Since       *time.Time `json:"since,omitempty"`
	RecentCalls *int       `json:"recentCalls,omitempty"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	credential, err := keyring.StoredCredential(r, user.Ref, models.ProviderBCN, models.DefaultLabel)
	if err != nil {
		return web.Fail(err)
	}

	var current *stored
	if credential != nil {
		calls, err := keyring.RecentCalls(r, *credential)
		if err != nil {
			return web.Fail(err)
		}
		current = &stored{NearLimit: calls >= keyring.UsageWarningFrom}
		if config.From(r).App.Env == config.Local {
			current.Since, current.RecentCalls = &credential.CreatedAt, &calls
		}
	}
	return inertia.Render("Keys", inertia.Props{"stored": current})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Key]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	dataKey, response := sessions.DataKeyOrLogout(r)
	if response != nil {
		return response
	}

	existing, err := keyring.StoredCredential(r, user.Ref, models.ProviderBCN, models.DefaultLabel)
	if err != nil {
		return web.Fail(err)
	}
	if existing != nil && !form.Replace {
		return web.Invalid("replace", "Confirm that you want to replace the stored key.")
	}

	_, err = keyring.StoreKey(r, user.Ref, dataKey, models.ProviderBCN, models.DefaultLabel, strings.TrimSpace(form.BcnKey))
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/keys")
}

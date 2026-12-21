// Package alexandria serves BCN's LeyChile API through each user's own key: the routes, the
// encrypted vault, the login and token pages, the audit trail and each user's catalogue.
//
// Install it with laravel.Options.Packages. The application that does provides the Inertia pages
// the web routes name, and a route for "/".
package alexandria

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/commands"
	"github.com/framebuffers/alexandria/database/migrations"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/routes"
	"github.com/framebuffers/alexandria/services"
)

// Alexandria is the package.
type Alexandria struct{}

// New returns the package.
func New() *Alexandria {
	return &Alexandria{}
}

// Register installs the package in an application.
func (*Alexandria) Register(app *laravel.Registrar) error {
	shared, err := services.New(app.Env())
	if err != nil {
		return err
	}
	app.Services(shared)

	// Trust no proxy unless the deployer names it. A client can send any X-Forwarded-For, and login
	// throttling counts attempts per address.
	proxies := app.Env().List("TRUSTED_PROXIES")

	// Set here and not by the application, so that installing the package cannot leave them out.
	app.Middleware(func(m *laravel.Middleware) {
		m.Web.Append(auth.Session[models.User]{})
		if len(proxies) > 0 {
			m.Proxies = proxies
		}
	})
	// A failed form must not leave a BCN key or a password in the session.
	app.Errors(web.Errors{DontFlash: []string{"bcnKey", "passwordConfirmation"}})

	app.Web(routes.Web)
	app.API(routes.API)
	app.Migrations(migrations.All...)
	app.Commands(commands.All...)
	app.Schedule(commands.Schedule)
	return nil
}

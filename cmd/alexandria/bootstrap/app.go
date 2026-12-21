package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria"
	"github.com/framebuffers/alexandria/cmd/alexandria/database/migrations"
	"github.com/framebuffers/alexandria/cmd/alexandria/resources"
	"github.com/framebuffers/alexandria/cmd/alexandria/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web: routes.Web,
			API: routes.API,
			// Channels:  routes.Channels,
			Health:    "/up",
			APIPrefix: "/api/v1",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Packages: []laravel.Package{alexandria.New()},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}

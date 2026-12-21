package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"github.com/framebuffers/alexandria/handlers/keys"
	"github.com/framebuffers/alexandria/handlers/sessions"
	"github.com/framebuffers/alexandria/handlers/setup"
	"github.com/framebuffers/alexandria/handlers/tokens"
	"github.com/framebuffers/alexandria/handlers/try"
	"github.com/framebuffers/alexandria/handlers/usage"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/login", sessions.Create).Name("login")
	route.Post("/login", sessions.Store)
	route.Get("/setup", setup.Create)
	route.Post("/setup", setup.Store)
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/keys", keys.Index)
		route.Post("/keys", keys.Store)
		route.Get("/tokens", tokens.Index)
		route.Post("/tokens", tokens.Store)
		route.Delete("/tokens/{token}", tokens.Destroy)
		if cfg.App.Env == config.Local {
			route.Get("/try", try.Index)
			route.Get("/usage", usage.Index)
		}
	})
}

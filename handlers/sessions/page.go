package sessions

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/models"
)

// account is what the page shows about whoever is logged in.
type account struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Create shows the login form, or who is logged in.
func Create(r *web.Request) *web.Response {
	exists, err := model.Query[models.User]().Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.Redirect("/setup")
	}

	var current *account
	if user := models.CurrentUser(r); user != nil {
		current = &account{Name: user.Name, Email: user.Email}
	}
	// The /try and /usage pages only exist in a development build.
	dev := config.From(r).App.Env == config.Local
	return inertia.Render("Login", inertia.Props{"account": current, "dev": dev})
}

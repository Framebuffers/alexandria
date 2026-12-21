package html

import (
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"

	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	result, err := client.GetHTML(r, int(id))
	if err != nil {
		return fail.Client(r, err)
	}

	return web.HTML(result).WithHeader("Content-Security-Policy", "sandbox")
}

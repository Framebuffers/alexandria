package list

import (
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

// Summary serves BCN's summaries service for one norm. BCN cannot tell a norm without a summary from
// one that does not exist.
func Summary(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	row, err := client.GetSummary(r, int(id))
	if err != nil {
		return fail.Client(r, err)
	}
	apitoken.Remember(r, catalogued(*row))
	return web.JSON(map[string]any{"data": toSummaryResponse(*row)})
}

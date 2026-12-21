package list

import (
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

// categoryResponse is what callers get. BCN's idTipCat and idTipCatHija are left out: they are
// not documented and we do not know what they mean.
type categoryResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
}

// Categories serves BCN's categories service, in BCN's order.
func Categories(r *web.Request) *web.Response {
	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	categories, err := client.ListCategories(r)
	if err != nil {
		return fail.Client(r, err)
	}
	// BCN has had seven categories since we first looked, so an empty list is a failure on its side.
	if len(categories) == 0 {
		return fail.Contradiction(r, "an empty list of categories")
	}

	out := make([]categoryResponse, 0, len(categories))
	for _, c := range categories {
		out = append(out, categoryResponse{
			ID:          c.ID,
			Name:        tidyText(c.Name),
			Description: tidyText(c.Description),
			Position:    c.Position,
		})
	}
	return web.JSON(map[string]any{"data": out})
}

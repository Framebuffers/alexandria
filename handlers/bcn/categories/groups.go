package categories

import (
	"strings"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

type groupResponse struct {
	ID          int             `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Position    int             `json:"position"`
	Groups      []groupResponse `json:"groups"`
}

// Groups serves BCN's groups service: the groups of a category, nested as BCN nests them, in BCN's order.
// A category without groups is a 204.
func Groups(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	groups, err := client.ListGroups(r, int(id))
	if err != nil {
		return fail.Client(r, err)
	}
	if len(groups) == 0 {
		return web.NoContent()
	}
	return web.JSON(map[string]any{"data": toGroupResponses(groups)})
}

func toGroupResponses(groups []bcn.Group) []groupResponse {
	out := make([]groupResponse, 0, len(groups))
	for _, g := range groups {
		out = append(out, groupResponse{
			ID:          g.ID,
			Name:        strings.TrimSpace(g.Name),
			Description: strings.TrimSpace(g.Description),
			Position:    g.Position,
			Groups:      toGroupResponses(g.Children),
		})
	}
	return out
}

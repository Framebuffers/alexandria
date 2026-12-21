package routes

// Note on real references: the norm IDs, law numbers and bill numbers here identify public
// records, cited to document how BCN's API behaves. No BCN text is reproduced. Source:
// Biblioteca del Congreso Nacional de Chile, Ley Chile (CC BY-NC-ND 4.0).

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/bills"
	"github.com/framebuffers/alexandria/handlers/bcn/categories"
	"github.com/framebuffers/alexandria/handlers/bcn/committees"
	"github.com/framebuffers/alexandria/handlers/bcn/dof"
	"github.com/framebuffers/alexandria/handlers/bcn/export/html"
	"github.com/framebuffers/alexandria/handlers/bcn/export/json"
	"github.com/framebuffers/alexandria/handlers/bcn/export/pdf"
	"github.com/framebuffers/alexandria/handlers/bcn/export/xml"
	"github.com/framebuffers/alexandria/handlers/bcn/groups"
	"github.com/framebuffers/alexandria/handlers/bcn/laws"
	"github.com/framebuffers/alexandria/handlers/bcn/list"
	"github.com/framebuffers/alexandria/handlers/bcn/search"
	catalognorms "github.com/framebuffers/alexandria/handlers/catalog/norms"
	"github.com/framebuffers/alexandria/models"
)

var normID = routing.Matches(`[1-9][0-9]*`)
var boletin = routing.Matches(`[0-9]+-[0-9]+`)

func API(route *routing.Router, cfg *config.Config) {
	// The caller's own catalogue: no BCN call, so it costs no quota.
	route.Prefix("/catalog").Middleware(auth.Via(apitoken.User), apitoken.Log, apitoken.Require(models.ScopeCatalogRead)).
		Group(func(route *routing.Router) {
			route.Get("/norms", catalognorms.Index)
			route.Get("/norms/{id}", catalognorms.Show).Where("id", normID)
		})
	// Every route needs a token, and calls BCN with its owner's key.
	route.Prefix("/bcn").Middleware(auth.Via(apitoken.User), apitoken.Log).Group(func(route *routing.Router) {
		// A norm BCN does not hold is a 404. A failure on BCN's side is a 503 with no detail, so a caller
		// learns nothing about BCN or our infrastructure; the real error is reported (see handlers/bcn/fail).
		route.Middleware(apitoken.Require(models.ScopeLawsExport)).Group(func(route *routing.Router) {
			route.Get("/laws/{id}", laws.Show).Where("id", normID) // the text alone, from the norm JSON service
			route.Get("/laws/{id}/export/pdf", pdf.Show).Where("id", normID)
			route.Get("/laws/{id}/export/html", html.Show).Where("id", normID)
			route.Get("/laws/{id}/export/json", json.Show).Where("id", normID)
			route.Get("/laws/{id}/export/xml", xml.Show).Where("id", normID)
		})

		route.Middleware(apitoken.Require(models.ScopeLawsRead)).Group(func(route *routing.Router) {
			route.Get("/laws", search.Index)
			route.Get("/laws/list/all", list.All)                                         // query: pagina (default 1), cantidad (default 100), tipo_norma
			route.Get("/laws/list/byDateRange", list.ByDateRange)                         // query: desde (default yesterday), hasta (default today)
			route.Get("/laws/list/latest", list.Latest)                                   // query: cantidad (default 10)
			route.Get("/laws/list/summaries", list.Summaries)                             // query: n (page, default 1), i (per page, default 10), o (order 1-4), t (known total)
			route.Get("/laws/list/categories", list.Categories)                           // no params
			route.Get("/laws/{id}/tree", list.Tree).Where("id", normID)                   // path: id = idNorma query: version (YYYY-MM-DD)
			route.Get("/laws/{id}/versions", list.Versions).Where("id", normID)           // path: id = idNorma query: part (idParte)
			route.Get("/laws/{id}/relationships", list.Relationships).Where("id", normID) // path: id = idNorma
			route.Get("/laws/{id}/articles/{number}", list.Articles).Where("id", normID)  // path: id = idNorma, number = nroParte (a string, not only digits)
			route.Get("/laws/{id}/summary", list.Summary).Where("id", normID)             // path: id = idNorma

			route.Get("/categories/{id}/groups", categories.Groups).Where("id", normID) // path: id = agr (idCategoria from the categories route)
			route.Get("/groups/{id}/norms", groups.Norms).Where("id", normID)           // path: id = idAgrupador (from the groups route)

			route.Get("/bills/{boletin}/origin", bills.Origin).Where("boletin", boletin)           // path: boletin, like 14845-11 (hyphen, so no routing.Number)
			route.Get("/bills/{boletin}/alterations", bills.Alterations).Where("boletin", boletin) // path: boletin, a bill still in progress

			route.Get("/committees/{id}/norms", committees.Norms).Where("id", normID) // path: id = committee id (agr from the bcn.cl committee page)

			route.Get("/dof/{cve}", dof.Show).Where("cve", normID) // (cve = Diario Oficial number)
		})
	})
}

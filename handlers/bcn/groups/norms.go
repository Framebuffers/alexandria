package groups

import (
	"strings"
	"time"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
	"github.com/framebuffers/alexandria/handlers/bcn/notice"
	"github.com/framebuffers/alexandria/models"
)

type groupRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type relation struct {
	Kind        string `json:"kind"`
	URL         string `json:"url"`
	Category    string `json:"category,omitempty"`
	SubCategory string `json:"subCategory,omitempty"`
	Info        string `json:"info,omitempty"`
	BillNumber  string `json:"billNumber,omitempty"`
}

type normResponse struct {
	ID            int        `json:"id"`
	Group         groupRef   `json:"group"`
	Number        string     `json:"number"`
	Title         string     `json:"title"`
	Subject       string     `json:"subject"`
	PublishedOn   string     `json:"publishedOn,omitempty"`
	PromulgatedOn string     `json:"promulgatedOn,omitempty"`
	VersionDate   string     `json:"versionDate,omitempty"`
	Agencies      []string   `json:"agencies"`
	URL           string     `json:"url"`
	Excerpt       string     `json:"excerpt"` // the start of the text, not the text
	Relations     []relation `json:"relations"`
}

// Norms serves BCN's group norms service: summaries of the norms in a group, in BCN's order. A group that
// holds groups returns its children's norms, and each norm names its own group. A norm in two
// groups comes once per group.
func Norms(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	res, err := client.GetGroupNorms(r, int(id))
	if err != nil {
		return fail.Client(r, err)
	}

	norms := make([]normResponse, 0, len(res.Items))
	found := make([]models.CatalogNorm, 0, len(res.Items))
	for _, n := range res.Items {
		norm := toNormResponse(n)
		norms = append(norms, norm)
		entry := models.CatalogNorm{
			NormID: int64(norm.ID), Number: norm.Number, Title: norm.Title, PublishedOn: norm.PublishedOn,
		}
		entry.Agencies.V = norm.Agencies
		if len(n.Numbers) > 0 {
			entry.Type = n.Numbers[0].Name
		}
		found = append(found, entry)
	}
	apitoken.Remember(r, found...)

	meta := map[string]any{"categoryId": res.CategoryID, "generatedOn": dateOnly(res.GeneratedOn)}
	body := map[string]any{"data": norms, "meta": meta}

	// BCN has not been seen to name a group and list nothing, so we cannot say it means it.
	if len(norms) == 0 {
		n := notice.Notice{Code: notice.AssumedEmpty, Detail: "BCN knows this group but lists no norms for it"}
		meta["notice"] = n
		return n.Mark(web.JSON(body))
	}
	return web.JSON(body)
}

func toNormResponse(n bcn.GroupNorm) normResponse {
	out := normResponse{
		ID:            n.ID,
		Group:         groupRef{ID: n.Group.ID, Name: strings.TrimSpace(n.Group.Name)},
		Title:         strings.TrimSpace(n.Title),
		Subject:       strings.TrimSpace(n.Subject),
		PublishedOn:   dateOnly(n.PublicationDate),
		PromulgatedOn: dateOnly(n.PromulgationDate),
		VersionDate:   dateOnly(n.VersionDate),
		Agencies:      []string{},
		URL:           strings.TrimSpace(n.URL),
		Excerpt:       strings.TrimSpace(n.Excerpt),
		Relations:     []relation{},
	}
	if len(n.Numbers) > 0 {
		out.Number = strings.TrimSpace(n.Numbers[0].Composite)
	}
	for _, a := range n.Agencies {
		out.Agencies = append(out.Agencies, strings.TrimSpace(a))
	}
	for _, rel := range n.Relations {
		out.Relations = append(out.Relations, relation{
			Kind:        rel.Kind,
			URL:         strings.TrimSpace(rel.URL),
			Category:    strings.TrimSpace(rel.Category),
			SubCategory: strings.TrimSpace(rel.SubCategory),
			Info:        strings.TrimSpace(rel.Info),
			BillNumber:  strings.TrimSpace(rel.BillNumber),
		})
	}
	return out
}

func dateOnly(d bcn.Date) string {
	if d.IsZero() {
		return ""
	}
	return d.Format(time.DateOnly)
}

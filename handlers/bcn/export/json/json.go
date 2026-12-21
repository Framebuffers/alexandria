package json

import (
	"strconv"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
	"github.com/framebuffers/alexandria/handlers/bcn/version"
)

// normResponse is what callers get
type normResponse struct {
	ID          int                 `json:"id"`
	Title       string              `json:"title"`
	Agencies    []string            `json:"agencies"`
	Subjects    []string            `json:"subjects"`
	PublishedOn string              `json:"publishedOn"`
	VersionDate string              `json:"versionDate"`
	Repealed    bool                `json:"repealed"`
	Content     []bcn.ContentNode   `json:"content"`
	Structure   []bcn.StructureNode `json:"structure"`
}

// Show sends the norm as JSON in our own names.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	options, response := version.From(r)
	if response != nil {
		return response
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	doc, err := client.GetJSON(r, int(id), options)
	if err != nil {
		return fail.Client(r, err)
	}
	version.Remember(r, options, doc.Metadata)
	law, err := toResponse(doc)
	if err != nil {
		return fail.Client(r, err)
	}
	return web.JSON(map[string]any{"data": law})
}

func toResponse(d *bcn.NormDocument) (normResponse, error) {
	m := d.Metadata
	id, err := strconv.Atoi(m.ID) // BCN sends the ID as text here
	if err != nil {
		return normResponse{}, err
	}
	return normResponse{
		ID: id, Title: m.Title, Agencies: m.Agencies, Subjects: m.Subjects,
		PublishedOn: m.PublishedOn, VersionDate: m.Validity.Start, Repealed: m.Repealed,
		Content: d.Content, Structure: d.Structure,
	}, nil
}

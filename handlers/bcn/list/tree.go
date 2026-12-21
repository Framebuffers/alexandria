package list

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

// TreeRequest holds the query string of GET /api/v1/bcn/laws/{id}/tree.
// Version is a date from /laws/{id}/versions (YYYY-MM-DD); blank is the current version.
type TreeRequest struct {
	Version string `json:"version"` // maps to idVersion
}

func (f *TreeRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Version, rule.Date))
}

type treeMark struct {
	PartID int    `json:"partId"`
	Type   string `json:"type"`
	Title  string `json:"title,omitempty"`
}

type treePart struct {
	PartID      int        `json:"partId"`
	Type        string     `json:"type"`
	Number      string     `json:"number,omitempty"`
	OtherNumber string     `json:"otherNumber,omitempty"`
	Title       string     `json:"title,omitempty"`
	Label       string     `json:"label"`
	Transitory  bool       `json:"transitory"`
	Parts       []treePart `json:"parts"`
}

type treeResponse struct {
	NormID       int        `json:"normId"`
	Name         string     `json:"name"`
	Header       treeMark   `json:"header"`
	Parts        []treePart `json:"parts"`
	Promulgation treeMark   `json:"promulgation"`
	Annexes      []treeMark `json:"annexes"`
}

// Tree serves BCN's norm tree service: the structure of a norm, nested as BCN nests it and in BCN's order,
// without the text. Each partId is the idParte of the versions, articles and export routes.
func Tree(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	var req TreeRequest
	if err := r.QueryInto(&req); err != nil {
		return web.Fail(err)
	}
	// QueryInto drops a bad date and keeps blank, which would give the current version.
	if v := r.URL.Query().Get("version"); v != "" {
		if _, err := time.Parse(time.DateOnly, v); err != nil || v != req.Version {
			return web.Abort(http.StatusBadRequest)
		}
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	tree, err := client.GetTree(r, int(id), req.Version)
	if err != nil {
		return fail.Client(r, err)
	}
	// A norm always has a header and a body, so a tree with neither is a failure on BCN's side.
	if tree.Header.PartID == 0 && len(tree.Parts) == 0 {
		return fail.Contradiction(r, "a norm tree with no header and no parts")
	}

	return web.JSON(map[string]any{"data": toTreeResponse(tree)})
}

func toTreeResponse(t *bcn.Tree) treeResponse {
	out := treeResponse{
		NormID:       t.Identity.NormID,
		Name:         strings.TrimSpace(t.Identity.Label),
		Header:       toTreeMark(t.Header),
		Parts:        toTreeParts(t.Parts),
		Promulgation: toTreeMark(t.Promulgation),
		Annexes:      make([]treeMark, 0, len(t.Annexes)),
	}
	for _, a := range t.Annexes {
		out.Annexes = append(out.Annexes, toTreeMark(a))
	}
	return out
}

func toTreeMark(m bcn.TreeMark) treeMark {
	return treeMark{PartID: m.PartID, Type: strings.TrimSpace(m.Type), Title: strings.TrimSpace(m.Title)}
}

func toTreeParts(parts []bcn.TreePart) []treePart {
	out := make([]treePart, 0, len(parts))
	for _, p := range parts {
		out = append(out, treePart{
			PartID:      p.PartID,
			Type:        strings.TrimSpace(p.Identity.Type),
			Number:      strings.TrimSpace(p.Identity.Number),
			OtherNumber: strings.TrimSpace(p.Identity.OtherNumber),
			Title:       strings.TrimSpace(p.Identity.Title),
			Label:       strings.TrimSpace(p.Identity.Label),
			Transitory:  bool(p.Identity.Transitory),
			Parts:       toTreeParts(p.Children),
		})
	}
	return out
}

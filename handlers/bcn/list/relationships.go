package list

import (
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

type normLink struct {
	NormID int `json:"normId"`
	PartID int `json:"partId,omitzero"` // blank in BCN's answer more often than not
}

type relationshipsResponse struct {
	NormID         int        `json:"normId"`
	Modifies       []normLink `json:"modifies"`
	ModifiedBy     []normLink `json:"modifiedBy"`
	ConsolidatedBy []normLink `json:"consolidatedBy"`
	Consolidates   []normLink `json:"consolidates"`
	Regulates      []normLink `json:"regulates"`
	RegulatedBy    []normLink `json:"regulatedBy"`
	ConcordsWith   []normLink `json:"concordsWith"`
	RectifiedBy    []normLink `json:"rectifiedBy"`
	Rectifies      []normLink `json:"rectifies"`
}

// Relationships serves BCN's relationships service: the norms that have an explicit link with a norm, in nine
// lists that are always present, in BCN's order. A norm with no links at all is a 204, once the
// client has checked that BCN knows the norm.
func Relationships(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	res, err := client.GetRelationships(r, int(id))
	if err != nil {
		return fail.Client(r, err)
	}
	if res.Empty() {
		return web.NoContent()
	}

	return web.JSON(map[string]any{"data": relationshipsResponse{
		NormID:         res.NormID,
		Modifies:       toNormLinks(res.Modifies),
		ModifiedBy:     toNormLinks(res.ModifiedBy),
		ConsolidatedBy: toNormLinks(res.RestatedBy),
		Consolidates:   toNormLinks(res.Restates),
		Regulates:      toNormLinks(res.Regulates),
		RegulatedBy:    toNormLinks(res.RegulatedBy),
		ConcordsWith:   toNormLinks(res.ConcordsWith),
		RectifiedBy:    toNormLinks(res.RectifiedBy),
		Rectifies:      toNormLinks(res.Rectifies),
	}})
}

func toNormLinks(links []bcn.NormLink) []normLink {
	out := make([]normLink, 0, len(links))
	for _, l := range links {
		out = append(out, normLink{NormID: l.NormID, PartID: l.PartID})
	}
	return out
}

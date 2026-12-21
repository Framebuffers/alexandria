package version

import (
	"strconv"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/models"
)

// Remember catalogues a fetched norm, unless an older version was asked for: its title may differ.
func Remember(r *web.Request, options bcn.VersionOptions, metadata bcn.NormMetadata) {
	id, err := strconv.ParseInt(metadata.ID, 10, 64)
	if err != nil || options != (bcn.VersionOptions{}) {
		return
	}
	norm := models.CatalogNorm{NormID: id, Title: metadata.Title, PublishedOn: metadata.PublishedOn}
	norm.Agencies.V, norm.Subjects.V = metadata.Agencies, metadata.Subjects
	norm.Repealed, norm.ValidUntil = &metadata.Repealed, metadata.Validity.End
	if len(metadata.Numbers) > 0 {
		norm.Number, norm.Type = metadata.Numbers[0].Compound, metadata.Numbers[0].Description
	}
	apitoken.Remember(r, norm)
}

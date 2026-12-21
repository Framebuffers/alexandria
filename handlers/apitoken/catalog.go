package apitoken

import (
	"context"

	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/catalog"
	"github.com/framebuffers/alexandria/models"
)

// Remember adds what BCN just answered to the token owner's catalogue. It is a convenience, so a
// failure is reported and the answer is still sent.
func Remember(r *web.Request, norms ...models.CatalogNorm) {
	userRef, ok := Owner(r)
	if !ok {
		return
	}
	// The norms were paid for from the quota, so a caller who hangs up still gets them.
	if err := catalog.Record(context.WithoutCancel(r.Context()), userRef, norms); err != nil {
		r.Report(err)
	}
}

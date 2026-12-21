package pdf

import (
	"bytes"
	"fmt"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/handlers/apitoken"
	"github.com/framebuffers/alexandria/handlers/bcn/fail"
)

type Request struct {
	ID          int    `json:"id"`
	VersionDate string `json:"versionDate"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required))
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	client, denied := apitoken.BCN(r)
	if denied != nil {
		return denied
	}

	result, err := client.GetPDF(r, int(id))
	if err != nil {
		return fail.Client(r, err)
	}

	return web.Attachment(fmt.Sprintf("norm-%d.pdf", id), bytes.NewReader(result))
}

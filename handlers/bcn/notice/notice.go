// Package notice marks an answer that looks suspect or inconclusive. The header carries only the
// code, so a caller can switch on it without parsing the body; the detail goes in meta.notice.
// Answers we are sure of carry neither.
package notice

import "go.laravel.com/web"

// Header is set on a response only when it carries a Notice.
const Header = "X-Bcn-Notice"

// Codes. Each is documented in bcn/README.md ("Notices").
const (
	// IncompleteList: BCN's own total says the list should be longer than what it gave.
	IncompleteList = "incomplete-list"
	// AssumedEmpty: the list is empty and we could not confirm that BCN means it.
	AssumedEmpty = "assumed-empty"
	// BlankFields: BCN sent an entry with fields it normally fills, left blank.
	BlankFields = "blank-fields"
)

// Notice is what meta.notice holds.
type Notice struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

// Mark sets the header on res. The caller puts the Notice in the body's meta.
func (n Notice) Mark(res *web.Response) *web.Response {
	return res.WithHeader(Header, n.Code)
}

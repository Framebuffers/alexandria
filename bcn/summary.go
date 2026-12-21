package bcn

import (
	"encoding/xml"
	"net/url"
	"strconv"
)

// SummaryResults is the root of the summaries service's XML: the norms that have a summary, a page at a time.
// Every field inside a row comes wrapped in CDATA.
type SummaryResults struct {
	XMLName xml.Name     `xml:"Resultados"`
	Total   int          `xml:"total,attr"`       // norms with a summary
	Count   int          `xml:"ahora,attr"`       // rows on this page
	Page    int          `xml:"pagina,attr"`      // the page in effect
	PerPage int          `xml:"items_x_pag,attr"` // the page size in effect
	Rows    []SummaryRow `xml:"fila"`
}

// SummaryRow holds the fields of a row we use. BCN sends more (historia_ley, resumen_string,
// and the misspelt tiutlo_corto); see bcn/README.md.
type SummaryRow struct {
	ID              int    `xml:"id_norma"`
	Number          string `xml:"nro_norma"` // "21.856", with the dot
	Title           string `xml:"titulo_largo"`
	CitizenTitle    string `xml:"titulo_ciudadano"`
	PublicationDate Date   `xml:"fecha_publicacion"` // 27-11-2026
	Summary         string `xml:"resumen"`
}

// SummaryOrder is how the summaries service sorts its rows.
type SummaryOrder string

const (
	OrderNewest SummaryOrder = "newest" // o=1, newest publication date first (BCN's default)
	OrderOldest SummaryOrder = "oldest" // o=2, newest publication date last
	OrderNumber SummaryOrder = "number" // o=3, highest law number first
	OrderTitle  SummaryOrder = "title"  // o=4, title ascending
)

// param is BCN's number for the order. It is "" for a blank or unknown order, so BCN's default applies.
func (o SummaryOrder) param() string {
	switch o {
	case OrderNewest:
		return "1"
	case OrderOldest:
		return "2"
	case OrderNumber:
		return "3"
	case OrderTitle:
		return "4"
	}
	return ""
}

// SummaryOptions pages and orders the summaries service. A zero value is left out, so BCN's default
// applies (page 1, 10 per page, newest first).
type SummaryOptions struct {
	Page    int // n
	PerPage int // i
	Order   SummaryOrder
}

func (o SummaryOptions) apply(q url.Values) {
	if o.Page > 0 {
		q.Set("n", strconv.Itoa(o.Page))
	}
	if o.PerPage > 0 {
		q.Set("i", strconv.Itoa(o.PerPage))
	}
	if v := o.Order.param(); v != "" {
		q.Set("o", v)
	}
}

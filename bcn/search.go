package bcn

import (
	"encoding/xml"
)

// SearchResults is the root of the search service's XML. Its shape comes from BCN's schema for
// the service; the OpenAPI spec does not describe this response, so check it against a real one.
type SearchResults struct {
	XMLName     xml.Name       `xml:"Normas"`
	GeneratedAt Date           `xml:"fechaGeneracion,attr"`
	Items       []SearchResult `xml:"Norma"`
}

type SearchNormID struct {
	XMLName xml.Name `xml:"Normas"`
	Page    int      `xml:"pagina,attr"`
	Total   int      `xml:"total,attr"`
	PerPage int      `xml:"cantidad,attr"`
	IDs     []int    `xml:"i"`
}

type SearchResult struct {
	ID              int            `xml:"IdNorma"`
	Numbers         []SearchNumber `xml:"TiposNumeros>TipoNumero"`
	PublicationDate string         `xml:"FechaPublicacion"`
	Title           string         `xml:"TituloNorma"`
	EffectiveFrom   Date           `xml:"InicioDeVigencia"`
	URL             string         `xml:"Url"`
}

type SearchNumber struct {
	Type         string `xml:"Tipo"`
	Number       string `xml:"Numero"`
	Description  string `xml:"Descripcion"`
	Abbreviation string `xml:"Abreviacion"`
	Compound     string `xml:"Compuesto"`
}

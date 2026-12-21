package bcn

import "encoding/xml"

// Groups is the root of the groups service's XML: the groups of one category. Groups can hold groups.
type Groups struct {
	XMLName xml.Name `xml:"Categorias"`
	Items   []Group  `xml:"Categoria"`
}

// Group is a <Categoria> with an idAgrupador. It holds no norms: the group norms service lists them.
// BCN's order is kept, because Position is 0 for every group in some categories.
type Group struct {
	ID          int     `xml:"idAgrupador,attr"`
	CategoryID  int     `xml:"idCategoria,attr"`
	Position    int     `xml:"Posicion,attr"`
	Name        string  `xml:"Descripcion"`
	Description string  `xml:"Observacion"`
	Children    []Group `xml:"Categoria"`
}

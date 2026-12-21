package bcn

import "encoding/xml"

// Categories is the root of the categories service's XML: the categories of BCN's selected norms, as one
// flat list. The groups service also uses a <Categoria> tag, for groups that nest; that is a different type.
type Categories struct {
	XMLName xml.Name   `xml:"Categorias"`
	Items   []Category `xml:"Categoria"`
}

// Category is one entry of the categories service. BCN's own order is kept: Position is not a reliable sort
// key (two categories share 4, and 1389 has 0 but comes last).
type Category struct {
	ID          int    `xml:"idCategoria,attr"`
	Position    int    `xml:"Posicion,attr"`
	Name        string `xml:"Descripcion"`
	Description string `xml:"Observacion"`

	// Not in the YAML. ChildType looks like the kind of the category's children: -1 for ordinary
	// groups (the groups service), 2 for committees (whose "tipCat=2" page the YAML names for
	// the committee norms service) and 1 for the agreements category. Only those two return no groups from the groups service.
	// Inferred, not confirmed. See bcn/README.md.
	Type      int `xml:"idTipCat,attr"`
	ChildType int `xml:"idTipCatHija,attr"`
}

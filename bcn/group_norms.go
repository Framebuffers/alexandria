package bcn

import "encoding/xml"

// GroupNorms is the root of the group norms service's XML: summaries of the norms in one group. For a group
// that holds groups, the norms of the children come with it, and Group on each norm names the child.
// BCN leaves out idCategoria when it does not know the group, so a blank CategoryID means not found.
type GroupNorms struct {
	XMLName     xml.Name    `xml:"NormasDestacadas"`
	CategoryID  int         `xml:"idCategoria,attr"`
	GeneratedOn Date        `xml:"fechaGeneracion,attr"`
	Items       []GroupNorm `xml:"Norma"`
}

// GroupNorm is one <Norma>. A norm in two groups comes twice, once per group.
type GroupNorm struct {
	ID               int               `xml:"idNorma,attr"`
	VersionDate      Date              `xml:"fechaVersion,attr"`
	Group            GroupRef          `xml:"Grupo"`
	Subject          string            `xml:"Materia"`
	Numbers          []GroupNormNumber `xml:"TiposNumeros>TipoNumero"`
	PublicationDate  Date              `xml:"FechaPublicacion"`
	PromulgationDate Date              `xml:"FechaPromulgacion"`
	Title            string            `xml:"Titulo"`
	Agencies         []string          `xml:"Organismos>Organismo"`
	URL              string            `xml:"Url"`
	Excerpt          string            `xml:"ExtractoTexto"` // only the start of the text
	Relations        []NormRelation    `xml:"Relaciones>Relacion"`
}

// GroupRef is the <Grupo> tag: the text is the group's name.
type GroupRef struct {
	ID   int    `xml:"idGrupo,attr"`
	Name string `xml:",chardata"`
}

// GroupNormNumber is a <TipoNumero>: "Decreto 31" is Type 2, Number 31.
type GroupNormNumber struct {
	Type         int    `xml:"Tipo"`
	Number       string `xml:"Numero"`
	Name         string `xml:"Descripcion"`
	Abbreviation string `xml:"Abreviacion"`
	Composite    string `xml:"Compuesto"`
}

// NormRelation is a <Relacion>: case law, a bill, a law's history.
type NormRelation struct {
	Kind        string `xml:"tipoRelacion,attr"`
	URL         string `xml:"Enlace"`
	Category    string `xml:"Categoria"`
	SubCategory string `xml:"SubCategoria"`
	Info        string `xml:"Informacion"`
	BillNumber  string `xml:"NroBoletin"`
}

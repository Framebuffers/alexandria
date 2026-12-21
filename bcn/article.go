package bcn

// Note on real references: the norm IDs, law numbers and bill numbers here identify public
// records, cited to document how BCN's API behaves. No BCN text is reproduced. Source:
// Biblioteca del Congreso Nacional de Chile, Ley Chile (CC BY-NC-ND 4.0).

import "encoding/xml"

// Articles is the root of the articles service's XML: the parts of a norm whose number matches the one
// asked for. A <Parte> is one version of a part (norm 1087285, article 1: five rows with the same
// id_parte) or a sibling that shares the number (norm 206396, article 11: the article and "11 bis").
// Total counts the rows; it is 0 for an unknown norm and for an unknown number.
type Articles struct {
	XMLName xml.Name  `xml:"Partes"`
	Total   int       `xml:"total,attr"`
	NormID  int       `xml:"id_norma,attr"`
	Number  string    `xml:"parte,attr"` // the number we asked for, echoed
	Items   []Article `xml:"Parte"`
}

// Article is one <Parte>: the ID that the norm XML, tree and versions services use as idParte, and the text of one
// version of it, with the dates that version was in force.
type Article struct {
	PartID      int    `xml:"id_parte,attr"`
	Number      string `xml:"numero_parte,attr"`
	OtherNumber string `xml:"otra_numeracion,attr"` // "BIS" for "11 bis", whose Number is still "11"
	Name        string `xml:"nombre_parte,attr"`    // "00002" for article 2
	StartsOn    Date   `xml:"inicio_vigencia,attr"`
	EndsOn      Date   `xml:"fin_vigencia,attr"` // blank while it is in force
	Transitory  Flag   `xml:"transitorio,attr"`  // "transitorio" or "no transitorio"
	Text        string `xml:",chardata"`
}

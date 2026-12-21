package bcn

// Note on real references: the norm IDs, law numbers and bill numbers here identify public
// records, cited to document how BCN's API behaves. No BCN text is reproduced. Source:
// Biblioteca del Congreso Nacional de Chile, Ley Chile (CC BY-NC-ND 4.0).

import "encoding/xml"

// Tree is the root of the norm tree service's XML: the structure of a norm (paragraphs, articles,
// transitory provisions), without the text. The IDs are the idParte of the norm XML, articles and versions services.
// The XML has a namespace; encoding/xml matches the names without it.
type Tree struct {
	XMLName      xml.Name     `xml:"Norma"`
	Identity     TreeIdentity `xml:"Identificador"`
	Header       TreeMark     `xml:"Encabezado"`
	Parts        []TreePart   `xml:"PartesHijas>Parte"`
	Promulgation TreeMark     `xml:"Promulgacion"`
	Annexes      []TreeMark   `xml:"Anexos>Anexo"`
}

// TreeIdentity is the root's <Identificador>: the norm's ID, and its name as text ("Ley 19846").
type TreeIdentity struct {
	NormID int    `xml:"normaId,attr"`
	Label  string `xml:",chardata"`
}

// TreeMark is a part with no children: the header, the promulgation and each annex.
type TreeMark struct {
	PartID int    `xml:"idParte,attr"`
	Type   string `xml:"tipoParte,attr"`
	Title  string `xml:"tituloParte,attr"` // annexes only
}

// TreePart is a <Parte> with its children. Transitory articles have no Number: BCN names them
// with OtherNumber ("PRIMERO"), and "11 bis" has Number "11" and OtherNumber "BIS".
type TreePart struct {
	PartID   int          `xml:"idParte,attr"`
	Identity PartIdentity `xml:"Identificador"`
	Children []TreePart   `xml:"PartesHijas>Parte"`
}

// PartIdentity is a part's <Identificador>.
type PartIdentity struct {
	Type        string `xml:"tipoParte,attr"`
	Number      string `xml:"numeroParte,attr"`
	OtherNumber string `xml:"otraNumeracion,attr"`
	Title       string `xml:"tituloParte,attr"`
	Transitory  Flag   `xml:"transitorio,attr"`
	Label       string `xml:"Compuesto"` // "ARTíCULO 1": BCN's own spelling
}

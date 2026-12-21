package bcn

// Note on real references: the norm IDs, law numbers and bill numbers here identify public
// records, cited to document how BCN's API behaves. No BCN text is reproduced. Source:
// Biblioteca del Congreso Nacional de Chile, Ley Chile (CC BY-NC-ND 4.0).

import (
	"encoding/xml"
	"strings"
)

// Versions is the root of the versions service's XML: every version of a norm, newest first, or of one part
// of it when asked with idParte.
type Versions struct {
	XMLName xml.Name  `xml:"Versiones"`
	NormID  int       `xml:"id_norma,attr"`
	Items   []Version `xml:"Version"`
}

// Version is one text of the norm. The newest has no end date.
type Version struct {
	Kind    string       `xml:"tipoVersion,attr"` // "Última Versión", "Intermedio", "Texto Original", "Única"
	From    Date         `xml:"vigenteDesde,attr"`
	To      Date         `xml:"vigenteHasta,attr"`
	URL     string       `xml:"UrlVersion"`
	EndedBy []VersionEnd `xml:"Modificatorias>Modificatoria"`
}

// deferredKind is what BCN calls a version that is not in force yet because it waits for an event.
const deferredKind = "Con Vigencia Diferida por Evento"

// Deferred reports a version that is listed but not in force: it waits for an event, so BCN gives
// it a placeholder start date (2222-02-02 for norm 1094436, 2026-12-15) and no ending norm.
func (v Version) Deferred() bool {
	return strings.HasPrefix(strings.TrimSpace(v.Kind), deferredKind)
}

// VersionEnd is the norm that ended a version by replacing it with the next one. The XSD allows one per version; we keep a list
// in case a version has several. It is the norm that ENDED the version: its StartsOn is the day after To.
type VersionEnd struct {
	Kind        string `xml:"tipoModificacion,attr"`
	NormType    string `xml:"tipoNorma,attr"`
	NormID      int    `xml:"idNorma,attr"`
	Number      string `xml:"nroNorma,attr"`
	Title       string `xml:"titulo,attr"`
	PublishedOn Date   `xml:"fechaPublicacion,attr"`
	StartsOn    Date   `xml:"inicioVigencia,attr"`
	Agency      string `xml:"organismo,attr"`
	URL         string `xml:"UrlModificatoria"`
}

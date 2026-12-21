package bcn

import (
	"encoding/xml"
	"net/url"
)

/*
Norms is the root of BCN's XML responses.

Because the API is inconsistent about its naming schemas, XML tags
accomodate for BCN's API, and internally, handle things with our own types.
*/
type Norms struct {
	XMLName   xml.Name `xml:"NORMAS"`
	CreatedAt string   `xml:"creado,attr"`
	Norms     []Norm   `xml:"NORMA"`
}

type Norm struct {
	ID               int          `xml:"idNorma,attr"`
	VersionDate      Date         `xml:"fecha_version,attr"`
	BCNNumber        int          `xml:"nro_bcn,attr"`
	Numbers          []NormNumber `xml:"TIPOS_NUMEROS>TIPO_NUMERO"`
	PublicationDate  Date         `xml:"FECHA_PUBLICACION"`
	PromulgationDate Date         `xml:"FECHA_PROMULGACION"`
	Title            string       `xml:"TITULO"`
	Agencies         []string     `xml:"ORGANISMOS>ORGANISMO"`
	Text             string       `xml:"TEXTO"`
}

type NormNumber struct {
	Type        string `xml:"TIPO" json:"tipo"`
	Number      string `xml:"NUMERO" json:"numero"`
	Description string `xml:"DESCRIPCION" json:"descripcion"`
	Compound    string `xml:"COMPUESTO" json:"compuesto"`
}

// NormType is a norm's type name. BCN's lists differ, so unknown values are kept.
type NormType string

const (
	NormLaw        NormType = "Ley"
	NormOldLaw     NormType = "Lei" // unnumbered laws of the 19th century
	NormDecree     NormType = "Decreto"
	NormDFL        NormType = "Decreto con Fuerza de Ley"
	NormCode       NormType = "Código"
	NormConvention NormType = "Convenio"
)

// VersionOptions picks which version of a norm to fetch (the norm XML and norm JSON services).
// Set at most one: BCN treats idVersion and tipoVersion as exclusive.
// With neither set, BCN returns the current version.
type VersionOptions struct {
	Date     string // idVersion, YYYY-MM-DD; the dates come from the versions service
	Original bool   // tipoVersion=0, the original text
}

// apply adds the version parameters to a service's query.
func (o VersionOptions) apply(q url.Values) {
	if o.Date != "" {
		q.Set("idVersion", o.Date)
	}
	if o.Original {
		q.Set("tipoVersion", "0")
	}
}

// VersionXMLOptions are the options of the norm XML service (the XML text of a norm): the version,
// as in VersionOptions, plus what to do with the margin notes.
type VersionXMLOptions struct {
	VersionOptions
	Notes NoteMode
}

// NoteMode says where the margin notes go. The zero value is the safe one: on annotated
// norms BCN's own default mixes the notes into the sentences, so we ask for clean text.
type NoteMode string

const (
	NotesNone   NoteMode = ""        // conNotas=False: clean text, no notes (the zero value)
	NotesInline NoteMode = "cNotas"  // esquemaTipo=cNotas: each note in its own <Nota> element
	NotesMixed  NoteMode = "default" // BCN's default: notes mixed into the text; avoid it
)

func (n *Norm) ToExportable() (int, string) {
	return n.ID, n.Text
}

package bcn

import (
	"encoding/xml"
)

// NormXML is the root of the norm XML service, the full text of a norm.
// XML names are matched without their namespace (http://www.leychile.cl/esquemas).
// The schema is kept in the private schemas folder, not in this repository.
type NormXML struct {
	XMLName     xml.Name `xml:"Norma"`
	ID          int      `xml:"normaId,attr"`
	VersionDate Date     `xml:"fechaVersion,attr"` // the version fetched
	Repealed    Flag     `xml:"derogado,attr"`
	Treaty      Flag     `xml:"esTratado,attr"`

	Identifier NormIdentifier `xml:"Identificador"`
	Metadata   NormXMLMeta    `xml:"Metadatos"`
	Header     Section        `xml:"Encabezado"`
	Parts      []Part         `xml:"EstructurasFuncionales>EstructuraFuncional"`
	Enactment  Section        `xml:"Promulgacion"`
	Annexes    []Annex        `xml:"Anexos>Anexo"`
}

type NormIdentifier struct {
	PublishedOn   Date            `xml:"fechaPublicacion,attr"`
	PromulgatedOn Date            `xml:"fechaPromulgacion,attr"`
	Numbers       []NormXMLNumber `xml:"TiposNumeros>TipoNumero"`
	Agencies      []string        `xml:"Organismos>Organismo"`
}

// NormXMLNumber differs from NormNumber: here Type is the name ("Ley"), not a code.
type NormXMLNumber struct {
	Type   NormType `xml:"Tipo"`
	Number string   `xml:"Numero"` // text: it can be "S/N"
}

type NormXMLMeta struct {
	Title           string   `xml:"TituloNorma"`
	Subjects        []string `xml:"Materias>Materia"`
	CommonNames     []string `xml:"NombresUsoComun>NombreUsoComun"`
	TreatyCountries []string `xml:"PaisesTratados>PaisTratado"`
	TreatyType      string   `xml:"TipoTratado"`
	TreatyDate      Date     `xml:"FechaTratado"`
	RepealedOn      Date     `xml:"FechaDerogacion"`
	Source          string   `xml:"IdentificacionFuente"`
	SourceNumber    string   `xml:"NumeroFuente"`
}

type NormXMLOptions struct {
}

// Section is a block of text with its own version date: the header or the enactment.
type Section struct {
	VersionDate Date `xml:"fechaVersion,attr"`
	Repealed    Flag `xml:"derogado,attr"`
	Text        Text `xml:"Texto"`
}

// Part is an article, chapter, title and so on. Parts nest through Children.
// ID stays the same across versions; VersionDate says when this text last changed.
type Part struct {
	ID          int       `xml:"idParte,attr"`
	Kind        PartKind  `xml:"tipoParte,attr"`
	VersionDate Date      `xml:"fechaVersion,attr"`
	Repealed    Flag      `xml:"derogado,attr"`
	Transitory  Flag      `xml:"transitorio,attr"`
	Text        Text      `xml:"Texto"`
	Name        PartLabel `xml:"Metadatos>NombreParte"`
	Title       PartLabel `xml:"Metadatos>TituloParte"`
	Subjects    []string  `xml:"Metadatos>Materias>Materia"`
	RepealedOn  Date      `xml:"Metadatos>FechaDerogacion"`
	Children    []Part    `xml:"EstructurasFuncionales>EstructuraFuncional"`
}

// PartLabel is a part's name or title. Present says whether the norm prints it.
type PartLabel struct {
	Present Flag   `xml:"presente,attr"`
	Value   string `xml:",chardata"`
}

type Annex struct {
	ID          int    `xml:"idParte,attr"`
	VersionDate Date   `xml:"fechaVersion,attr"`
	Repealed    Flag   `xml:"derogado,attr"`
	Transitory  Flag   `xml:"transitorio,attr"`
	Title       string `xml:"Metadatos>Titulo"`
	Text        Text   `xml:"Texto"`
}

// Text is the text of a part. Body holds the text without the notes, in order; with
// esquemaTipo=cNotas, the notes arrive apart in Notes, but where each one sat is lost.
type Text struct {
	Body  string   `xml:",chardata"`
	Notes []string `xml:"Nota"`
}

// PartKind is a part's type (tipoParte). The norm tree service also sends "Encabezado",
// "Promulgación" and "Anexo", which the norm XML service does not.
type PartKind string

const (
	PartBook           PartKind = "Libro"
	PartTitle          PartKind = "Título"
	PartChapter        PartKind = "Capítulo"
	PartParagraph      PartKind = "Párrafo"
	PartArticle        PartKind = "Artículo"
	PartTransitoryProv PartKind = "Disposición Transitoria"
	PartOther          PartKind = "Otros"
)

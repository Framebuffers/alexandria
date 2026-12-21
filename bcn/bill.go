package bcn

// Note on real references: the norm IDs, law numbers and bill numbers here identify public
// records, cited to document how BCN's API behaves. No BCN text is reproduced. Source:
// Biblioteca del Congreso Nacional de Chile, Ley Chile (CC BY-NC-ND 4.0).

import (
	"encoding/xml"
	"regexp"
)

// billNumber is a boletín: digits, a hyphen, digits ("14845-11"). BCN does not validate it ("524"
// gets the not-found answer), so we do.
var billNumber = regexp.MustCompile(`^[0-9]{1,7}-[0-9]{1,3}$`)

// BillOrigin is the bill origin service's XML: the norm that a bill became, with links to its two versions.
// When BCN has none, IDNorma is 0 and the name, date and links are blank, with Status still "ok".
type BillOrigin struct {
	XMLName     xml.Name `xml:"UrlsNorma"`
	NormID      int      `xml:"id_norma,attr"`
	Name        string   `xml:"norma,attr"` // "Ley 21746"
	PublishedOn Date     `xml:"fecha_publicacion,attr"`
	Bill        string   `xml:"nro_boletin,attr"`
	Status      string   `xml:"status"` // "ok" or "error"
	Original    string   `xml:"VersionOriginal"`
	Current     string   `xml:"VersionActualizada"` // blank for a norm with one version, says the XSD
	Message     string   `xml:"mensaje"`
}

// BillAlterations is the bill alterations service's JSON: the norms a bill still in progress would amend.
type BillAlterations struct {
	Norms []BillAlteration `json:"normas"`
	Total int              `json:"total"`
}

// BillAlteration is one norm in the bill alterations service. BCN writes these by hand, per its own docs.
type BillAlteration struct {
	NormID        int      `json:"id_norma"`
	Name          string   `json:"identificacion"` // "Decreto 100"
	Title         string   `json:"title"`
	URL           string   `json:"url"`
	PromulgatedOn Date     `json:"fechaPromulgacion"`
	PublishedOn   Date     `json:"fechaPublicacion"`
	Agencies      []string `json:"organismo"`
}

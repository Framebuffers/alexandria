package bcn

import "encoding/xml"

// CommitteeNorms is the root of the committee norms service's XML: the norms a legislative committee of the Cámara
// de Diputados picked as frequently used.
type CommitteeNorms struct {
	XMLName xml.Name        `xml:"Normas"`
	Name    string          `xml:"comision,attr"`
	Items   []CommitteeNorm `xml:"Norma"`
}

// CommitteeNorm is one entry. BCN names the label tag <Norma> too, inside the <Norma> that
// holds it, so the label gets its own field.
type CommitteeNorm struct {
	ID        int    `xml:"IdNorma"`
	Label     string `xml:"Norma"`
	Published Date   `xml:"FechaPublicacion"`
	Organism  string `xml:"Organismo"`
	Subject   string `xml:"Materia"`
	URL       string `xml:"Url"`
}

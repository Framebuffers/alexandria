package bcn

import "encoding/xml"

// Relationships is the root of the relationships service's XML: the norms that have an explicit link with one
// norm, in nine lists. Every list is always present; an empty one is a self-closing tag.
type Relationships struct {
	XMLName      xml.Name   `xml:"Vinculaciones"`
	NormID       int        `xml:"idNorma,attr"`
	Modifies     []NormLink `xml:"modifica_a>Norma"`
	ModifiedBy   []NormLink `xml:"modificada_por>Norma"`
	RestatedBy   []NormLink `xml:"refundida_por>Norma"` // BCN's "texto refundido": a consolidated text
	Restates     []NormLink `xml:"refunde_a>Norma"`
	Regulates    []NormLink `xml:"reglamenta_a>Norma"`
	RegulatedBy  []NormLink `xml:"reglamentada_por>Norma"`
	ConcordsWith []NormLink `xml:"concuerda_con>Norma"`
	RectifiedBy  []NormLink `xml:"rectificada_por>Norma"`
	Rectifies    []NormLink `xml:"rectifica_a>Norma"`
}

// NormLink is a <Norma idNorma idParte>. PartID is 0 when BCN leaves idParte blank, which is
// common. The same norm can come twice with different parts, and BCN does not say which of the
// two norms the part belongs to.
type NormLink struct {
	NormID int `xml:"idNorma,attr"`
	PartID int `xml:"idParte,attr"`
}

// Empty reports whether every list is empty.
func (r *Relationships) Empty() bool {
	return len(r.Modifies)+len(r.ModifiedBy)+len(r.RestatedBy)+len(r.Restates)+len(r.Regulates)+
		len(r.RegulatedBy)+len(r.ConcordsWith)+len(r.RectifiedBy)+len(r.Rectifies) == 0
}

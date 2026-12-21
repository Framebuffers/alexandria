package bcn

// Note on real references: the norm IDs, law numbers and bill numbers here identify public
// records, cited to document how BCN's API behaves. No BCN text is reproduced. Source:
// Biblioteca del Congreso Nacional de Chile, Ley Chile (CC BY-NC-ND 4.0).

import "encoding/xml"

/*
noChangesID is the ID BCN puts last in every answer of the changes service, whether or not anything changed.
It is a real norm, but its presence is not a change: a range with nothing in it comes back as this
ID alone, because the service never returns an empty list. If the norm really changed in the range,
it is listed twice (at its place and last), so only the last copy is dropped.

Found by testing many valid and invalid ranges; the cause is on BCN's side and we cannot see it.
The evidence is in the private notes on the changes service.

Be extremely mindful of this hack, because it can break the whole endpoint.
*/
const noChangesID = 216948

// ChangedNorms is the root of the changes service's XML: the IDs of norms that are new or changed in a
// date range. It has no total and no attributes.
type ChangedNorms struct {
	XMLName xml.Name `xml:"Ids"`
	IDs     []int    `xml:"Id"`
}

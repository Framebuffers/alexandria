package bcn

// Note on real references: the norm IDs, law numbers and bill numbers here identify public
// records, cited to document how BCN's API behaves. No BCN text is reproduced. Source:
// Biblioteca del Congreso Nacional de Chile, Ley Chile (CC BY-NC-ND 4.0).

// DOFNorm is the DOF service's JSON: the norm published under a Diario Oficial number (CVE).
// An unknown CVE is an empty object, so NormID is 0.
type DOFNorm struct {
	NormID        int      `json:"id_norma"`
	Name          string   `json:"identificacion"` // "Ley 21748"
	Title         string   `json:"title"`
	URL           string   `json:"url"`
	OriginalURL   string   `json:"url_original"`
	PromulgatedOn Date     `json:"fechaPromulgacion"`
	PublishedOn   Date     `json:"fechaPublicacion"`
	Current       bool     `json:"actualizada"`
	CVE           int      `json:"numero_cve"`
	Agencies      []string `json:"organismo"`
}

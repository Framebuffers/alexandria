package bcn

type NormMetadata struct {
	ID          string       `json:"id_norma"`
	Title       string       `json:"titulo_norma"`
	Numbers     []NormNumber `json:"tipos_numeros"`
	Agencies    []string     `json:"organismos"`
	Subjects    []string     `json:"materias"`
	PublishedOn string       `json:"fecha_publicacion"`
	VersionDate string       `json:"fecha_version"` // the norm's first date, not this version's
	Validity    Validity     `json:"vigencia"`      // when this version applies
	Repealed    bool         `json:"derogado"`
	HasNotes    bool         `json:"tiene_notas"`
}

// Validity is the period a version of a norm applies. End is empty for the current version.
type Validity struct {
	Start string `json:"inicio_vigencia"`
	End   string `json:"fin_vigencia"`
}

type NormDocument struct {
	Content   []ContentNode   `json:"html"`
	Structure []StructureNode `json:"estructura"`
	Metadata  NormMetadata    `json:"metadatos"`
	// Bills     []BillGroup     `json:"proyectos"`
	// CaseLaw   []CaseLawGroup  `json:"jurisprudencia"`
}

type ContentNode struct {
	HTML     string        `json:"t"`
	PartID   int           `json:"i"`
	Children []ContentNode `json:"h"`
}

type StructureNode struct {
	Name     string          `json:"n"`
	PartID   int             `json:"i"`
	Type     int             `json:"t"` // NOTE: data type change, it's a number, HTML in ContentNode
	Children []StructureNode `json:"h"`
}

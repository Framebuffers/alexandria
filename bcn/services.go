package bcn

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

// Operation is something the client asks BCN for. Which numbered service answers it, and how long
// to wait, is read from a file, so what was worked out about BCN's API is not written into the code.
type Operation string

const (
	OpSearch          Operation = "search"
	OpNormIDs         Operation = "normIds"
	OpChanges         Operation = "changes"
	OpCategories      Operation = "categories"
	OpCommitteeNorms  Operation = "committeeNorms"
	OpGroups          Operation = "groups"
	OpGroupNorms      Operation = "groupNorms"
	OpVersions        Operation = "versions"
	OpArticles        Operation = "articles"
	OpTree            Operation = "tree"
	OpRelationships   Operation = "relationships"
	OpBillOrigin      Operation = "billOrigin"
	OpBillAlterations Operation = "billAlterations"
	OpDOF             Operation = "dof"
	OpHTML            Operation = "normHtml"
	OpPDF             Operation = "normPdf"
	OpJSON            Operation = "normJson"
	OpXML             Operation = "normXml"
	OpLatest          Operation = "latest"
	OpSummaries       Operation = "summaries"
)

var operations = []Operation{
	OpSearch,
	OpNormIDs,
	OpChanges,
	OpCategories,
	OpCommitteeNorms,
	OpGroups,
	OpGroupNorms,
	OpVersions,
	OpArticles,
	OpTree,
	OpRelationships,
	OpBillOrigin,
	OpBillAlterations,
	OpDOF,
	OpHTML,
	OpPDF,
	OpJSON,
	OpXML,
	OpLatest,
	OpSummaries,
}

// defaultTimeout covers the slowest answer seen from services that are quick when cold. The file
// gives more to the ones that are not.
const defaultTimeout = 10 * time.Second

// Service is BCN's number for an operation, as in /servicio/{number}/.
type Service struct {
	Number         string `json:"service"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
}

func (s Service) timeout() time.Duration {
	if s.TimeoutSeconds == 0 {
		return defaultTimeout
	}
	return time.Duration(s.TimeoutSeconds) * time.Second
}

// Services maps every operation to its service.
type Services map[Operation]Service

// LoadServices reads a services file. Every operation must be there, and nothing else, so that a
// mistake stops the app at startup and not at the first request that needs it.
func LoadServices(path string) (Services, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("bcn: services file: %w", err)
	}
	var services Services
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&services); err != nil {
		return nil, fmt.Errorf("bcn: services file %s: %w", path, err)
	}
	return services, services.check()
}

func (s Services) check() error {
	var problems []error
	for _, op := range operations {
		if s[op].Number == "" || s[op].TimeoutSeconds < 0 {
			problems = append(problems, fmt.Errorf("bcn: services file: %q needs a service and no negative timeout", op))
		}
	}
	for op := range s {
		if !slices.Contains(operations, op) {
			problems = append(problems, fmt.Errorf("bcn: services file: unknown operation %q", op))
		}
	}
	return errors.Join(problems...)
}

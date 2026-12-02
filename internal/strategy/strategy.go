package strategy

// Strategy describes one winws invocation.
//
// Placeholders expanded by the engine:
//
//	{BIN}      - directory that contains winws.exe (fake TLS/QUIC files live there)
//	{HOSTLIST} - "--hostlist=<generated per-service file>"
//
// For lists service IDs this strategy is meant for. Empty means "all services".
type Strategy struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Args        []string `json:"args"`
	Tags        []string `json:"tags,omitempty"`
	For         []string `json:"for,omitempty"`
}

type Catalog struct {
	Strategies []Strategy `json:"strategies"`
}

func appliesTo(s Strategy, targetID string) bool {
	if len(s.For) == 0 {
		return true
	}
	for _, id := range s.For {
		if id == targetID {
			return true
		}
	}
	return false
}

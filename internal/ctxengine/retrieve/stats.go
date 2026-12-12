package retrieve

// Stats holds per-request metadata. Only fixed labels and counts may be logged.
type Stats struct {
	Epoch             int64    `json:"epoch"`
	LexicalCandidates int      `json:"lexical_candidates"`
	GraphCandidates   int      `json:"graph_candidates"`
	EdgeKinds         []string `json:"edge_kinds"`
	Fallback          string   `json:"fallback,omitempty"`
}

package index

import (
	"strings"

	"github.com/ArpitK24/forge/internal/ctxengine/graph"
	"github.com/ArpitK24/forge/internal/ctxengine/symbols"
)

// Facts align with lexical chunks and never depend on SQLite IDs.
type symbolFacts struct {
	key, export string
	refs        []reference
}
type reference struct {
	key        string
	kind       graph.Kind
	line, col  int
	confidence float64
}

func extractFacts(filename string, src []byte, chunks []Chunk) []symbolFacts {
	facts := make([]symbolFacts, len(chunks))
	for i, c := range chunks {
		if c.IsSymbol() {
			facts[i].key = "symbol:" + c.SymbolID(filename)
		}
	}
	switch symbols.Language(filename) {
	case "go":
		goFacts(filename, src, chunks, facts)
	case "python":
		pythonFacts(filename, src, chunks, facts)
	}
	return facts
}

// An imports edge records which imported symbol a caller actually uses.
// Its location is the use site, so repeated uses remain distinct.
func (f *symbolFacts) use(key string, kind graph.Kind, line, col int, imported bool) {
	if key == "" {
		key = "unresolved"
	}
	f.refs = append(f.refs, reference{key, kind, line, col, 1})
	if imported {
		f.refs = append(f.refs, reference{key, graph.Imports, line, col, .7})
	}
}

func moduleName(src []byte) string {
	for line := range strings.SplitSeq(string(src), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" {
			return strings.Trim(fields[1], "\"")
		}
	}
	return ""
}

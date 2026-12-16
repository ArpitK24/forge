package retrieve

import (
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
)

func TestQualifiedPriority(t *testing.T) {
	hits := []index.Hit{
		{Path: "a.py", ChunkID: 1},
		{Path: "b.py", ChunkID: 2, Name: "Screen.Render"},
		{Path: "c.py", ChunkID: 3, Name: "Printer.Render"},
	}
	for _, tc := range []struct {
		query string
		want  int64
	}{
		{"Printer.Render()", 3},
		{"pkg.Printer.Render()", 3},
		{"printer.render", 3},
		{"Screen.Render()", 2},
		{"OtherPrinter.Render()", 2},
		{"render", 2},
	} {
		got := prioritizeBodies(hits, []string{"a.py", "b.py", "c.py"}, nil, nil, queryIntent(tc.query), nil)
		if len(got) != 3 || got[1].ChunkID != tc.want {
			t.Errorf("%q: expected chunk %d after reservation, got %v", tc.query, tc.want, got)
		}
	}
}

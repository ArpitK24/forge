package retrieve

import (
	"slices"
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
)

func TestPrioritizeBodies(t *testing.T) {
	files := []string{"a.py", "b.py", "c.py", "tests/x.py"}
	hits := []index.Hit{
		{Path: files[0], ChunkID: 1},
		{Path: files[1], ChunkID: 2},
		{Path: files[2], ChunkID: 3},
		{Path: files[3], ChunkID: 4},
		{Path: files[0], ChunkID: 5},
		{Path: files[3], ChunkID: 6},
		{Path: files[2], ChunkID: 7, Name: "Printer.Render"},
		{Path: "outside", ChunkID: 8},
	}
	scores := map[int64]signals{5: {lex: .85}}
	for _, tc := range []struct {
		query string
		want  []int64
	}{
		{"fix render", []int64{1, 2, 5, 7, 3, 4}},
		{"tests", []int64{1, 2, 5, 3, 4, 6, 7}},
	} {
		q := queryIntent(tc.query)
		weights := map[string]float64{files[3]: q.weight(files[3])}
		got := prioritizeBodies(hits, files, scores, weights, q, hits[1:2])
		var ids []int64
		for _, h := range got {
			ids = append(ids, h.ChunkID)
		}
		if !slices.Equal(ids, tc.want) {
			t.Fatalf("%q: %v, want %v", tc.query, ids, tc.want)
		}
	}
}

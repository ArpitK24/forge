package index_test

import (
	"context"
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
)

// BenchmarkTraversal measures warm BM25 plus graph expansion over this
// checkout. It excludes indexing, cold graph construction and packing.
func BenchmarkTraversal(b *testing.B) {
	s, _, _, _ := coldIndex(b, repoRoot(b))
	defer s.Close()
	ctx := context.Background()
	terms := []string{"compaction", "conversation"}
	run := func() {
		result, err := s.SearchGraph(ctx, terms, index.DefaultSearchOptions)
		if err != nil || len(result.Related) == 0 {
			b.Fatalf("expected graph discoveries: %v", err)
		}
	}
	run()
	b.ReportAllocs()
	for b.Loop() {
		run()
	}
}

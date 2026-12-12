package index

import (
	"context"
	"errors"
	"testing"
)

func TestDiscoveryHitsGeneration(t *testing.T) {
	ctx := context.Background()
	s := mustOpen(t)
	src := MapSource{"a.go": []byte("package p\nfunc Handler(){Validate()}\nfunc Validate(){}")}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	tr, err := s.SearchGraph(ctx, []string{"handler"}, DefaultSearchOptions)
	if err != nil {
		t.Fatal(err)
	}
	hits, err := s.DiscoveryHits(ctx, tr)
	if err != nil || len(hits) != 1 || hits[0].Name != "Validate" || hits[0].Start != 3 {
		t.Fatalf("metadata %v %v", hits, err)
	}
	src["a.go"] = []byte("package p\nfunc Handler(){}")
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DiscoveryHits(ctx, tr); !errors.Is(err, ErrStaleGeneration) {
		t.Fatalf("stale hits: %v", err)
	}
}

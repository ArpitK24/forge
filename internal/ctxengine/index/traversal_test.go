package index

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestIndexedTraversal(t *testing.T) {
	ctx := context.Background()
	s := mustOpen(t)
	src := MapSource{
		"go.mod":       []byte("module app.local"),
		"api.go":       []byte("package api\nimport s \"app.local/svc\"\nfunc CheckoutHandler(){s.Validate();s.Validate()}"),
		"svc/check.go": []byte("package svc\nfunc Validate(){Lookup()}\nfunc Lookup(){}"),
		"views.py":     []byte("from helpers import search as query\ndef browse():\n    query()"),
		"helpers.py":   []byte("def search():\n    fetch()\ndef fetch(): pass"),
	}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ term, seed, one, two string }{
		{"checkout", "api.go::CheckoutHandler", "svc/check.go::Validate", "svc/check.go::Lookup"},
		{"browse", "views.py::browse", "helpers.py::search", "helpers.py::fetch"},
	} {
		got, err := s.SearchGraph(ctx, []string{tc.term}, DefaultSearchOptions)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Seeds) != 1 || got.Seeds[0].ID != tc.seed || got.Seeds[0].Score != 1 || len(got.Related) != 2 {
			t.Fatalf("unexpected: %+v", got)
		}
		a, b := got.Related[0], got.Related[1]
		if a.ID != tc.one || a.Score != .65 || b.ID != tc.two || b.Score != .4225 || b.Seed != tc.seed || len(b.Path) != 2 {
			t.Fatalf("chain: %+v", got)
		}
		e := b.Path[0]
		if e.From != tc.seed || e.To != tc.one || e.Line != 3 || e.Column < 1 || e.Kind != "calls" || b.Path[1].From != tc.one || b.Path[1].To != tc.two {
			t.Fatalf("path: %+v", b.Path)
		}
		if tc.term == "checkout" && e.Column != 26 {
			t.Fatalf("expected first use, got %+v", e)
		}
		for range 10 {
			again, err := s.SearchGraph(ctx, []string{tc.term}, DefaultSearchOptions)
			if err != nil || !reflect.DeepEqual(got, again) {
				t.Fatalf("nondeterministic: %+v, %v", again, err)
			}
		}
	}
}

func TestTraversalRefresh(t *testing.T) {
	ctx := context.Background()
	s := mustOpen(t)
	src := MapSource{"a.go": []byte("package p\nfunc Original(){Read()}\nfunc Read(){}")}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	// A body-only term lets the callee be the sole lexical seed.
	for i, caller := range []string{"Original", "Replacement"} {
		src["a.go"] = []byte("package p\nfunc " + caller + "(){Read()}\nfunc Read(){/* marker */}")
		if _, err := s.Refresh(ctx, src, []string{"a.go"}); err != nil {
			t.Fatal(err)
		}
		got, err := s.SearchGraph(ctx, []string{"marker"}, DefaultSearchOptions)
		if err != nil || got.Epoch != int64(i+2) || len(got.Related) != 1 {
			t.Fatalf("refresh: %+v, %v", got, err)
		}
		c := got.Related[0]
		if c.ID != "a.go::"+caller || c.Seed != "a.go::Read" || len(c.Path) != 1 || c.Path[0].From != c.ID || c.Path[0].To != c.Seed {
			t.Fatalf("reverse: %+v", c)
		}
	}
}

func TestTraversalLimits(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	var b strings.Builder
	b.WriteString("package p\n")
	for i := range 21 {
		fmt.Fprintf(&b, "func Seed%02d(){/* anchor */", i)
		for j := range 25 {
			fmt.Fprintf(&b, "Leaf%02d%02d();", i, j)
		}
		b.WriteString("}\n")
		for j := range 25 {
			fmt.Fprintf(&b, "func Leaf%02d%02d(){}\n", i, j)
		}
	}
	if _, err := s.Sync(ctx, MapSource{"a.go": []byte(b.String())}); err != nil {
		t.Fatal(err)
	}
	got, err := s.SearchGraph(ctx, []string{"anchor"}, DefaultSearchOptions)
	if err != nil || len(got.Seeds) != 20 || len(got.Related) != 80 {
		t.Fatalf("seeds %d, discoveries %d, err %v", len(got.Seeds), len(got.Related), err)
	}
	counts := map[string]int{}
	for _, c := range got.Related {
		counts[c.Seed]++
		if counts[c.Seed] > 20 {
			t.Fatal("neighbor cap exceeded")
		}
	}
	empty, err := s.SearchGraph(ctx, nil, DefaultSearchOptions)
	if err != nil || len(empty.Seeds)+len(empty.Related) != 0 {
		t.Fatal("empty search expanded")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.SearchGraph(canceled, []string{"anchor"}, DefaultSearchOptions); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestTraversalDiamondCycleAndCache(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	src := MapSource{
		"root.go":  []byte("package p\nfunc Begin(){ /* entrypoint */ Right(); Left() }"),
		"right.go": []byte("package p\nfunc Right(){ End() }"),
		"left.go":  []byte("package p\nfunc Left(){ End() }"),
		"end.go":   []byte("package p\nfunc End(){ Left() }"),
		"other.go": []byte("package p\nfunc Other(){ Outside() }\nfunc Outside(){}"),
	}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	run := func() Traversal {
		t.Helper()
		got, err := s.SearchGraph(ctx, []string{"entrypoint"}, DefaultSearchOptions)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	first := run()
	cache := s.traversal.Load()
	if cache == nil || len(first.Related) != 3 {
		t.Fatalf("expected diamond only: %+v", first)
	}
	last := first.Related[2]
	if last.ID != "end.go::End" || len(last.Path) != 2 || last.Path[0].To != "left.go::Left" || last.Score != .4225 {
		t.Fatalf("tie: %+v", last)
	}
	first.Related[2].Path[0].To = "changed"
	again := run()
	if again.Related[2].Path[0].To == "changed" || s.traversal.Load() != cache {
		t.Fatal("query mutated or rebuilt cached adjacency")
	}
	// Reinsert a file to permute row IDs and exercise the cold path.
	src["right.go"] = append(src["right.go"], '\n')
	if _, err := s.Refresh(ctx, src, []string{"right.go"}); err != nil {
		t.Fatal(err)
	}
	after := run()
	if !reflect.DeepEqual(again.Related, after.Related) || s.traversal.Load() == cache {
		t.Fatalf("unstable after refresh: %+v", after)
	}
}

func TestTraversalNoSymbolsAndPendingGraph(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	if _, err := s.Sync(ctx, MapSource{"notes.txt": []byte("keyword")}); err != nil {
		t.Fatal(err)
	}
	got, err := s.SearchGraph(ctx, []string{"keyword"}, DefaultSearchOptions)
	if err != nil || len(got.Hits) != 1 || len(got.Seeds) != 0 || s.traversal.Load() != nil {
		t.Fatalf("window seed: %+v %v", got, err)
	}
	if _, err := s.db.Exec("INSERT INTO graph_pending SELECT id FROM files"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SearchGraph(ctx, []string{"keyword"}, DefaultSearchOptions); !errors.Is(err, ErrGraphPending) {
		t.Fatalf("pending: %v", err)
	}
}

func TestTraversalConcurrentRefresh(t *testing.T) {
	ctx := context.Background()
	s := mustOpen(t)
	write := func(epoch int) error {
		name := []string{"Even", "Odd"}[epoch%2]
		_, err := s.Sync(ctx, MapSource{"a.go": []byte(fmt.Sprintf("package p\nfunc Root(){/*tag*/ %s()}\nfunc %s(){}", name, name))})
		return err
	}
	if err := write(1); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 4)
	for range 4 {
		go func() {
			for range 20 {
				got, err := s.SearchGraph(ctx, []string{"tag"}, DefaultSearchOptions)
				if err != nil {
					done <- err
					return
				}
				want := "a.go::" + []string{"Even", "Odd"}[got.Epoch%2]
				if len(got.Related) != 1 || got.Related[0].ID != want {
					done <- fmt.Errorf("mixed generation: %+v", got)
					return
				}
			}
			done <- nil
		}()
	}
	for i := 2; i <= 15; i++ {
		if err := write(i); err != nil {
			t.Error(err)
			break
		}
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

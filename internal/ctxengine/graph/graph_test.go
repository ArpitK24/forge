package graph

import (
	"context"
	"math"
	"reflect"
	"testing"
)

func TestExpand(t *testing.T) {
	edges := []Edge{
		{From: "login", To: "auth", Kind: Calls, Confidence: 1},
		{From: "auth", To: "db", Kind: Calls, Confidence: 1},
		{From: "route", To: "login", Kind: Calls, Confidence: 1},
		{From: "auth", To: "db", Kind: Calls, Confidence: .5},
		{From: "noise", To: "other", Kind: Calls, Confidence: 1},
	}
	g, err := New(edges)
	if err != nil {
		t.Fatal(err)
	}
	want := []Candidate{
		{ID: "auth", Score: .65, Seed: "login", Path: []Edge{edges[0]}},
		{ID: "route", Score: .65, Seed: "login", Path: []Edge{edges[2]}},
		{ID: "db", Score: .4225, Seed: "login", Path: []Edge{edges[0], edges[1]}},
	}
	got, err := g.Expand(context.Background(), map[string]float64{"login": 1}, DefaultOptions())
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v; want %v", got, err, want)
	}
	for i, j := 0, len(edges)-1; i < j; i, j = i+1, j-1 {
		edges[i], edges[j] = edges[j], edges[i]
	}
	g2, err := New(edges)
	if err != nil {
		t.Fatal(err)
	}
	got2, err := g2.Expand(context.Background(), map[string]float64{"login": 1}, DefaultOptions())
	if err != nil || !reflect.DeepEqual(got, got2) {
		t.Fatalf("non-deterministic result: %v, %v", got2, err)
	}
}

func TestLimitsAndCopies(t *testing.T) {
	g, err := New([]Edge{
		{From: "a", To: "b", Kind: Calls, Confidence: 1},
		{From: "a", To: "c", Kind: References, Confidence: 1},
		{From: "b", To: "a", Kind: Calls, Confidence: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	es := g.Outgoing("a")
	es[0].To = "changed"
	if g.Outgoing("a")[0].To != "b" {
		t.Fatal("graph is mutable")
	}
	o := DefaultOptions()
	o.MaxNeighbors = 1
	o.MaxCandidates = 2
	got, err := g.Expand(context.Background(), map[string]float64{"a": 1}, o)
	if err != nil || len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("unexpected result %v, %v", got, err)
	}
	o.Depth = 0
	got, err = g.Expand(context.Background(), map[string]float64{"a": 1}, o)
	if err != nil || len(got) != 0 {
		t.Fatalf("zero depth: %v, %v", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := g.Expand(ctx, nil, o); err == nil {
		t.Fatal("expected cancellation")
	}
}

func TestInvalidEdge(t *testing.T) {
	for _, e := range []Edge{
		{From: "", To: "b", Kind: Calls, Confidence: 1},
		{From: "a", To: "b", Kind: Calls, Confidence: math.NaN()},
		{From: "a", To: "b", Kind: "unknown", Confidence: 1},
	} {
		if _, err := New([]Edge{e}); err == nil {
			t.Fatalf("accepted invalid edge %+v", e)
		}
	}
}

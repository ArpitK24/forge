package graph

import (
	"context"
	"fmt"
	"math"
	"slices"
	"testing"
)

func TestBudgetIncludesSeeds(t *testing.T) {
	seeds := map[string]float64{}
	var edges []Edge
	for i := range 20 {
		id := fmt.Sprintf("seed%02d", i)
		seeds[id] = 1
		for j := range 5 {
			edges = append(edges, Edge{id, fmt.Sprintf("%s/%d", id, j), Calls, 1})
		}
	}
	g, err := New(edges)
	if err != nil {
		t.Fatal(err)
	}
	for _, limit := range []int{100, 21, 20, 1} {
		o := DefaultOptions()
		o.MaxCandidates = limit
		got, err := g.Expand(context.Background(), seeds, o)
		if err != nil || len(got) != max(0, limit-len(seeds)) {
			t.Errorf("budget %d: got %d discoveries, err=%v", limit, len(got), err)
		}
	}
}

func denseGraph(tb testing.TB, degree int) *Graph {
	tb.Helper()
	edges := make([]Edge, degree)
	for i := range edges {
		edges[i] = Edge{"hub", fmt.Sprintf("leaf%05d", i), Calls, float64(i+1) / float64(degree)}
	}
	g, err := New(edges)
	if err != nil {
		tb.Fatal(err)
	}
	return g
}

func BenchmarkExpandHub(b *testing.B) {
	for _, degree := range []int{100, 10000} {
		b.Run(fmt.Sprint(degree), func(b *testing.B) {
			g := denseGraph(b, degree)
			seeds := map[string]float64{"hub": 1}
			b.ReportAllocs()
			for b.Loop() {
				got, err := g.Expand(context.Background(), seeds, DefaultOptions())
				if err != nil || len(got) != 20 {
					b.Fatalf("got %d, %v", len(got), err)
				}
			}
		})
	}
}

func TestStrongestPathWithFullBudget(t *testing.T) {
	edges := []Edge{
		{"start", "end", Calls, .1},
		{"start", "b", Calls, 1}, {"b", "end", Calls, 1},
		{"start", "a", Calls, 1}, {"a", "end", Calls, 1},
		{"end", "overflow", Calls, 1},
	}
	o := DefaultOptions()
	o.MaxCandidates = 4
	o.Depth = 8
	for range 2 {
		g, err := New(edges)
		if err != nil {
			t.Fatal(err)
		}
		got, err := g.Expand(context.Background(), map[string]float64{"start": 1}, o)
		if err != nil || len(got) != 3 {
			t.Fatalf("got %v, %v", got, err)
		}
		end := got[2]
		if end.ID != "end" || end.Score != .4225 || end.Seed != "start" || len(end.Path) != 2 || end.Path[0].To != "a" || end.Path[1].From != "a" {
			t.Fatalf("expected stronger path via a, got %+v", end)
		}
		slices.Reverse(edges)
	}
}

func TestHubAndEmptySeeds(t *testing.T) {
	g := denseGraph(t, 10000)
	o := DefaultOptions()
	got, err := g.Expand(context.Background(), nil, o)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty seeds: %v, %v", got, err)
	}
	got, err = g.Expand(context.Background(), map[string]float64{"hub": 1}, o)
	if err != nil || len(got) != 20 || got[0].ID != "leaf09999" || got[19].ID != "leaf09980" {
		t.Fatalf("hub: %v, %v", got, err)
	}
	o.Depth = 1
	got, err = g.Expand(context.Background(), map[string]float64{"leaf09999": 1}, o)
	if err != nil || len(got) != 1 || got[0].ID != "hub" || math.Abs(got[0].Score-.65/math.Sqrt(500)) > 1e-9 {
		t.Fatalf("hub penalty: %v, %v", got, err)
	}
}

// Trigger cancellation during the neighbor loop without timing assumptions.
type cancelAfterChecks struct {
	context.Context
	cancel    context.CancelFunc
	remaining int
}

func (c *cancelAfterChecks) Err() error {
	c.remaining--
	if c.remaining == 0 {
		c.cancel()
	}
	return c.Context.Err()
}

func TestCancelDuringExpansion(t *testing.T) {
	g := denseGraph(t, 100)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	got, err := g.Expand(&cancelAfterChecks{ctx, cancel, 10}, map[string]float64{"hub": 1}, DefaultOptions())
	if err != context.Canceled || got != nil {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestSeedSelection(t *testing.T) {
	g, err := New([]Edge{{"a", "x", Calls, 1}, {"b", "x", Calls, 1}, {"c", "y", Calls, 1}})
	if err != nil {
		t.Fatal(err)
	}
	o := DefaultOptions()
	o.MaxSeeds = 2
	got, err := g.Expand(context.Background(), map[string]float64{"a": 1, "b": 1, "c": .2}, o)
	if err != nil || len(got) != 1 || got[0].Seed != "a" || got[0].ID != "x" {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, s := range []float64{math.NaN(), -1, 1.1} {
		if _, err := g.Expand(context.Background(), map[string]float64{"a": s}, o); err == nil {
			t.Fatalf("accepted seed %v", s)
		}
	}
}

func BenchmarkBuildHub(b *testing.B) {
	edges := denseGraph(b, 10000).Outgoing("hub")
	b.ReportAllocs()
	for b.Loop() {
		if _, err := New(edges); err != nil {
			b.Fatal(err)
		}
	}
}

func TestCancelDuringConstruction(t *testing.T) {
	edges := denseGraph(t, 1000).Outgoing("hub")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	g, err := NewContext(&cancelAfterChecks{ctx, cancel, 100}, edges)
	if err != context.Canceled || g != nil {
		t.Fatalf("partial graph: %v, %v", g, err)
	}
}

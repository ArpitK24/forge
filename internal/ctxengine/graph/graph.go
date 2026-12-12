// Package graph contains model-independent code relationship primitives.
package graph

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
)

// Kind is the relationship from an origin to a destination.
type Kind string

const (
	Calls      Kind = "calls"
	References Kind = "references"
	Imports    Kind = "imports"
	Contains   Kind = "contains"
	Inherits   Kind = "inherits"
)

// Edge records an inferred or resolved relationship. IDs are stable
// repository-relative identities, not database row IDs.
type Edge struct {
	From, To   string
	Kind       Kind
	Confidence float64
}

// Graph is an immutable adjacency snapshot after construction.
type Graph struct {
	in, out map[string][]Edge
	ranked  map[string][]neighbor
}

// New validates edges and deduplicates equivalent relationships.
func New(edges []Edge) (*Graph, error) {
	return NewContext(context.Background(), edges)
}

// NewContext allows an interrupted cold search to abandon snapshot construction.
func NewContext(ctx context.Context, edges []Edge) (*Graph, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	g := &Graph{in: make(map[string][]Edge), out: make(map[string][]Edge)}
	type key struct {
		from, to string
		kind     Kind
	}
	unique := make(map[key]Edge)
	for _, e := range edges {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if e.From == "" || e.To == "" || !(e.Confidence > 0 && e.Confidence <= 1) || weight(e.Kind) == 0 {
			return nil, fmt.Errorf("graph: invalid edge %+v", e)
		}
		if e.From == e.To {
			continue
		}
		k := key{e.From, e.To, e.Kind}
		if old, ok := unique[k]; !ok || e.Confidence > old.Confidence {
			unique[k] = e
		}
	}
	for _, e := range unique {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		g.out[e.From] = append(g.out[e.From], e)
		g.in[e.To] = append(g.in[e.To], e)
	}
	for _, adj := range []map[string][]Edge{g.in, g.out} {
		for _, es := range adj {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			slices.SortFunc(es, compareEdge)
		}
	}
	if err := g.rankNeighbors(ctx); err != nil {
		return nil, err
	}
	return g, nil
}

func weight(k Kind) float64 {
	switch k {
	case Calls:
		return 1
	case References:
		return .7
	case Imports:
		return .5
	case Contains:
		return .4
	case Inherits:
		return .8
	default:
		return 0
	}
}

// Incoming and Outgoing return copies so callers cannot mutate the graph.
func (g *Graph) Incoming(id string) []Edge { return append([]Edge(nil), g.in[id]...) }
func (g *Graph) Outgoing(id string) []Edge { return append([]Edge(nil), g.out[id]...) }

// The parent score and decay are common to all neighbors. Rank once at
// snapshot construction so a query never scans an entire high-degree hub.
type neighbor struct {
	id     string
	edge   Edge
	factor float64
}

func (g *Graph) rankNeighbors(ctx context.Context) error {
	g.ranked = make(map[string][]neighbor)
	for from, edges := range g.out {
		for _, e := range edges {
			if err := ctx.Err(); err != nil {
				return err
			}
			add := func(src, dst string) {
				degree := len(g.in[dst]) + len(g.out[dst])
				factor := weight(e.Kind) * e.Confidence / math.Sqrt(math.Max(1, float64(degree)/20))
				g.ranked[src] = append(g.ranked[src], neighbor{dst, e, factor})
			}
			add(from, e.To)
			add(e.To, from)
		}
	}
	for id, ns := range g.ranked {
		if err := ctx.Err(); err != nil {
			return err
		}
		slices.SortFunc(ns, func(a, b neighbor) int {
			return cmp.Or(cmp.Compare(b.factor, a.factor), cmp.Compare(a.id, b.id), compareEdge(a.edge, b.edge))
		})
		seen := make(map[string]bool)
		unique := ns[:0]
		for _, n := range ns {
			if err := ctx.Err(); err != nil {
				return err
			}
			if !seen[n.id] {
				unique = append(unique, n)
				seen[n.id] = true
			}
		}
		g.ranked[id] = unique
	}
	return ctx.Err()
}

func compareEdge(a, b Edge) int {
	return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To), cmp.Compare(a.Kind, b.Kind))
}

// Candidate retains the strongest path in traversal order. Edges keep
// their source direction, including when we walk from callee to caller.
type Candidate struct {
	ID    string
	Score float64
	Seed  string
	Path  []Edge
}

// Options bound exploration. MaxCandidates includes admitted seeds across all hops.
type Options struct {
	Depth, MaxSeeds, MaxNeighbors, MaxCandidates int
	Decay                                        float64
}

func DefaultOptions() Options { return Options{2, 20, 20, 100, .65} }

func compareCandidate(a, b Candidate) int {
	if c := cmp.Compare(b.Score, a.Score); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Seed, b.Seed); c != 0 {
		return c
	}
	if c := slices.CompareFunc(a.Path, b.Path, compareEdge); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}

// offer retains only the best distinct IDs in a small, sorted frontier.
func offer(top []Candidate, c Candidate, limit int) []Candidate {
	if limit == 0 || (len(top) == limit && compareCandidate(c, top[len(top)-1]) >= 0) {
		return top
	}
	for i, old := range top {
		if old.ID == c.ID {
			if compareCandidate(c, old) >= 0 {
				return top
			}
			top = slices.Delete(top, i, i+1)
			break
		}
	}
	if len(top) == limit {
		top = top[:limit-1]
	}
	i, _ := slices.BinarySearchFunc(top, c, compareCandidate)
	return slices.Insert(top, i, c)
}

// Expand follows incoming and outgoing relationships. Only newly admitted
// IDs consume budget. A better route to a known ID can still propagate.
func (g *Graph) Expand(ctx context.Context, seeds map[string]float64, o Options) ([]Candidate, error) {
	if o.Depth < 0 || o.Depth > 8 || o.MaxSeeds <= 0 || o.MaxNeighbors <= 0 || o.MaxCandidates <= 0 || !(o.Decay > 0 && o.Decay <= 1) {
		return nil, fmt.Errorf("graph: invalid traversal options")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var front []Candidate
	for id, s := range seeds {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if id == "" || !(s >= 0 && s <= 1) {
			return nil, fmt.Errorf("graph: invalid seed")
		}
		front = offer(front, Candidate{ID: id, Seed: id, Score: s}, min(o.MaxSeeds, o.MaxCandidates))
	}
	best := make(map[string]Candidate)
	for _, p := range front {
		best[p.ID] = p
	}
	for hop := 0; hop < o.Depth && len(front) > 0; hop++ {
		var fresh []Candidate
		improved := make(map[string]Candidate)
		for _, p := range front {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if p.Score == 0 {
				continue
			}
			ns := g.ranked[p.ID]
			for _, n := range ns[:min(len(ns), o.MaxNeighbors)] {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				if n.id == p.Seed || slices.ContainsFunc(p.Path, func(e Edge) bool { return n.id == e.From || n.id == e.To }) {
					continue
				}
				score := p.Score * n.factor * o.Decay
				if score <= 0 {
					continue
				}
				old, known := best[n.id]
				if !known {
					if _, seed := seeds[n.id]; seed || len(best) == o.MaxCandidates {
						continue
					}
				}
				c := Candidate{ID: n.id, Score: score, Seed: p.Seed, Path: append(slices.Clip(p.Path), n.edge)}
				if !known {
					fresh = offer(fresh, c, o.MaxCandidates-len(best))
				} else if compareCandidate(c, old) < 0 {
					if prev, ok := improved[c.ID]; !ok || compareCandidate(c, prev) < 0 {
						improved[c.ID] = c
					}
				}
			}
		}
		front = fresh
		for _, c := range improved {
			front = append(front, c)
		}
		for _, c := range front {
			best[c.ID] = c
		}
	}
	result := make([]Candidate, 0, len(best))
	for id, c := range best {
		if _, seed := seeds[id]; !seed {
			c.Score = math.Round(c.Score*1e9) / 1e9
			result = append(result, c)
		}
	}
	slices.SortFunc(result, compareCandidate)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

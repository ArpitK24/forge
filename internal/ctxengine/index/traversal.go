package index

import (
	"context"
	"database/sql"

	"github.com/ArpitK24/forge/internal/ctxengine/graph"
)

// Traversal keeps all lexical hits for later ranking. The traversal budget
// applies to Seeds plus Related, not to the lexical result set.
type Traversal struct {
	Epoch   int64
	Hits    []Hit
	Seeds   []Seed
	Related []Discovery
}

type Seed struct {
	ID    string
	Score float64
}

// Discovery.Path is ordered from Seed to ID. Each edge retains its original
// direction and the source position in the file identified by From.
type Discovery struct {
	ID, Seed string
	Score    float64
	Path     []LocatedEdge
}

type position struct{ line, column int }
type traversalCache struct {
	epoch int64
	graph *graph.Graph
	sites map[graph.Edge]position
}

// SearchGraph uses a single SQLite read transaction for seeds and links.
// The first search per generation materializes the immutable adjacency
// index. M1 never allocates this cache.
func (s *Store) SearchGraph(ctx context.Context, terms []string, opt SearchOptions) (Traversal, error) {
	limits := graph.DefaultOptions()
	result, cached, snap, err := s.traversalInputs(ctx, terms, opt, limits.MaxSeeds)
	if err != nil {
		return Traversal{}, err
	}
	if len(result.Seeds) == 0 {
		return result, nil
	}
	if cached == nil || cached.epoch != result.Epoch {
		// Release SQLite before sorting or expanding. A slow older reader
		// cannot replace a newer cache entry.
		built, err := buildTraversal(ctx, snap)
		if err != nil {
			return Traversal{}, err
		}
		if cached == nil || cached.epoch < built.epoch {
			s.traversal.CompareAndSwap(cached, built)
		}
		cached = built
	}
	seeds := make(map[string]float64, len(result.Seeds))
	for _, seed := range result.Seeds {
		seeds[seed.ID] = seed.Score
	}
	related, err := cached.graph.Expand(ctx, seeds, limits)
	if err != nil {
		return Traversal{}, err
	}
	for _, c := range related {
		d := Discovery{ID: c.ID, Seed: c.Seed, Score: c.Score}
		for _, e := range c.Path {
			site := cached.sites[e]
			d.Path = append(d.Path, LocatedEdge{Edge: e, Line: site.line, Column: site.column})
		}
		result.Related = append(result.Related, d)
	}
	if err := ctx.Err(); err != nil {
		return Traversal{}, err
	}
	return result, nil
}

func (s *Store) traversalInputs(ctx context.Context, terms []string, opt SearchOptions, limit int) (Traversal, *traversalCache, Snapshot, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Traversal{}, nil, Snapshot{}, err
	}
	defer tx.Rollback() //nolint:errcheck // read only
	epoch, err := graphEpoch(ctx, tx)
	if err != nil {
		return Traversal{}, nil, Snapshot{}, err
	}
	hits, err := search(ctx, tx, terms, opt, true)
	if err != nil {
		return Traversal{}, nil, Snapshot{}, err
	}
	result := Traversal{Epoch: epoch, Hits: hits}
	// Hits arrive in descending BM25 order. Normalize only symbol hits
	// and retain the strongest occurrence of each qualified ID.
	seen := map[string]bool{}
	var peak float64
	for _, hit := range hits {
		id := hit.SymbolID()
		if id == "" || hit.Score <= 0 || seen[id] {
			continue
		}
		if peak == 0 {
			peak = hit.Score
		}
		seen[id] = true
		result.Seeds = append(result.Seeds, Seed{ID: id, Score: hit.Score / peak})
		if len(result.Seeds) == limit {
			break
		}
	}
	cached := s.traversal.Load()
	var snap Snapshot
	if len(result.Seeds) > 0 && (cached == nil || cached.epoch != epoch) {
		snap, err = readSnapshot(ctx, tx, epoch)
	}
	return result, cached, snap, err
}

func buildTraversal(ctx context.Context, snap Snapshot) (*traversalCache, error) {
	edges := make([]graph.Edge, 0, len(snap.Edges))
	sites := make(map[graph.Edge]position, len(snap.Edges))
	for _, e := range snap.Edges {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// Snapshot order makes the first site the earliest source location
		// for each distinct edge and confidence.
		if _, seen := sites[e.Edge]; seen {
			continue
		}
		sites[e.Edge] = position{e.Line, e.Column}
		edges = append(edges, e.Edge)
	}
	g, err := graph.NewContext(ctx, edges)
	if err != nil {
		return nil, err
	}
	return &traversalCache{epoch: snap.Epoch, graph: g, sites: sites}, nil
}

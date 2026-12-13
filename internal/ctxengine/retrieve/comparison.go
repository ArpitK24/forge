package retrieve

import (
	"context"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
)

// CompareIndex ranks the same immutable snapshot with every indexed
// retriever. Only the index is shared. Each ranker builds its own pack.
func CompareIndex(ctx context.Context, c *Corpus, q Query, budget int, rs []Retriever) ([]Result, error) {
	s, err := index.OpenMemory()
	if err != nil {
		return nil, err
	}
	defer s.Close()
	if _, err = s.Sync(ctx, corpusSource{c}); err != nil {
		return nil, err
	}
	read := func(p string) (string, bool) { return c.Content(p), c.Has(p) }
	var results []Result
	for _, r := range rs {
		var res Result
		switch m := r.(type) {
		case M1:
			res, err = m.RetrieveIndex(ctx, s, q, budget, read)
		case M2:
			res, err = m.RetrieveIndex(ctx, s, q, budget, read)
		default:
			res, err = r.Retrieve(ctx, c, q, budget)
		}
		if err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, nil
}

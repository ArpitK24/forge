package retrieve

import (
	"cmp"
	"context"
	"errors"
	"math"
	"slices"
	"strings"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
	"github.com/ArpitK24/forge/internal/ctxengine/symbols"
	"github.com/ArpitK24/forge/internal/ctxengine/tokens"
)

// M2 is opt-in. DisableGraph exercises the same fallback as an unavailable index.
type M2 struct{ DisableGraph bool }

func NewM2() M2 { return M2{} }

func (m M2) Name() string {
	if m.DisableGraph {
		return "m2-no-graph"
	}
	return "m2"
}

func (m M2) Retrieve(ctx context.Context, c *Corpus, q Query, budget int) (Result, error) {
	s, err := index.OpenMemory()
	if err != nil {
		return Result{}, err
	}
	defer s.Close()
	if _, err := s.Sync(ctx, corpusSource{c}); err != nil {
		return Result{}, err
	}
	return m.RetrieveIndex(ctx, s, q, budget, func(p string) (string, bool) {
		if !c.Has(p) {
			return "", false
		}
		return c.Content(p), true
	})
}

func (m M2) RetrieveIndex(ctx context.Context, s *index.Store, q Query, budget int, read func(string) (string, bool)) (Result, error) {
	return m.RetrieveIndexWithStats(ctx, s, q, budget, read, nil)
}

// RetrieveIndexWithStats optionally records metadata for one request.
func (m M2) RetrieveIndexWithStats(ctx context.Context, s *index.Store, q Query, budget int, read func(string) (string, bool), stats *Stats) (Result, error) {
	base := NewM1()
	available := contentBudget(budget)
	fallback := func(reason string, cause error) (Result, error) {
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
			return Result{}, cause
		}
		if stats != nil {
			stats.Fallback = reason
		}
		// Keep M1 byte-for-byte when it fits. Only rerun at the smaller
		// content budget if the wrapper would exceed the caller's cap.
		r, err := base.RetrieveIndexWithStats(ctx, s, q, budget, read, stats)
		if err != nil {
			return Result{}, err
		}
		if tokens.Estimate(RenderPack(math.MaxInt, budget, r.Pack)) > budget {
			return base.RetrieveIndexWithStats(ctx, s, q, available, read, stats)
		}
		return r, nil
	}
	if m.DisableGraph {
		return fallback("graph_disabled", nil)
	}
	act := ParseActivity(q.Trajectory, func(p string) bool { _, ok := read(p); return ok }, base.Opts.ActivityDecay)
	terms := append(symbols.Terms(q.ProblemStatement), act.Terms...)
	tr, err := s.SearchGraph(ctx, terms, base.Opts.Search)
	if err != nil {
		return fallback("graph_unavailable", err)
	}
	if stats != nil {
		stats.Epoch = tr.Epoch
		stats.LexicalCandidates = len(tr.Hits)
		stats.GraphCandidates = len(tr.Related)
	}
	if len(tr.Related) == 0 {
		return fallback("no_relationships", nil)
	}
	extra, err := s.DiscoveryHits(ctx, tr)
	if err != nil {
		return fallback("discovery_unavailable", err)
	}
	if len(extra) == 0 {
		return fallback("no_graph_hits", nil)
	}
	r := hybrid(tr, extra, act.Files, available, packSource{read: read, store: s}, stats, queryIntent(q.ProblemStatement))
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return r, nil
}

func unitSignal(v, peak float64) float64 {
	if peak <= 0 || v <= 0 {
		return 0
	}
	return min(1, v/peak)
}

func blend(l, g, a float64) float64 { return quantize(.6*l + .3*g + .1*a) }

type signals struct{ lex, graph float64 }

func graphSignals(related []index.Discovery) map[string]float64 {
	// Graph scores already start at a unit seed. Renormalizing by the
	// highest discovery would erase decay and hub penalties on weak paths.
	links := map[string]float64{}
	for _, d := range related {
		// A caller of a popular seed is weaker evidence than a callee
		// it directly names. Retain both directions for discovery.
		strength := d.Score
		from := d.Seed
		for _, step := range d.Path {
			if step.From != from {
				strength *= .25
				from = step.From
			} else {
				from = step.To
			}
		}
		links[d.ID] = strength
	}
	return links
}

func lexicalFiles(hits []index.Hit) (map[string]signals, float64) {
	// Preserve M1's decayed lexical evidence across a file's top chunks.
	perFile := map[string]signals{}
	counts := map[string]int{}
	var filePeak float64
	for _, h := range hits {
		if counts[h.Path] >= DefaultM1Options.FileTopChunks {
			continue
		}
		f := perFile[h.Path]
		f.lex += h.Score * math.Pow(DefaultM1Options.FileDecay, float64(counts[h.Path]))
		counts[h.Path]++
		filePeak = max(filePeak, f.lex)
		perFile[h.Path] = f
	}
	return perFile, filePeak
}

func hybrid(tr index.Traversal, extra []index.Hit, activity map[string]float64, budget int, read packSource, stats *Stats, prompt intent) Result {
	var peak, active float64
	for _, h := range tr.Hits {
		peak = max(peak, h.Score)
	}
	for _, a := range activity {
		active = max(active, a)
	}
	links := graphSignals(tr.Related)
	weights := map[string]float64{}
	perFile, filePeak := lexicalFiles(tr.Hits)
	perChunk := map[int64]signals{}
	var hits []index.Hit
	var syms []scored
	// When many seeds match a broad prompt, a single path is weaker
	// evidence for one specific symbol than for its enclosing file.
	specificity := 1 / math.Sqrt(float64(max(1, len(tr.Seeds))))
	for _, h := range slices.Concat(tr.Hits, extra) {
		if _, ok := perChunk[h.ChunkID]; ok {
			continue
		}
		v := signals{unitSignal(h.Score, peak), links[h.SymbolID()]}
		perChunk[h.ChunkID] = v
		f := perFile[h.Path]
		f.graph = max(f.graph, v.graph)
		perFile[h.Path] = f
		w, ok := weights[h.Path]
		if !ok {
			w = 1
			if activity[h.Path] == 0 {
				w = prompt.weight(h.Path)
			}
			weights[h.Path] = w
		}
		h.Score = quantize(w * blend(v.lex, v.graph*specificity, unitSignal(activity[h.Path], active)))
		if h.Name != "" {
			syms = append(syms, scored{h.SymbolID(), h.Score})
		}
		hits = append(hits, h)
	}
	for path := range activity {
		if _, ok := perFile[path]; !ok {
			perFile[path] = signals{}
		}
	}
	var paths []scored
	for path, v := range perFile {
		w := weights[path]
		if w == 0 {
			w = 1
		}
		paths = append(paths, scored{path, w * blend(unitSignal(v.lex, filePeak), v.graph, unitSignal(activity[path], active))})
	}
	result := Result{Files: rank(paths), Symbols: rank(syms)}
	slices.SortFunc(hits, func(a, b index.Hit) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Path, b.Path), cmp.Compare(a.Start, b.Start), cmp.Compare(a.End, b.End), cmp.Compare(a.Name, b.Name))
	})
	var bodies map[string]bool
	if stats != nil {
		bodies = make(map[string]bool)
	}
	result.Pack = packHybrid(hits, perChunk, result.Files, budget, read, bodies, weights, prompt)
	if stats != nil {
		for _, d := range tr.Related {
			if !bodies[d.ID] {
				continue
			}
			for _, step := range d.Path {
				stats.EdgeKinds = append(stats.EdgeKinds, string(step.Kind))
			}
		}
		slices.Sort(stats.EdgeKinds)
		stats.EdgeKinds = slices.Compact(stats.EdgeKinds)
	}
	return result
}

// A broad report can bury a named implementation below the global cutoff.
// Keep this exception narrow and do not promote incidental tests or docs.
func mentionsImplementation(prompt intent, h index.Hit) bool {
	name := strings.ToLower(h.Name)
	if name == "" {
		return false
	}
	if j := strings.LastIndexByte(name, '.'); j >= 0 {
		if prompt.methods[name] || prompt.words[name] {
			return true
		}
		name = name[j+1:]
	}
	return len(name) >= 5 && prompt.words[name]
}

// Keep the graph slot. When its best hit is supporting material, prefer
// a similarly scored implementation unless the query requested that support.
func graphSlot(hits []index.Hit, scores map[int64]signals, weights map[string]float64) int {
	first := -1
	for i, h := range hits {
		v := scores[h.ChunkID]
		if v.lex > 0 || v.graph <= 0 {
			continue
		}
		if first < 0 {
			first = i
		}
		if h.Score < .8*hits[first].Score {
			break
		}
		if weights[h.Path] == 0 || weights[h.Path] >= 1 {
			return i
		}
	}
	return first
}

// Reserve the first two body opportunities for a strong lexical hit and
// a graph-only discovery. Ranking remains independent of packing order.
func packHybrid(hits []index.Hit, scores map[int64]signals, files []string, budget int, read packSource, bodies map[string]bool, weights map[string]float64, prompt intent) Pack {
	if len(hits) == 0 || budget <= 0 {
		return Pack{}
	}
	var lexical, related, rest []index.Hit
	// Allow one additional strong direct discovery while keeping broad
	// graph neighborhoods from consuming the lexical budget.
	strong := false
	slot := graphSlot(hits, scores, weights)
	leading := files[:min(5, len(files))]
	for i, h := range hits {
		v := scores[h.ChunkID]
		switch {
		case v.lex > 0 && len(lexical) == 0:
			lexical = append(lexical, h)
		case i == slot:
			related = append(related, h)
		case v.lex == 0 && weights[h.Path] > 0 && weights[h.Path] < 1:
			continue
		case v.lex >= DefaultM1Options.PackMinScore || h.Score >= max(hits[0].Score, .6)*DefaultM1Options.PackMinScore:
			rest = append(rest, h)
		case v.lex > 0 && weights[h.Path] >= 1 && slices.Contains(leading, h.Path) && mentionsImplementation(prompt, h):
			rest = append(rest, h)
		case !strong && v.graph >= .5:
			strong = true
			rest = append(rest, h)
		}
	}
	ordered := disjoint(slices.Concat(lexical, related, rest))
	// Give the reserved candidates file slots even if ten lexical files
	// outrank the strongest discovery. Preserve file rank when rendering.
	m := NewM1()
	// A graph-only file gets one extra slot without increasing the byte budget.
	if len(related) > 0 {
		m.Opts.PackMaxFiles++
	}
	selected := map[string]bool{}
	for _, h := range slices.Concat(lexical, related) {
		selected[h.Path] = true
	}
	eligible := map[string]bool{}
	for _, h := range ordered {
		eligible[h.Path] = true
	}
	for _, p := range files {
		if len(selected) >= m.Opts.PackMaxFiles {
			break
		}
		if eligible[p] {
			selected[p] = true
		}
	}
	var chosen []string
	for _, p := range files {
		if selected[p] {
			chosen = append(chosen, p)
		}
	}
	// Keep the two reservations first. A strong match in the leading file
	// should not lose its body merely because other files have no excerpt yet.
	ordered = prioritizeBodies(ordered, chosen, scores, weights, prompt, related)
	m.Opts.PackMinScore = 0

	return m.pack(ordered, nil, chosen, budget, read, bodies)
}

// prioritizeBodies changes excerpt selection only. Preserve ranked files,
// symbol scores and the existing byte and individual body limits.
func prioritizeBodies(hits []index.Hit, files []string, scores map[int64]signals, weights map[string]float64, prompt intent, related []index.Hit) []index.Hit {
	rank := make(map[string]int, len(files))
	for i, p := range files {
		rank[p] = i
	}
	var reserved, direct, first, more []index.Hit
	seen := map[string]bool{}
	for i, h := range hits {
		pos, ok := rank[h.Path]
		if !ok {
			continue
		}
		v := scores[h.ChunkID]
		name := strings.ToLower(h.Name)
		named := name != "" && prompt.words[name]
		if j := strings.LastIndexByte(name, '.'); j >= 0 {
			named = named || prompt.methods[name] || prompt.words[name[j+1:]]
		}
		support := weights[h.Path] > 0 && weights[h.Path] < 1
		switch {
		case i == 0 || (len(related) > 0 && h.ChunkID == related[0].ChunkID):
			reserved = append(reserved, h)
		case named || (pos == 0 && !support && v.lex >= DefaultM1Options.PackMinScore):
			direct = append(direct, h)
		case !seen[h.Path]:
			first = append(first, h)
		case !support:
			more = append(more, h)
		}
		seen[h.Path] = true
	}
	return slices.Concat(reserved, direct, first, more)
}

// Headers and classes already elide child spans in index.Chunks.
// Other overlapping spans compete in selection order.
func disjoint(hits []index.Hit) []index.Hit {
	spans := map[string][]index.Hit{}
	var out []index.Hit
	for _, h := range hits {
		conflict := false
		for _, prev := range spans[h.Path] {
			if prev.Start > h.End || h.Start > prev.End {
				continue
			}
			if (prev.Kind == index.KindHeader) != (h.Kind == index.KindHeader) {
				continue
			}
			if elides(prev, h) || elides(h, prev) {
				continue
			}
			conflict = true
			break
		}
		if !conflict {
			spans[h.Path] = append(spans[h.Path], h)
			out = append(out, h)
		}
	}
	return out
}

func elides(parent, child index.Hit) bool {
	return parent.Kind == string(symbols.KindClass) && parent.Start < child.Start && parent.End >= child.End
}

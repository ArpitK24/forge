// Package graph contains model-independent code relationship primitives.
package graph

import (
	"context"
	"fmt"
	"math"
	"sort"
)

// Kind is the relationship from an origin to a destination.
type Kind string

const (
	Calls Kind = "calls"
	References Kind = "references"
	Imports Kind = "imports"
	Contains Kind = "contains"
	Inherits Kind = "inherits"
)

// Edge records an inferred or resolved relationship. IDs are stable
// repository-relative identities, not database row IDs.
type Edge struct {
	From, To string
	Kind Kind
	Confidence float64
}

// Graph is an immutable adjacency snapshot after construction.
type Graph struct {
	in, out map[string][]Edge
}

// New validates edges and deduplicates equivalent relationships.
func New(edges []Edge) (*Graph, error) {
	g := &Graph{in: make(map[string][]Edge), out: make(map[string][]Edge)}
	type key struct { from, to string; kind Kind }
	unique := make(map[key]Edge)
	for _, e := range edges {
		if e.From == "" || e.To == "" || !(e.Confidence > 0 && e.Confidence <= 1) || weight(e.Kind) == 0 {
			return nil, fmt.Errorf("graph: invalid edge %+v", e)
		}
		if e.From == e.To { continue }
		k := key{e.From, e.To, e.Kind}
		if old, ok := unique[k]; !ok || e.Confidence > old.Confidence { unique[k] = e }
	}
	for _, e := range unique {
		g.out[e.From] = append(g.out[e.From], e)
		g.in[e.To] = append(g.in[e.To], e)
	}
	for _, adj := range []map[string][]Edge{g.in, g.out} {
		for _, es := range adj {
			sort.Slice(es, func(i,j int) bool {
				a,b := es[i],es[j]
				if a.From != b.From { return a.From < b.From }
				if a.To != b.To { return a.To < b.To }
				return a.Kind < b.Kind
			})
		}
	}
	return g,nil
}

func weight(k Kind) float64 {
	switch k {
	case Calls: return 1
	case References: return .7
	case Imports: return .5
	case Contains: return .4
	case Inherits: return .8
	default: return 0
	}
}

// Incoming and Outgoing return copies so callers cannot mutate the graph.
func (g *Graph) Incoming(id string) []Edge { return append([]Edge(nil),g.in[id]...) }
func (g *Graph) Outgoing(id string) []Edge { return append([]Edge(nil),g.out[id]...) }

// Candidate represents a graph-discovered identity and its strongest path.
type Candidate struct { ID string; Score float64 }

// Options limit exploration. Seeds must be supplied in normalized [0,1] scores.
type Options struct { Depth, MaxSeeds, MaxNeighbors, MaxCandidates int; Decay float64 }

func DefaultOptions() Options { return Options{2,20,20,100,.65} }

func ordered(m map[string]float64) []Candidate {
	out := make([]Candidate,0,len(m))
	for id,s := range m { out=append(out,Candidate{id,math.Round(s*1e9)/1e9}) }
	sort.Slice(out,func(i,j int)bool {
		if out[i].Score != out[j].Score { return out[i].Score > out[j].Score }
		return out[i].ID < out[j].ID
	})
	return out
}

// Expand follows both directions, using maximum path strength rather than
// summing duplicate paths. The frontier is depth-bounded, so cycles cannot
// cause unbounded traversal. Seeds are not returned as new discoveries.
func (g *Graph) Expand(ctx context.Context,seeds map[string]float64,o Options)([]Candidate,error){
	if o.Depth < 0 || o.Depth > 8 || o.MaxSeeds <= 0 || o.MaxNeighbors <= 0 || o.MaxCandidates <= 0 || !(o.Decay > 0 && o.Decay <= 1) {
		return nil,fmt.Errorf("graph: invalid traversal options")
	}
	if err:=ctx.Err();err!=nil{return nil,err}
	for id,s:=range seeds { if id=="" || !(s>=0 && s<=1){return nil,fmt.Errorf("graph: invalid seed")} }
	front:=ordered(seeds)
	if len(front)>o.MaxSeeds{front=front[:o.MaxSeeds]}
	best:=make(map[string]float64)
	for hop:=0;hop<o.Depth && len(front)>0;hop++{
		next:=make(map[string]float64)
		for _,p:=range front{
			if err:=ctx.Err();err!=nil{return nil,err}
			if p.Score<=0{continue}
			neighbors:=make(map[string]float64)
			add:=func(id string,e Edge){
				degree:=len(g.in[id])+len(g.out[id])
				s:=p.Score*weight(e.Kind)*e.Confidence*o.Decay/math.Sqrt(math.Max(1,float64(degree)/20))
				if s>neighbors[id]{neighbors[id]=s}
			}
			for _,e:=range g.out[p.ID]{add(e.To,e)}
			for _,e:=range g.in[p.ID]{add(e.From,e)}
			ns:=ordered(neighbors)
			if len(ns)>o.MaxNeighbors{ns=ns[:o.MaxNeighbors]}
			for _,n:=range ns{
				if n.Score<=0{continue}
				if n.Score>next[n.ID]{next[n.ID]=n.Score}
			}
		}
		front=ordered(next)
		if len(front)>o.MaxCandidates{front=front[:o.MaxCandidates]}
		for _,n:=range front{
			if _,seed:=seeds[n.ID];!seed && n.Score>best[n.ID]{best[n.ID]=n.Score}
		}
	}
	result:=ordered(best)
	if len(result)>o.MaxCandidates{result=result[:o.MaxCandidates]}
	return result,nil
}

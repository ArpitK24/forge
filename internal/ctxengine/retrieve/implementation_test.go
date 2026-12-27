package retrieve

import (
	"strings"
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
)

func TestImplementationIntent(t *testing.T) {
	for _, tc := range []struct {
		issue, name string
		want        bool
	}{
		{"pkg.Writer.Put()", "Writer.Put", true},
		{"pkg.Writer.Put()", "Cache.Put", false},
		{"renderPage()", "View.RenderPage", true},
		{"encode_json", "encode_json", true},
		{"put this here", "Writer.Put", false},
		{"render", "Renderer", false},
	} {
		if mentionsImplementation(queryIntent(tc.issue), index.Hit{Name: tc.name}) != tc.want {
			t.Errorf("unexpected match for %q in %q", tc.name, tc.issue)
		}
	}
}

func TestGraphSlot(t *testing.T) {
	hits := []index.Hit{
		{Path: "top.py", ChunkID: 1, Score: 1},
		{Path: "tests/test_view.py", ChunkID: 2, Score: .5},
		{Path: "view.py", ChunkID: 3, Score: .4},
	}
	scores := map[int64]signals{1: {lex: 1, graph: .9}, 2: {graph: .8}, 3: {graph: .6}}
	for _, tc := range []struct {
		q     string
		score float64
		want  int
	}{
		{"render", .4, 2},
		{"render", .39, 1},
		{"fix tests", .4, 1},
	} {
		hits[2].Score = tc.score
		w := map[string]float64{hits[1].Path: queryIntent(tc.q).weight(hits[1].Path)}
		if got := graphSlot(hits, scores, w); got != tc.want {
			t.Errorf("%q: got %d, want %d", tc.q, got, tc.want)
		}
	}
	if graphSlot(hits[:1], scores, nil) != -1 {
		t.Fatal("lexical hit consumed graph slot")
	}
}

func TestNamedBodyBelowPackingCutoff(t *testing.T) {
	hits := []index.Hit{
		{ChunkID: 1, Path: "api.go", Name: "Handler", Kind: "func", Start: 2, End: 2, Score: .6},
		{ChunkID: 2, Path: "svc.go", Name: "Validate", Kind: "func", Start: 2, End: 2, Score: .05},
	}
	scores := map[int64]signals{1: {lex: 1}, 2: {lex: .08}}
	src := map[string]string{
		"api.go": "package p\nfunc Handler() {}",
		"svc.go": "package p\nfunc Validate() { println(42) }",
	}
	read := packSource{read: func(path string) (string, bool) {
		s, ok := src[path]
		return s, ok
	}}
	for _, tc := range []struct {
		query  string
		rank   int
		weight float64
		want   bool
	}{
		{"Validate()", 5, 1, true},
		{"Validate()", 6, 1, false},
		{"Validate()", 5, .6, false},
		{"Validator", 5, 1, false},
	} {
		files := []string{"api.go", "b.go", "c.go", "d.go", "e.go", "f.go"}
		files[tc.rank-1] = "svc.go"
		weights := map[string]float64{"api.go": 1, "svc.go": tc.weight}
		p := packHybrid(hits, scores, files, 200, read, nil, weights, queryIntent(tc.query))
		if !strings.Contains(p.Text, "func Handler") || p.Tokens > 200 ||
			strings.Contains(p.Text, "println(42)") != tc.want {
			t.Fatalf("%+v: unexpected pack %q", tc, p.Text)
		}
	}
}

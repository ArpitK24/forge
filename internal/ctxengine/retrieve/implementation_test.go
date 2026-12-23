package retrieve

import (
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

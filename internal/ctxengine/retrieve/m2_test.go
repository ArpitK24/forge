package retrieve

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
	"github.com/ArpitK24/forge/internal/ctxengine/tokens"
)

func hybridFixture(t *testing.T, src MapSnapshot) *Corpus {
	t.Helper()
	c, err := NewCorpus(src)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestM2GraphOnlyBody(t *testing.T) {
	ctx := context.Background()
	c := hybridFixture(t, MapSnapshot{
		"api.go":   "package p\nfunc CheckoutHandler(){ Validate() }",
		"svc.go":   "package p\nfunc Validate(){ println(\"hidden-body\") }",
		"extra.go": "package p\nfunc Other(){}",
	})
	q := Query{ProblemStatement: "CheckoutHandler"}
	m, err := New("m2")
	if err != nil || m.Name() != "m2" {
		t.Fatal(err)
	}
	base, err := NewM1().Retrieve(ctx, c, q, 8192)
	if err != nil || strings.Contains(base.Pack.Text, "hidden-body") {
		t.Fatalf("invalid control: %v %v", base, err)
	}
	var first Result
	for i := range 5 {
		got, err := m.Retrieve(ctx, c, q, 8192)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = got
		} else if !reflect.DeepEqual(first, got) {
			t.Fatal("ranking or pack changed")
		}
		if !reflect.DeepEqual(got.Files, []string{"api.go", "svc.go"}) || !reflect.DeepEqual(got.Symbols, []string{"api.go::CheckoutHandler", "svc.go::Validate"}) {
			t.Fatalf("ranking: %+v", got)
		}
		for _, term := range []string{"func CheckoutHandler", "-- Validate L2-2", "hidden-body"} {
			if strings.Count(got.Pack.Text, term) != 1 {
				t.Fatalf("missing or repeated %s: %q", term, got.Pack.Text)
			}
		}
	}
}

func TestM2Fallback(t *testing.T) {
	for _, withGraph := range []bool{false, true} {
		src := MapSnapshot{"a.py": "def handler():\n    check()"}
		if withGraph {
			src["a.py"] += "\ndef check(): pass"
		}
		c := hybridFixture(t, src)
		q := Query{ProblemStatement: "handler"}
		ctx := context.Background()
		want, err := NewM1().Retrieve(ctx, c, q, 8192)
		if err != nil {
			t.Fatal(err)
		}
		m := NewM2()
		m.DisableGraph = withGraph
		got, err := m.Retrieve(ctx, c, q, 8192)
		if err != nil || !reflect.DeepEqual(want, got) {
			t.Fatalf("fallback: %+v vs %+v, %v", got, want, err)
		}
	}
}

func TestM2BudgetAndSignatures(t *testing.T) {
	c := hybridFixture(t, MapSnapshot{"views.py": "from lib import persist\ndef checkout():\n    persist()", "lib.py": "def persist():\n" + strings.Repeat("    print('large body')\n", 500)})
	for _, budget := range []int{0, 1, 50, 64, 80, 110, 256, 8192} {
		got, err := NewM2().Retrieve(context.Background(), c, Query{ProblemStatement: "checkout"}, budget)
		if err != nil {
			t.Fatal(err)
		}
		rendered := RenderPack(math.MaxInt, budget, got.Pack)
		if tokens.Estimate(rendered) > budget || tokens.Estimate(got.Pack.Text) != got.Pack.Tokens {
			t.Fatalf("overflow at %d: %q", budget, rendered)
		}
		if budget == 256 && (!strings.Contains(rendered, "def checkout()") || !strings.Contains(rendered, "L1: def persist()") || !reflect.DeepEqual(got.Pack.Files, []string{"views.py"})) {
			t.Fatalf("fallback: %+v", got.Pack)
		}
	}
}

func TestM2Cancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewM2().Retrieve(ctx, corpus(t), Query{}, 8192); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestM2Signals(t *testing.T) {
	for _, x := range []struct{ value, peak, want float64 }{{0, 0, 0}, {1, 1, 1}, {2, 2, 1}, {1, 2, .5}, {-1, 2, 0}, {3, 2, 1}} {
		if got := unitSignal(x.value, x.peak); got != x.want {
			t.Errorf("%+v got %v", x, got)
		}
	}
	if got := blend(.5, .4, 1); got != .52 {
		t.Fatalf("blend: %v", got)
	}
}

func TestM2Hub(t *testing.T) {
	var code strings.Builder
	code.WriteString("package p\nfunc Hub(){}\nfunc CheckoutHandler(){Hub();Direct()}\nfunc Direct(){println(\"specific\")}\n")
	for i := range 100 {
		fmt.Fprintf(&code, "func Noise%d(){Hub()}\n", i)
	}
	c := hybridFixture(t, MapSnapshot{"a.go": code.String()})
	r, err := NewM2().Retrieve(context.Background(), c, Query{ProblemStatement: "CheckoutHandler"}, 180)
	if err != nil || !strings.Contains(r.Pack.Text, "CheckoutHandler") || !strings.Contains(r.Pack.Text, "specific") || strings.Contains(r.Pack.Text, "Noise") {
		t.Fatalf("%v %+v", err, r.Pack)
	}
}

func TestM2Overlap(t *testing.T) {
	hits := []index.Hit{{Path: "p", Start: 2, End: 6, Name: "A"}, {Path: "p", Start: 5, End: 9, Name: "B"}, {Path: "p", Start: 2, End: 6, Name: "A"}, {Path: "q", Start: 2, End: 6, Name: "C"}}
	if got := disjoint(hits); len(got) != 2 || got[1].Name != "C" {
		t.Fatalf("overlap: %v", got)
	}
}

func TestM2ActivityAndTies(t *testing.T) {
	c := hybridFixture(t, MapSnapshot{
		"handler.go": "package p\nfunc Checkout(){ Alpha(); Beta() }",
		"a.go":       "package p\nfunc Alpha(){}",
		"b.go":       "package p\nfunc Beta(){}",
	})
	q := Query{ProblemStatement: "checkout"}
	for _, expected := range []string{"a.go", "b.go"} {
		r, err := NewM2().Retrieve(context.Background(), c, q, 8192)
		if err != nil || len(r.Files) != 3 || r.Files[0] != "handler.go" || r.Files[1] != expected || len(r.Symbols) != 3 || !strings.HasPrefix(r.Symbols[1], expected+"::") {
			t.Fatalf("tie/activity: %+v %v", r, err)
		}
		q.Trajectory = []Turn{{Tool: "Edit", Input: `{"file_path":"b.go"}`}}
	}
}

func TestM2NestedSpansAndDuplicates(t *testing.T) {
	c := hybridFixture(t, MapSnapshot{"a.py": "class Checkout:\n    def checkout(self):\n        validate()\n\ndef validate():\n    print('only once')\n"})
	r, err := NewM2().Retrieve(context.Background(), c, Query{ProblemStatement: "checkout"}, 8192)
	if err != nil {
		t.Fatal(err)
	}
	for _, term := range []string{"class Checkout", "def checkout", "only once"} {
		if strings.Count(r.Pack.Text, term) != 1 {
			t.Fatalf("expected one %q in %q", term, r.Pack.Text)
		}
	}
}

func TestM2FallbackFitsWrapper(t *testing.T) {
	c := hybridFixture(t, MapSnapshot{"svc.go": "package p\nfunc Checkout(){}"})
	for _, budget := range []int{1, 32, 64, 80, 100, 128, 8192} {
		r, err := NewM2().Retrieve(context.Background(), c, Query{ProblemStatement: "Checkout"}, budget)
		if err != nil || tokens.Estimate(RenderPack(math.MaxInt, budget, r.Pack)) > budget {
			t.Fatalf("budget %d: %+v %v", budget, r.Pack, err)
		}
	}
}

func TestM2UnavailableGraphUsesM1(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := index.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	src := index.MapSource{"a.go": []byte("package p\nfunc Checkout(){Save()}\nfunc Save(){}")}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	read := func(path string) (string, bool) { b, ok := src[path]; return string(b), ok }
	q := Query{ProblemStatement: "checkout"}
	want, err := NewM1().RetrieveIndex(ctx, s, q, 8192, read)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("DROP TABLE edges"); err != nil {
		t.Fatal(err)
	}
	got, err := NewM2().RetrieveIndex(ctx, s, q, 8192, read)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("graph failure: %v %+v", err, got)
	}
}

func TestM2MixedContext(t *testing.T) {
	src := MapSnapshot{
		"main.go":   "package p\nfunc CheckoutHandler(){ hidden() }",
		"hidden.go": "package p\nfunc hidden(){ println(\"graph-only body\") }",
	}
	for i := range 12 {
		src[fmt.Sprintf("pkg%d/other.go", i)] = fmt.Sprintf("package other\nfunc Match%d(){ /* checkout */ }", i)
	}
	got, err := NewM2().Retrieve(context.Background(), hybridFixture(t, src), Query{ProblemStatement: "CheckoutHandler"}, 220)
	if err != nil || !strings.Contains(got.Pack.Text, "graph-only body") || !strings.Contains(got.Pack.Text, "func CheckoutHandler") || tokens.Estimate(RenderPack(1, 220, got.Pack)) > 220 {
		t.Fatalf("mixed pack: %+v %v", got, err)
	}
}

func TestM2ChannelsShareOneBody(t *testing.T) {
	tr := index.Traversal{
		Hits:    []index.Hit{{ChunkID: 2, Path: "a.go", Start: 2, End: 2, Name: "Match", Kind: "func", Score: 1}},
		Related: []index.Discovery{{ID: "a.go::Match", Score: .65}},
	}
	dup := tr.Hits[0]
	dup.Score = 0
	result := hybrid(tr, []index.Hit{dup}, nil, 200, packSource{read: func(string) (string, bool) { return "package a\nfunc Match(){}", true }}, nil, intent{})
	if strings.Count(result.Pack.Text, "func Match()") != 1 || len(result.Symbols) != 1 {
		t.Fatalf("duplicate evidence: %+v", result)
	}
}
